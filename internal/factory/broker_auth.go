package factory

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	dimhttp "github.com/naren-chakraview/dim/internal/adapters/http"
	"github.com/naren-chakraview/dim/internal/broker"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// envBrokerURL is the token broker's address. It is infrastructure, not route config, so one
// setting serves every route on the instance.
const envBrokerURL = "DIM_BROKER_URL"

// brokerRef is a route's broker auth: which connection to take a token for, and the
// reference to this instance's credential. The credential is a ${SECRET:...} reference in the
// route's domain, never a literal.
type brokerRef struct {
	connection string
	credential string
	// maxCache bounds how long a token is reused; zero takes the broker client's default.
	maxCache time.Duration
}

// brokerRefFrom reads auth.broker from a sink's or source's auth block. It returns nil when
// the block has no broker key. It refuses a block that also sets a static bearer token.
func brokerRefFrom(name string, auth map[string]interface{}) (*brokerRef, error) {
	raw, present := auth["broker"]
	if !present {
		return nil, nil
	}
	if stringOpt(auth, "bearer", "") != "" {
		return nil, fmt.Errorf("%q: auth takes a broker connection or a static bearer, not both", name)
	}
	b, ok := raw.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("%q: auth.broker must be an object with connection and credential", name)
	}
	ref := &brokerRef{connection: stringOpt(b, "connection", ""), credential: stringOpt(b, "credential", "")}
	if ref.connection == "" {
		return nil, fmt.Errorf("%q: auth.broker.connection is required (the connection name in the broker)", name)
	}
	if !strings.Contains(ref.credential, "${SECRET:") {
		return nil, fmt.Errorf("%q: auth.broker.credential must be a ${SECRET:...} reference to this instance's credential", name)
	}
	if _, set := b["max_cache_ms"]; set {
		ms := intOpt(b, "max_cache_ms", 0)
		if ms <= 0 {
			return nil, fmt.Errorf("%q: auth.broker.max_cache_ms must be a positive number of milliseconds", name)
		}
		ref.maxCache = time.Duration(ms) * time.Millisecond
	}
	return ref, nil
}

// buildBrokerTokens returns a token source for ref. The instance credential is resolved in
// domain each time a token is requested, so a rotated credential takes effect without a restart.
func buildBrokerTokens(name string, ref *brokerRef, domain string, resolver *secrets.Resolver) (dimhttp.TokenSource, error) {
	base := os.Getenv(envBrokerURL)
	if base == "" {
		return nil, fmt.Errorf("%q: auth.broker needs %s set to the token broker's address", name, envBrokerURL)
	}
	client, err := broker.NewClient(broker.Options{
		BaseURL:  base,
		MaxCache: ref.maxCache,
		Credential: func(context.Context) (string, error) {
			return secrets.ResolveScoped(resolver, domain, ref.credential)
		},
	})
	if err != nil {
		return nil, fmt.Errorf("%q: %w", name, err)
	}
	return &brokerTokens{client: client, connection: ref.connection}, nil
}

// brokerTokens binds a broker client to one connection.
type brokerTokens struct {
	client     *broker.Client
	connection string
}

func (b *brokerTokens) Token(ctx context.Context, fresh bool) (string, error) {
	return b.client.Token(ctx, b.connection, fresh)
}
