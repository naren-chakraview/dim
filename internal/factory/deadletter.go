package factory

import (
	"context"
	"errors"
	"log"
	"sync"

	"github.com/naren-chakraview/dim/internal/broker"
	"github.com/naren-chakraview/dim/internal/engine"
)

// deadLetters routes a message whose sink delivery failed for good to the error path of
// the route it came from. Each route's error channel is registered once, when the pipeline
// is built; the error sink for that route reads from the channel.
type deadLetters struct {
	mu    sync.Mutex
	chans map[string]*engine.Channel
}

func newDeadLetters() *deadLetters {
	return &deadLetters{chans: make(map[string]*engine.Channel)}
}

// register makes ch the error path of route.
func (d *deadLetters) register(route string, ch *engine.Channel) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.chans[route] = ch
}

// route sends msg, failed by sink with cause after attempts tries, to its route's error
// path as a dead-letter envelope. It reports false when the route has no error path; that
// message cannot be kept, so the failure is logged with its correlation ID.
func (d *deadLetters) route(ctx context.Context, sink string, msg *engine.Message, cause error, attempts int) bool {
	d.mu.Lock()
	ch := d.chans[msg.Metadata.ExecutedBy]
	d.mu.Unlock()
	if ch == nil {
		log.Printf("[ERROR] sink %q: no error path for route %q; message lost (correlation_id=%s): %v",
			sink, msg.Metadata.ExecutedBy, msg.Metadata.CorrelationID, cause)
		return false
	}

	env := engine.NewDeadLetterEnvelopeWithRetryAttempt(msg, cause, -1, "sink:"+sink, attempts)
	if errors.Is(cause, broker.ErrReauthRequired) {
		env.ErrorCode = "reauth_required"
	}
	envMsg := &engine.Message{
		Headers: make(map[string]interface{}),
		Body:    env,
		Metadata: engine.Metadata{
			CorrelationID:   msg.Metadata.CorrelationID,
			IngestedAt:      msg.Metadata.IngestedAt,
			Route:           msg.Metadata.Route,
			ExecutedBy:      msg.Metadata.ExecutedBy,
			RouteVersion:    msg.Metadata.RouteVersion,
			ContractVersion: msg.Metadata.ContractVersion,
			Stage:           "error_path",
			Principal:       msg.Metadata.Principal,
		},
	}
	if err := ch.Send(ctx, envMsg); err != nil {
		log.Printf("[ERROR] sink %q: could not place message on error path (correlation_id=%s): %v",
			sink, msg.Metadata.CorrelationID, err)
		return false
	}
	return true
}
