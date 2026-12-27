package factory

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/naren-chakraview/dim/internal/engine"
)

// MessageRouter routes messages from a source to the correct executor based on route name.
// It reads each source channel and sends to the active generation of each target route.
//
// The route table can change while messages flow (AddRoute, RemoveRoute), so every read and
// write of it is under mu. A send to a route happens outside the lock: a send can block on a
// full channel, and it must not hold up a route being added or removed.
type MessageRouter struct {
	mu             sync.RWMutex
	inputs         []RouterInput
	generationMgrs map[string]*engine.GenerationManager
	defaultRoute   string
	ctx            context.Context
	cancel         context.CancelFunc
	recvCtx        context.Context // ends receiving from the inputs; see Drain
	stopRecv       context.CancelFunc
	wg             sync.WaitGroup
}

// RouterInput is one source's output channel and the routes that read from it.
type RouterInput struct {
	Ch *engine.Channel
	// Source is the name of the configured source this input reads. Empty for the HTTP ingest
	// input the daemon uses when the config defines no sources.
	Source string
	// Routes are the routes bound to this source (its `from:` routes). A message goes to each
	// of them; with several, each gets its own copy.
	Routes []string
	// HonorMessageRoute: the message's own Metadata.Route selects the route (the HTTP
	// source sets it from the X-Route header). Other sources do not set it.
	HonorMessageRoute bool
}

// NewMessageRouter creates a router with one HTTP-style input: messages go to the
// route named in Metadata.Route, or to defaultRoute when none is named.
func NewMessageRouter(sourceOutCh *engine.Channel, generationMgrs map[string]*engine.GenerationManager, defaultRoute string) *MessageRouter {
	return NewSourceRouter([]RouterInput{{Ch: sourceOutCh, HonorMessageRoute: true}}, generationMgrs, defaultRoute)
}

// NewSourceRouter creates a router that reads each input and sends its messages to the routes
// bound to that input. An input with no bound routes falls back to defaultRoute. Each route's
// generation manager is used at send time, so a hot reload takes effect for the next message.
func NewSourceRouter(inputs []RouterInput, generationMgrs map[string]*engine.GenerationManager, defaultRoute string) *MessageRouter {
	return &MessageRouter{
		inputs:         inputs,
		generationMgrs: generationMgrs,
		defaultRoute:   defaultRoute,
	}
}

// Start starts one routing goroutine per input.
func (r *MessageRouter) Start(ctx context.Context) error {
	r.ctx, r.cancel = context.WithCancel(ctx)
	r.recvCtx, r.stopRecv = context.WithCancel(ctx)
	r.mu.RLock()
	n := len(r.inputs)
	r.mu.RUnlock()
	for i := 0; i < n; i++ {
		i := i
		r.wg.Add(1)
		go func() {
			defer r.wg.Done()
			r.routeMessages(i)
		}()
	}
	return nil
}

// Stop gracefully stops the router.
func (r *MessageRouter) Stop() error {
	if r.stopRecv != nil {
		r.stopRecv()
	}
	if r.cancel != nil {
		r.cancel()
	}
	r.wg.Wait()
	return nil
}

// targets returns the routes a message from input i goes to.
func (r *MessageRouter) targets(i int, msg *engine.Message) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	in := r.inputs[i]
	if in.HonorMessageRoute && msg.Metadata.Route != "" {
		return []string{msg.Metadata.Route}
	}
	if len(in.Routes) == 0 {
		return []string{r.defaultRoute}
	}
	return append([]string(nil), in.Routes...)
}

