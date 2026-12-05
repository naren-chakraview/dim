package management

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/pgstore"
)

// newLiveAPI serves the management API over svc, with the test credential.
func newLiveAPI(svc *Service) *httptest.Server {
	return httptest.NewServer(Handler(svc, static(testToken, nil)))
}

func pgstoreRecord(name string) pgstore.RouteRecord {
	return pgstore.RouteRecord{Name: name}
}

// withUnknownRouteKey adds a key the loader does not read to the stock-update route, under its "from:".
func withUnknownRouteKey(doc, name string) string {
	return strings.Replace(replace(validRoute, "stock-update", name), "    from: events\n", "    from: events\n    desc: a human note\n", 1)
}

// The validation reports the warning for a route key the loader does not read. The route is still valid.
func TestValidateRouteReturnsTheUnknownKeyWarning(t *testing.T) {
	_, warnings, err := ValidateRoute("stock-update", []byte(withUnknownRouteKey(validRoute, "stock-update")))
	if err != nil {
		t.Fatalf("route with an unknown key was refused: %v", err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], `route "stock-update"`) || !strings.Contains(warnings[0], `"desc"`) {
		t.Fatalf("warnings = %q, want one naming route stock-update and key desc", warnings)
	}
}

// A route with only known keys has no warnings, and the response carries an empty list, not null.
func TestRouteWithoutWarningsCarriesAnEmptyList(t *testing.T) {
	_, warnings, err := ValidateRoute("stock-update", []byte(validRoute))
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 0 {
		t.Fatalf("warnings = %q, want none", warnings)
	}
	b, _ := json.Marshal(routeResult(pgstoreRecord("stock-update"), warnings))
	if !strings.Contains(string(b), `"warnings":[]`) {
		t.Fatalf("response = %s, want an empty warnings list", b)
	}
}

// The REST write answers with the warning in its body. It is the caller's only view of the warning:
// the server log is not read by a programmatic caller.
func TestRESTRouteWriteReturnsTheWarningInItsBody(t *testing.T) {
	svc, st := liveService(t)
	const name = "mg-warn-rest"
	t.Cleanup(func() { cleanupRoute(t, st, name) })
	srv := newLiveAPI(svc)
	defer srv.Close()

	code, body := do(t, srv, "PUT", "/v1/routes/"+name, "Bearer "+testToken, withUnknownRouteKey(validRoute, name))
	if code != 200 {
		t.Fatalf("PUT status %d: %s", code, body)
	}
	var out struct {
		Warnings []string `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Warnings) != 1 || !strings.Contains(out.Warnings[0], `"desc"`) {
		t.Fatalf("response warnings = %q, want the desc warning; body %s", out.Warnings, body)
	}
}

// The MCP write answers with the same warning, so an MCP or A2A caller sees it too.
func TestMCPRouteWriteReturnsTheWarning(t *testing.T) {
	svc, st := liveService(t)
	const name = "mg-warn-mcp"
	t.Cleanup(func() { cleanupRoute(t, st, name) })
	srv := newLiveAPI(svc)
	defer srv.Close()

	rpc, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": "put_route", "arguments": map[string]any{"name": name, "document": withUnknownRouteKey(validRoute, name)}}})
	_, body := do(t, srv, "POST", "/mcp", "Bearer "+testToken, string(rpc))
	var resp struct {
		Result struct {
			IsError bool                    `json:"isError"`
			Content []struct{ Text string } `json:"content"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(body), &resp); err != nil || resp.Result.IsError || len(resp.Result.Content) != 1 {
		t.Fatalf("MCP put_route failed: %s", body)
	}
	var inner struct {
		Warnings []string `json:"warnings"`
	}
	if err := json.Unmarshal([]byte(resp.Result.Content[0].Text), &inner); err != nil || len(inner.Warnings) != 1 {
		t.Fatalf("MCP warnings = %+v, err %v; want the desc warning", inner.Warnings, err)
	}
}
