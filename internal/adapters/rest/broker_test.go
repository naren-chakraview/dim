package rest

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/broker"
	"github.com/naren-chakraview/dim/internal/engine"
)

// fakeTokens scripts broker answers: the first `fail` calls return err, the rest a numbered token.
type fakeTokens struct {
	mu    sync.Mutex
	fail  int
	err   error
	n     int
	fresh []bool
}

func (f *fakeTokens) Token(_ context.Context, fresh bool) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fresh = append(f.fresh, fresh)
	if f.fail > 0 {
		f.fail--
		return "", f.err
	}
	f.n++
	return fmt.Sprintf("tok-%d", f.n), nil
}

// A transient broker failure is retried, and the retry asks for a fresh token.
func TestRESTRetriesTransientBrokerFailureWithFreshToken(t *testing.T) {
	v := newVendor(t, "cursor")
	seed(v, 2, base)
	cfg := config(v, filepath.Join(t.TempDir(), "cp.db"), Pagination{Mode: "cursor", NextField: "meta.next_cursor", CursorParam: "cursor"})
	tokens := &fakeTokens{fail: 1, err: fmt.Errorf("%w: broker busy", broker.ErrTransient)}
	cfg.Tokens = tokens
	r := startRun(t, "xero", cfg)
	r.waitFor(t, 2)
	r.stop()

	if len(tokens.fresh) < 2 || tokens.fresh[0] || !tokens.fresh[1] {
		t.Errorf("token fetches fresh = %v, want the first cached and the retry fresh", tokens.fresh)
	}
}

// A reconnect-required connection makes every poll fail. Nothing is emitted, and the checkpoint
// does not move, so reconnecting later resumes exactly where the source stopped.
func TestReauthRequiredStopsEmissionWithoutMovingCheckpoint(t *testing.T) {
	v := newVendor(t, "cursor")
	seed(v, 2, base)
	cp := filepath.Join(t.TempDir(), "cp.db")
	cfg := config(v, cp, Pagination{Mode: "cursor", NextField: "meta.next_cursor", CursorParam: "cursor"})
	cfg.Tokens = &fakeTokens{fail: 1 << 30, err: &broker.ReauthRequiredError{Connection: "xero"}}

	out := engine.NewChannel("rest-out", 100)
	src, err := NewSource("xero", cfg, out)
	if err != nil {
		t.Fatal(err)
	}
	defer src.Close()
	err = src.poll(context.Background())
	if !errors.Is(err, broker.ErrReauthRequired) {
		t.Fatalf("poll error = %v, want ErrReauthRequired", err)
	}
	c, _ := src.Checkpoint()
	if c != cfg.StartFrom {
		t.Errorf("checkpoint = %v after a reauth failure, want it unchanged at start_from %s", c, cfg.StartFrom)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if msg, _ := out.Recv(ctx); msg != nil {
		t.Errorf("a record was emitted while the connection needed reauthorization")
	}
}