// Drain stops receiving from the inputs and forwards what they already hold. It returns when every
// routing goroutine has finished, or when ctx ends first. The sources must be stopped first:
// otherwise messages keep arriving and the drain has no end.
func (r *MessageRouter) Drain(ctx context.Context) error {
	if r.stopRecv == nil {
		return nil // never started
	}
	r.stopRecv()
	done := make(chan struct{})
	go func() {
		r.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// routeMessages reads one input and delivers each message to its target routes. When receiving
// stops for a drain, it forwards what the input still holds, then returns.
func (r *MessageRouter) routeMessages(i int) {
	r.mu.RLock()
	ch := r.inputs[i].Ch
	r.mu.RUnlock()
	for {
		msg, err := ch.Recv(r.recvCtx)
		if err != nil {
			if r.ctx.Err() == nil {
				for m := ch.TryRecv(); m != nil; m = ch.TryRecv() {
					r.forward(i, m)
				}
			}
			log.Printf("[DEBUG] MessageRouter: input %d stopped: %v", i, err)
			return
		}
		if msg == nil {
			return
		}
		r.forward(i, msg)
	}
}

// forward sends one message from input i to each of its target routes.
func (r *MessageRouter) forward(i int, msg *engine.Message) {
	targets := r.targets(i, msg)
	for _, routeName := range targets {
		// Each route gets its own copy, so one route's steps cannot change another's. The copy also
		// names the route, even when it is the only target: a run is attributed to the route named on
		// the message, so an unnamed message would produce no OpenLineage run (#210).
		cp := *msg
		cp.Metadata.Route = routeName
		r.deliver(routeName, &cp)
	}
}

// deliver sends a message to a route's active generation.
func (r *MessageRouter) deliver(routeName string, msg *engine.Message) {
	r.mu.RLock()
	gm, ok := r.generationMgrs[routeName]
	r.mu.RUnlock()
	if !ok {
		log.Printf("[WARN] MessageRouter: no generation manager for route %q, correlation_id=%s", routeName, msg.Metadata.CorrelationID)
		return
	}
	gen := gm.GetActiveGeneration()
	if gen == nil {
		log.Printf("[WARN] MessageRouter: no active generation for route %q, correlation_id=%s", routeName, msg.Metadata.CorrelationID)
		return
	}
	// The version of the generation that gets the message, so a takeover cannot put the new version's name
	// on a message the old one processes.
	msg.Metadata.RouteVersion = gen.RouteVersion
	if err := gen.GetInputChannel().Send(r.ctx, msg); err != nil {
		log.Printf("[WARN] MessageRouter: failed to send to route %q (active generation): %v", routeName, err)
	}
}

// HasSource reports whether an input reads the named configured source.
func (r *MessageRouter) HasSource(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, in := range r.inputs {
		if in.Source == name {
			return true
		}
	}
	return false
}

// Generation returns a route's generation manager, or nil if the route is not registered.
func (r *MessageRouter) Generation(name string) *engine.GenerationManager {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.generationMgrs[name]
}

// Generations returns a copy of the route table: every registered route's manager.
func (r *MessageRouter) Generations() map[string]*engine.GenerationManager {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]*engine.GenerationManager, len(r.generationMgrs))
	for name, gm := range r.generationMgrs {
		out[name] = gm
	}
	return out
}

// AddRoute registers a route so it receives messages from now on. A non-empty source makes it
// read that source's input; an empty one leaves it reachable only by a message that names it.
func (r *MessageRouter) AddRoute(name string, gm *engine.GenerationManager, source string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.generationMgrs[name]; exists {
		return fmt.Errorf("route %q is already running", name)
	}
	idx := -1
	if source != "" {
		for i, in := range r.inputs {
			if in.Source == source {
				idx = i
				break
			}
		}
		if idx < 0 {
			return fmt.Errorf("source %q is not running", source)
		}
	}
	if idx >= 0 {
		// Copy-on-write: a routing goroutine may be holding the old slice.
		routes := append(append([]string(nil), r.inputs[idx].Routes...), name)
		r.inputs[idx].Routes = routes
	}
	r.generationMgrs[name] = gm
	return nil
}

// RemoveRoute stops a route receiving messages. Messages already in its generation are its
// executor's to finish; the caller drains it.
func (r *MessageRouter) RemoveRoute(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.generationMgrs, name)
	for i, in := range r.inputs {
		kept := make([]string, 0, len(in.Routes))
		for _, route := range in.Routes {
			if route != name {
				kept = append(kept, route)
			}
		}
		r.inputs[i].Routes = kept
	}
}
