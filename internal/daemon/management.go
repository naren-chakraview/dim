package daemon

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/naren-chakraview/dim/internal/management"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// Management API settings. The API is off unless DIM_MANAGEMENT_ADDR is set. When it is on it
// needs the instance database and a credential: a missing piece is a startup error, never a
// fallback to an unauthenticated listener.
const (
	ManagementAddrEnv        = "DIM_MANAGEMENT_ADDR"
	ManagementTokenSecretEnv = "DIM_MANAGEMENT_TOKEN_SECRET"
	ManagementDomainEnv      = "DIM_MANAGEMENT_DOMAIN"
)

// startManagement starts the management API when configured. It returns nil, nil when the API is
// not configured. The returned server is shut down by the caller.
func startManagement(ctx context.Context, store *pgstore.Store) (*http.Server, error) {
	addr := os.Getenv(ManagementAddrEnv)
	if addr == "" {
		return nil, nil
	}
	if store == nil {
		return nil, fmt.Errorf("%s needs the instance database: set %s", ManagementAddrEnv, DatabaseURLEnv)
	}
	secretName := os.Getenv(ManagementTokenSecretEnv)
	domain := os.Getenv(ManagementDomainEnv)
	if secretName == "" || domain == "" {
		return nil, fmt.Errorf("%s needs %s and %s: the management credential is a named secret in an instance domain",
			ManagementAddrEnv, ManagementTokenSecretEnv, ManagementDomainEnv)
	}
	resolver, err := secrets.ResolverFromEnv(ctx)
	if err != nil {
		return nil, fmt.Errorf("management credential: %w", err)
	}
	// Resolve once at startup so a missing secret fails here, not on the first request. The token is
	// still read per request afterwards, so a rotated secret takes effect without a restart.
	if _, err := management.SecretToken(resolver, domain, secretName)(ctx); err != nil {
		return nil, fmt.Errorf("management credential: %w", err)
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           management.Handler(management.NewService(store), management.SecretToken(resolver, domain, secretName)),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("[ERROR] management API stopped: %v", err)
		}
	}()
	log.Printf("[INFO] management API on %s (authenticated; credential %s/%s)", addr, domain, secretName)
	return server, nil
}
