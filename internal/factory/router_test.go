package factory

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/engine"
)

// Routes are added and removed while messages flow. Nothing races (run under -race), and the
// messages that reach a registered route are delivered to it.
func TestRouterAddAndRemoveWhileMessagesFlow(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	in := engine.NewChannel("test-in", 1000)
	r := NewSourceRouter([]RouterInput{{Ch: in, Source: "in"}}, map[string]*engine.GenerationManager{}, "")
	if err := r.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer r.Stop()

	var delivered int64
	newRoute := func(name string) *engine.GenerationManager {
		ex := engine.NewExecutorWithWorkers(name, engine.NewChannel("x-in-"+name, 1000), engine.NewChannel("x-out-"+name, 1000), nil, nil, nil, 1)
		gm := engine.NewGenerationManager(name, ex, "v", 3)
		go func() {
			for {
				if _, err := gm.GetActiveInputChannel().Recv(ctx); err != nil {
					return
				}
				atomic.AddInt64(&delivered, 1)
			}
		}()
		return gm
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 500; j++ {
			in.Send(ctx, engine.NewMessage(map[string]interface{}{"j": j}, "", ""))
		}
	}()
	for i := 0; i < 20; i++ {
		name := fmt.Sprintf("r%d", i)
		if err := r.AddRoute(name, newRoute(name), "in"); err != nil {
			t.Fatal(err)
		}
		if i%3 == 0 {
			r.RemoveRoute(name)
		}
	}
	wg.Wait()
	deadline := time.Now().Add(3 * time.Second)
	for atomic.LoadInt64(&delivered) == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if atomic.LoadInt64(&delivered) == 0 {
		t.Fatal("no message reached a route added while traffic flowed")
	}
}

// A route can join only a source that is running, and never twice.
func TestRouterAddRouteRefusesUnknownSourceAndDuplicates(t *testing.T) {
	in := engine.NewChannel("test-in", 10)
	r := NewSourceRouter([]RouterInput{{Ch: in, Source: "in"}}, map[string]*engine.GenerationManager{}, "")
	ex := engine.NewExecutorWithWorkers("a", engine.NewChannel("a-in", 1), engine.NewChannel("a-out", 1), nil, nil, nil, 1)
	gm := engine.NewGenerationManager("a", ex, "v", 3)

	if err := r.AddRoute("a", gm, "nope"); err == nil {
		t.Fatal("route joined a source that is not running")
	}
	if err := r.AddRoute("a", gm, "in"); err != nil {
		t.Fatal(err)
	}
	if err := r.AddRoute("a", gm, "in"); err == nil {
		t.Fatal("route was registered twice")
	}
}
