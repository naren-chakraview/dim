package factory

import (
	"context"
	"sort"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/engine"
)

// outputSinkName is the sink a route delivers to when it names no sinks, as it always has.
const outputSinkName = "output"

// namedSinks returns the sinks that routes name explicitly, sorted. A route that names no sinks
// delivers to "output" and does not name it here.
func namedSinks(routes map[string]config.RouteSpec) []string {
	seen := make(map[string]bool)
	for _, spec := range routes {
		for _, s := range spec.Sinks {
			seen[s] = true
		}
	}
	out := make([]string, 0, len(seen))
	for s := range seen {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// namedSinkChannels makes one channel for each sink a route names. It is the channel that sink's
// adapter reads, and the channel an error_path that targets the sink writes to.
func namedSinkChannels(names []string) map[string]*engine.Channel {
	chs := make(map[string]*engine.Channel, len(names))
	for _, s := range names {
		chs[s] = engine.NewChannel("executors-to-sink-"+s, 100)
	}
	return chs
}

// routeOutput returns the channel a route writes its results to. A route that names no sinks writes
// to the shared output channel, as before. A route that names sinks writes to a channel of its own,
// and a forwarder copies each message to the channel of every sink it names. The forwarder runs
// until ctx ends, so ctx must outlive the route.
func routeOutput(ctx context.Context, spec config.RouteSpec, shared *engine.Channel, sinkChs map[string]*engine.Channel) *engine.Channel {
	if len(spec.Sinks) == 0 {
		return shared
	}
	out := engine.NewChannel("executor-to-sinks", 100)
	targets := make([]*engine.Channel, 0, len(spec.Sinks))
	for _, s := range spec.Sinks {
		targets = append(targets, sinkChs[s])
	}
	go fanOutMessages(ctx, out, targets)
	return out
}

// fanOutMessages copies each message from one channel to every target, until ctx ends.
func fanOutMessages(ctx context.Context, from *engine.Channel, targets []*engine.Channel) {
	for {
		msg, err := from.Recv(ctx)
		if err != nil || msg == nil {
			return
		}
		for _, ch := range targets {
			if err := ch.Send(ctx, msg); err != nil {
				return
			}
		}
	}
}

// sinkDefaultPath is the file a file sink writes when its settings name no path.
func sinkDefaultPath(name string) string {
	if name == outputSinkName {
		return "./output/messages.jsonl"
	}
	return "./output/" + name + ".jsonl"
}
