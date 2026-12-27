package daemon

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/management"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/secrets"
)

func TestReadLimitsFromEnvironment(t *testing.T) {
	for _, c := range []struct {
		rows, ms string
		want     management.ReadLimits
		names    string // the setting a refusal names
	}{
		{"", "", management.ReadLimits{MaxRows: management.DefaultMaxRows, Timeout: management.DefaultReadTimeout}, ""},
		{"50", "1500", management.ReadLimits{MaxRows: 50, Timeout: 1500 * time.Millisecond}, ""},
		{"0", "", management.ReadLimits{}, RecordsMaxRowsEnv},
		{"-5", "", management.ReadLimits{}, RecordsMaxRowsEnv},
		{"many", "", management.ReadLimits{}, RecordsMaxRowsEnv},
		{"", "0", management.ReadLimits{}, RecordsTimeoutEnv},
		{"", "5s", management.ReadLimits{}, RecordsTimeoutEnv},
	} {
		t.Setenv(RecordsMaxRowsEnv, c.rows)
		t.Setenv(RecordsTimeoutEnv, c.ms)
		got, err := readLimits()
		if c.names != "" {
			if err == nil || !strings.Contains(err.Error(), c.names) {
				t.Errorf("rows %q, ms %q: err = %v, want a refusal that names %s", c.rows, c.ms, err, c.names)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("rows %q, ms %q = %+v, %v; want %+v", c.rows, c.ms, got, err, c.want)
		}
	}
}

// The API the daemon starts uses the configured limits, and not the defaults.
func TestManagementUsesTheConfiguredReadLimits(t *testing.T) {
	const token = "test-token"
	vault := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"data":{"data":{"value":"`+token+`"}}}`)
	}))
	defer vault.Close()
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := free.Addr().String()
	free.Close()
	for name, value := range map[string]string{
		secrets.EnvProvider: "vault", secrets.EnvVaultAddr: vault.URL, secrets.EnvVaultToken: "vault-token",
		ManagementAddrEnv: addr, ManagementTokenSecretEnv: "mgmt-token", ManagementDomainEnv: "acme",
		ManagementRolesEnv: management.RecordsReadRole, RecordsMaxRowsEnv: "7", RecordsTimeoutEnv: "",
	} {
		t.Setenv(name, value)
	}
	// The limit is refused before the database is used, so the store needs no connection.
	srv, err := startManagement(context.Background(), &pgstore.Store{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		req, _ := http.NewRequest(http.MethodPost, "http://"+addr+"/v1/records/query", strings.NewReader(`{"record":"bill.v1","limit":8}`))
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			if time.Now().After(deadline) {
				t.Fatalf("the API does not answer: %v", err)
			}
			continue
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusUnprocessableEntity || !strings.Contains(string(body), "from 1 to 7") {
			t.Fatalf("a limit over the configured cap: %d %s", resp.StatusCode, body)
		}
		return
	}
}
