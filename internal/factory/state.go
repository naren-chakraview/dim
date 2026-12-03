package factory

import (
	"context"

	restsrc "github.com/naren-chakraview/dim/internal/adapters/rest"
)

// StateFunc gives a pull source its durable state by source name. The daemon supplies it from
// the instance database; a build without one fails, because a pull source's cursor must not be
// kept on local disk.
type StateFunc func(source string) restsrc.State

type stateKey struct{}

// WithState returns a context carrying the pull-source state provider.
func WithState(ctx context.Context, f StateFunc) context.Context {
	return context.WithValue(ctx, stateKey{}, f)
}

func stateFrom(ctx context.Context) StateFunc {
	f, _ := ctx.Value(stateKey{}).(StateFunc)
	return f
}
