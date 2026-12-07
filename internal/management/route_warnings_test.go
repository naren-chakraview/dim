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

// The validation refuses a route key the loader does not read, and names the route and the key.
func TestValidateRouteRefusesTheUnknownKey(t *testing.T) {
	_, _, err := ValidateRoute("stock-update", []byte(withUnknownRouteKey(validRoute, "stock-update")))
	if err == nil {
		t.Fatal("route with an unknown key was accepted")
	}
	if !strings.Contains(err.Error(), `route "stock-update"`) || !strings.Contains(err.Error(), `"desc"`) {
		t.Fatalf("error = %v, want it to name route stock-update and key desc", err)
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

// A route write with an unknown key is refused, and the response says which key.
func TestRESTRouteWriteRefusesTheUnknownKey(t *testing.T) {
	svc, st := liveService(t)
	const name = "mg-warn-rest"
	t.Cleanup(func() { cleanupRoute(t, st, name) })
	srv := newLiveAPI(svc)
	defer srv.Close()

	code, body := do(t, srv, "PUT", "/v1/routes/"+name, "Bearer "+testToken, withUnknownRouteKey(validRoute, name))
	if code != 422 {
		t.Fatalf("PUT status %d, want 422: %s", code, body)
	}
	if !strings.Contains(body, `desc`) || !strings.Contains(body, "unknown key") {
		t.Fatalf("response = %s, want it to name the desc key", body)
	}
}

// The MCP write is refused with the same error, so an MCP or A2A caller sees it too.
func TestMCPRouteWriteRefusesTheUnknownKey(t *testing.T) {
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
	if err := json.Unmarshal([]byte(body), &resp); err != nil || !resp.Result.IsError || len(resp.Result.Content) != 1 {
		t.Fatalf("MCP put_route was not refused: %s", body)
	}
	if !strings.Contains(resp.Result.Content[0].Text, `desc`) || !strings.Contains(resp.Result.Content[0].Text, "unknown key") {
		t.Fatalf("MCP error = %q, want it to name the desc key", resp.Result.Content[0].Text)
	}
}
