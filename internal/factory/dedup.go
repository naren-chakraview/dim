package factory

import (
	"context"

	"github.com/naren-chakraview/dim/internal/steps"
)

type dedupStoreKey struct{}

// WithDedupStore gives a build the cluster dedup store. Its route steps then deduplicate across
// instances. Without it, idempotent steps use an in-memory store, which is correct for one instance.
func WithDedupStore(ctx context.Context, s steps.DedupStore) context.Context {
	if s == nil {
		return ctx
	}
	return context.WithValue(ctx, dedupStoreKey{}, s)
}

// dedupStoreFrom returns the build's dedup store, or nil when it has none.
func dedupStoreFrom(ctx context.Context) steps.DedupStore {
	s, _ := ctx.Value(dedupStoreKey{}).(steps.DedupStore)
	return s
}
