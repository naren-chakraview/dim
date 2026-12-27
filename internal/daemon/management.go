package daemon

import (
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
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
	ManagementRolesEnv       = "DIM_MANAGEMENT_ROLES"   // comma-separated roles the credential holds
	RecordsMaxRowsEnv        = "DIM_RECORDS_MAX_ROWS"   // the most rows one aggregate_records or query_records answer has
	RecordsTimeoutEnv        = "DIM_RECORDS_TIMEOUT_MS" // the most time one such request may take
)

// startManagement starts the management API when configured. It returns nil, nil when the API is
// not configured. The returned server is shut down by the caller. canRun is asked about each route that is written.
func startManagement(ctx context.Context, store *pgstore.Store, canRun management.RouteCheck) (*http.Server, error) {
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

	limits, err := readLimits()
	if err != nil {
		return nil, err
	}
	svc := management.NewService(store).WithRoles(managementRoles()).WithReadLimits(limits).WithRouteCheck(canRun)
	lineage, err := lineageSettingsFromEnv(os.Getenv)
	if err != nil {
		return nil, err
	}
	if lineage.path != "" {
		svc = svc.WithLineagePolicies(slices.Collect(maps.Keys(lineage.retentionPolicies)))
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           management.Handler(svc, management.SecretToken(resolver, domain, secretName)),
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

// managementRoles reads DIM_MANAGEMENT_ROLES. Unset or empty means no roles: reads are denied.
func managementRoles() []string {
	var roles []string
	for _, r := range strings.Split(os.Getenv(ManagementRolesEnv), ",") {
		if r = strings.TrimSpace(r); r != "" {
			roles = append(roles, r)
		}
	}
	return roles
}

// readLimits reads the limits of a record query. A value that is not a whole number above 0 is a startup
// error: ignoring it would leave the operator with a limit they did not set.
func readLimits() (management.ReadLimits, error) {
	positive := func(name string, unset int) (int, error) {
		v := os.Getenv(name)
		if v == "" {
			return unset, nil
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			return 0, fmt.Errorf("%s must be a whole number above 0, not %q", name, v)
		}
		return n, nil
	}
	rows, err := positive(RecordsMaxRowsEnv, management.DefaultMaxRows)
	if err != nil {
		return management.ReadLimits{}, err
	}
	ms, err := positive(RecordsTimeoutEnv, int(management.DefaultReadTimeout/time.Millisecond))
	if err != nil {
		return management.ReadLimits{}, err
	}
	return management.ReadLimits{MaxRows: rows, Timeout: time.Duration(ms) * time.Millisecond}, nil
}
