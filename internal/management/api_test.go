package management

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/naren-chakraview/dim/internal/factory"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/secrets"
)

const testToken = "instance-credential-7f3a"

func static(v string, err error) TokenFunc {
	return func(context.Context) (string, error) { return v, err }
}

// newAPI is a Handler with no database. Every request these tests make is refused before the
// store is touched, so a nil store is never reached.
func newAPI(token TokenFunc) *httptest.Server {
	return httptest.NewServer(Handler(&Service{}, token))
}

func do(t *testing.T, srv *httptest.Server, method, path, auth, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// Every entry point refuses a request without the instance credential, REST and MCP alike.
func TestEveryEntryPointRequiresTheInstanceCredential(t *testing.T) {
	srv := newAPI(static(testToken, nil))
	defer srv.Close()
	paths := []struct{ method, path, body string }{
		{"PUT", "/v1/connections/xero", `{"kind":"rest","settings":{}}`},
		{"POST", "/v1/connections/xero/disable", ""},
		{"PUT", "/v1/routes/stock-update", validRoute},
		{"POST", "/v1/routes/stock-update/disable", ""},
		{"POST", "/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`},
	}
	for _, p := range paths {
		for _, auth := range []string{"", "Bearer wrong", "Basic " + testToken, "bearer " + testToken} {
			code, _ := do(t, srv, p.method, p.path, auth, p.body)
			if code != http.StatusUnauthorized {
				t.Errorf("%s %s with %q: status %d, want 401", p.method, p.path, auth, code)
			}
		}
	}
}

// A credential that cannot be read is a failure, not a pass: nothing is admitted when the token is
// missing, errors, or is empty.
func TestUnavailableCredentialDeniesEverything(t *testing.T) {
	for name, tok := range map[string]TokenFunc{
		"error": static("", errors.New("secret provider down")),
		"empty": static("", nil),
	} {
		t.Run(name, func(t *testing.T) {
			srv := newAPI(tok)
			defer srv.Close()
			code, _ := do(t, srv, "PUT", "/v1/routes/stock-update", "Bearer ", validRoute)
			if code != http.StatusServiceUnavailable {
				t.Fatalf("status %d, want 503", code)
			}
		})
	}
}

// The credential is read on each request, so a rotated secret takes effect without a restart.
func TestCredentialRotationTakesEffectWithoutRestart(t *testing.T) {
	current := testToken
	srv := newAPI(func(context.Context) (string, error) { return current, nil })
	defer srv.Close()
	if code, _ := do(t, srv, "POST", "/mcp", "Bearer "+testToken, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`); code != 200 {
		t.Fatalf("before rotation: %d", code)
	}
	current = "rotated"
	if code, _ := do(t, srv, "POST", "/mcp", "Bearer "+testToken, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`); code != 401 {
		t.Fatalf("old credential after rotation: %d, want 401", code)
	}
	if code, _ := do(t, srv, "POST", "/mcp", "Bearer rotated", `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`); code != 200 {
		t.Fatalf("new credential after rotation: %d", code)
	}
}

// The REST refusal and the MCP refusal carry the file path's text, not a paraphrase.
func TestRefusalTextIsTheFilePathTextOverRESTAndMCP(t *testing.T) {
	srv := newAPI(static(testToken, nil))
	defer srv.Close()
	bad := replace(validRoute, "from: events", "from: nowhere")
	want := fileVerdictText(t, bad)

	code, body := do(t, srv, "PUT", "/v1/routes/stock-update", "Bearer "+testToken, bad)
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("REST status %d, want 422: %s", code, body)
	}
	var rest struct{ Error string }
	if err := json.Unmarshal([]byte(body), &rest); err != nil || rest.Error != want {
		t.Fatalf("REST error = %q, want %q", rest.Error, want)
	}

	rpc, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": "put_route", "arguments": map[string]any{"name": "stock-update", "document": bad}}})
	_, mcpBody := do(t, srv, "POST", "/mcp", "Bearer "+testToken, string(rpc))
	var mcp struct {
		Result struct {
			IsError bool                    `json:"isError"`
			Content []struct{ Text string } `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(mcpBody), &mcp); err != nil || !mcp.Result.IsError || len(mcp.Result.Content) != 1 {
		t.Fatalf("MCP did not return a tool error: %s", mcpBody)
	}
	var inner struct{ Error string }
	if err := json.Unmarshal([]byte(mcp.Result.Content[0].Text), &inner); err != nil || inner.Error != want {
		t.Fatalf("MCP error = %q, want %q", inner.Error, want)
	}
}

// The MCP surface lists exactly the four operations the REST routes expose.
func TestMCPListsTheOperations(t *testing.T) {
	srv := newAPI(static(testToken, nil))
	defer srv.Close()
	_, body := do(t, srv, "POST", "/mcp", "Bearer "+testToken, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	var resp struct {
		Result struct {
			Tools []struct{ Name string } `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, tl := range resp.Result.Tools {
		got[tl.Name] = true
	}
	for _, name := range []string{"put_connection", "disable_connection", "put_route", "disable_route", "list_records", "get_record", "get_lineage", "function_usage", "report_avoided_model_calls"} {
		if !got[name] {
			t.Errorf("tool %q missing from tools/list: %v", name, got)
		}
	}
	if len(got) != 11 {
		t.Errorf("tools/list has %d tools, want 11", len(got))
	}
}

// Connection settings hold no literal credential. A credential-named key takes a reference only.
func TestConnectionRefusesLiteralCredentials(t *testing.T) {
	cases := []struct {
		name, kind, settings string
		ok                   bool
	}{
		{"xero", "rest", `{"url":"https://api.xero.com"}`, true},
		{"xero", "rest", `{"api_key":"${SECRET:xero-key}"}`, true},
		{"xero", "rest", `{"api_key":"sk_live_abc123"}`, false},
		{"xero", "rest", `{"auth":{"password":"hunter2"}}`, false},
		{"xero", "rest", `{"auth":{"password":"${SECRET:db-pass}"}}`, true},
		{"xero", "rest", `{"client_secret":"plain"}`, false},
		{"xero", "carrier-pigeon", `{}`, false},
		{"xero", "rest", `[1,2]`, false},
		{"Bad Name", "rest", `{}`, false},
	}
	for _, tc := range cases {
		err := ValidateConnection(tc.name, tc.kind, json.RawMessage(tc.settings))
		if (err == nil) != tc.ok {
			t.Errorf("ValidateConnection(%q, %q, %s) = %v, want ok=%v", tc.name, tc.kind, tc.settings, err, tc.ok)
		}
	}
}

// The management credential is a named secret in the instance's domain. A secret in another domain
// is not readable through it.
func TestCredentialComesFromTheSecretProvider(t *testing.T) {
	store := secrets.NewInMemoryStore()
	if err := store.Register(secrets.SecretEntry{Name: "mgmt-token", Value: testToken, Domain: "acme"}); err != nil {
		t.Fatal(err)
	}
	if err := store.Register(secrets.SecretEntry{Name: "mgmt-token", Value: "other-tenant", Domain: "globex"}); err != nil {
		t.Fatal(err)
	}
	r := secrets.NewResolver(store)

	got, err := SecretToken(r, "acme", "mgmt-token")(context.Background())
	if err != nil || got != testToken {
		t.Fatalf("token = %q, %v; want the acme secret", got, err)
	}
	if _, err := SecretToken(r, "acme", "absent")(context.Background()); err == nil {
		t.Fatal("a missing secret produced a token")
	}
}

func fileVerdictText(t *testing.T, doc string) string {
	t.Helper()
	err := fileVerdict(t, doc)
	if err == nil {
		t.Fatal("fixture unexpectedly accepted")
	}
	return err.Error()
}

// Every source and sink type the factory can build is a valid connection kind. Refusing kafka or
// s3 here would stop an operator from configuring a source dim runs.
func TestValidateConnectionAcceptsEveryBuildableKind(t *testing.T) {
	for _, kind := range append(factory.BuildableSourceTypes(), factory.BuildableSinkTypes()...) {
		if err := ValidateConnection("conn-"+kind, kind, json.RawMessage(`{}`)); err != nil {
			t.Errorf("ValidateConnection kind %q: %v", kind, err)
		}
	}
}
