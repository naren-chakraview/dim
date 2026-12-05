package factory

import (
	"context"

	"github.com/naren-chakraview/dim/internal/steps"
)

type functionsKey struct{}

// WithFunctions returns a context carrying the instance's function runtime. A build without one
// refuses a route that has a function step.
func WithFunctions(ctx context.Context, fns steps.FunctionRuntime) context.Context {
	return context.WithValue(ctx, functionsKey{}, fns)
}

func functionsFrom(ctx context.Context) steps.FunctionRuntime {
	fns, _ := ctx.Value(functionsKey{}).(steps.FunctionRuntime)
	return fns
}
