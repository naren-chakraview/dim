package agent

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestTransportsAreMounted fails when a transport is listed but not served, or served but not
// listed. A mounted path answers with anything except 404, even if it refuses a GET.
func TestTransportsAreMounted(t *testing.T) {
	srv := httptest.NewServer((&MCPServer{}).Handler())
	defer srv.Close()
	if len(transportPaths) != len(Transports) {
		t.Fatalf("Transports %v and transportPaths %v disagree", Transports, transportPaths)
	}
	for _, name := range Transports {
		path, ok := transportPaths[name]
		if !ok {
			t.Fatalf("transport %q has no path", name)
		}
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			t.Errorf("transport %q is listed but %s is not mounted", name, path)
		}
	}
}
