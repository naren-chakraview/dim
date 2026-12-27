package management

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// bearerTransport adds the instance credential to every request the SDK sends.
type bearerTransport struct {
	token string
	base  http.RoundTripper
}

func (b bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.token)
	return b.base.RoundTrip(r)
}

// connectSDK opens an official MCP client session against the management endpoint.
func connectSDK(t *testing.T, url, token string) (*mcp.ClientSession, error) {
	t.Helper()
	client := mcp.NewClient(&mcp.Implementation{Name: "dim-conformance", Version: "1"}, nil)
	transport := &mcp.StreamableClientTransport{
		Endpoint:   url,
		HTTPClient: &http.Client{Transport: bearerTransport{token: token, base: http.DefaultTransport}},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	return client.Connect(ctx, transport, nil)
}

// The official Go MCP SDK client negotiates with the management endpoint, lists exactly the
// documented tools, and calls one. This guards the hand-written protocol code against drift.
func TestOfficialSDKClientListsAndCallsTheTools(t *testing.T) {
	srv := httptest.NewServer(Handler(&Service{}, static(testToken, nil)))
	defer srv.Close()

	session, err := connectSDK(t, srv.URL+"/mcp", testToken)
	if err != nil {
		t.Fatalf("official client could not connect: %v", err)
	}
	defer session.Close()

	list, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}
	var names []string
	for _, tl := range list.Tools {
		names = append(names, tl.Name)
	}
	sort.Strings(names)
	want := []string{"aggregate_records", "disable_connection", "disable_route", "function_usage", "get_lineage", "get_record", "list_records", "put_connection", "put_route", "query_records", "report_avoided_model_calls"}
	if len(names) != len(want) {
		t.Fatalf("tools = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("tools = %v, want %v", names, want)
		}
	}

	// A read with no database is a tool error the SDK reports as such, not a transport failure.
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "list_records",
		Arguments: map[string]any{"schema": "invoice.v1"},
	})
	if err != nil {
		t.Fatalf("call list_records: %v", err)
	}
	if !res.IsError {
		t.Fatalf("list_records without a database: IsError = false, want true")
	}
}

// A client with the wrong credential cannot connect at all: the SDK surfaces the 401, not a session.
func TestOfficialSDKClientWithWrongCredentialIsRefused(t *testing.T) {
	srv := httptest.NewServer(Handler(&Service{}, static(testToken, nil)))
	defer srv.Close()
	if _, err := connectSDK(t, srv.URL+"/mcp", "not-the-credential"); err == nil {
		t.Fatal("official client connected with the wrong credential")
	}
}

// Against the live instance database, the SDK reads a kept record end to end.
func TestOfficialSDKClientReadsAKeptRecord(t *testing.T) {
	if os.Getenv("DIM_TEST_DATABASE_URL") == "" {
		t.Skip("DIM_TEST_DATABASE_URL not set: live SDK read skipped")
	}
	svc, _ := liveService(t)
	svc = svc.WithRoles([]string{RecordsReadRole})
	t.Cleanup(func() { cleanupRecords(t) })
	srv := httptest.NewServer(Handler(svc, static(testToken, nil)))
	defer srv.Close()

	session, err := connectSDK(t, srv.URL+"/mcp", testToken)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "list_records",
		Arguments: map[string]any{"schema": "invoice.v1", "route": "mg-sdk"},
	})
	if err != nil {
		t.Fatalf("call list_records: %v", err)
	}
	if res.IsError {
		t.Fatalf("list_records against a live database is a tool error: %+v", res.Content)
	}
}
