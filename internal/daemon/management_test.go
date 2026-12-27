package daemon

import (
	"context"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/pgstore"
)

// The management API is off unless configured.
func TestManagementIsOffUnlessConfigured(t *testing.T) {
	t.Setenv(ManagementAddrEnv, "")
	srv, err := startManagement(context.Background(), nil, nil)
	if srv != nil || err != nil {
		t.Fatalf("unconfigured management = %v, %v; want nothing", srv, err)
	}
}

// A configured API never starts without its database and its credential: no unauthenticated
// fallback. Each case names the setting it is missing.
func TestManagementRefusesToStartWithoutItsPieces(t *testing.T) {
	cases := []struct {
		name      string
		tokenSec  string
		domain    string
		store     *pgstore.Store
		wantInErr string
	}{
		{"no database", "mgmt-token", "acme", nil, DatabaseURLEnv},
		{"no credential secret", "", "acme", &pgstore.Store{}, ManagementTokenSecretEnv},
		{"no credential domain", "mgmt-token", "", &pgstore.Store{}, ManagementDomainEnv},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(ManagementAddrEnv, "127.0.0.1:0")
			t.Setenv(ManagementTokenSecretEnv, tc.tokenSec)
			t.Setenv(ManagementDomainEnv, tc.domain)
			srv, err := startManagement(context.Background(), tc.store, nil)
			if srv != nil {
				t.Fatal("a server started with a missing piece")
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantInErr) {
				t.Fatalf("err = %v, want it to name %s", err, tc.wantInErr)
			}
		})
	}
}
