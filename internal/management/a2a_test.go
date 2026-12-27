package management

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const a2aToken = "a2a-test-credential"

func a2aServer(svc *Service) *httptest.Server {
	return httptest.NewServer(Handler(svc, func(context.Context) (string, error) { return a2aToken, nil }))
}

// sendMessage posts an A2A SendMessage carrying one data part, as the agent's A2A binding expects.
func sendMessage(t *testing.T, base, token, operation string, request map[string]any) map[string]any {
	t.Helper()
	body, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "SendMessage",
		"params": map[string]any{"message": map[string]any{
			"messageId": "m1",
			"parts":     []any{map[string]any{"data": map[string]any{"operation": operation, "request": request}}},
		}},
	})
	req, _ := http.NewRequest("POST", base+"/a2a", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	out["_status"] = resp.StatusCode
	return out
}

// The A2A binding is a second way in to the same operations, so it needs the same credential.
func TestA2ARequiresTheCredential(t *testing.T) {
	srv := a2aServer(NewService(nil))
	defer srv.Close()
	if got := sendMessage(t, srv.URL, "", "list_records", map[string]any{"schema": "x"})["_status"]; got != http.StatusUnauthorized {
		t.Fatalf("no credential: status %v, want 401", got)
	}
}

// A skill is an operation the management API serves, and nothing else.
func TestA2AUnknownSkillIsRefused(t *testing.T) {
	srv := a2aServer(NewService(nil))
	defer srv.Close()
	out := sendMessage(t, srv.URL, a2aToken, "drop_everything", map[string]any{})
	errObj, _ := out["error"].(map[string]any)
	if errObj == nil || !strings.Contains(errObj["message"].(string), `unknown skill "drop_everything"`) {
		t.Fatalf("unknown skill: %v, want a JSON-RPC error", out)
	}
}

// The role rule applies over A2A exactly as it does over MCP: an ungranted read fails the task and
// reads nothing.
func TestA2AReadIsGatedByTheRole(t *testing.T) {
	srv := a2aServer(NewService(nil))
	defer srv.Close()
	out := sendMessage(t, srv.URL, a2aToken, "list_records", map[string]any{"schema": "invoice.v1"})
	task := out["result"].(map[string]any)["task"].(map[string]any)
	if state := task["status"].(map[string]any)["state"]; state != "TASK_STATE_FAILED" {
		t.Fatalf("ungranted read state = %v, want TASK_STATE_FAILED", state)
	}
	if !strings.Contains(string(mustJSON(t, task)), "records:read") {
		t.Fatalf("refusal does not name the role: %v", task)
	}
}

// Granted, the read reaches the service. With no database it fails with the no-database error, which
// shows the call got past the role check and into the store path.
func TestA2AGrantedReadReachesTheService(t *testing.T) {
	svc := NewService(nil).WithRoles([]string{RecordsReadRole})
	srv := a2aServer(svc)
	defer srv.Close()
	out := sendMessage(t, srv.URL, a2aToken, "list_records", map[string]any{"schema": "invoice.v1"})
	task := out["result"].(map[string]any)["task"].(map[string]any)
	if !strings.Contains(string(mustJSON(t, task)), errNoDatabase.Error()) {
		t.Fatalf("granted read did not reach the store path: %v", task)
	}
}

// The agent card lists the record and usage reads as skills, so a harness can discover them.
func TestA2AAgentCardListsTheReadSkills(t *testing.T) {
	srv := a2aServer(NewService(nil))
	defer srv.Close()
	req, _ := http.NewRequest("GET", srv.URL+"/.well-known/agent-card.json", nil)
	req.Header.Set("Authorization", "Bearer "+a2aToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var card struct {
		URL    string `json:"url"`
		Skills []struct {
			ID string `json:"id"`
		} `json:"skills"`
	}
	json.NewDecoder(resp.Body).Decode(&card)
	have := map[string]bool{}
	for _, s := range card.Skills {
		have[s.ID] = true
	}
	for _, want := range []string{"list_records", "get_record", "get_lineage", "aggregate_records", "query_records", "function_usage"} {
		if !have[want] {
			t.Errorf("agent card has no skill %q: %+v", want, card.Skills)
		}
	}
	if !strings.HasSuffix(card.URL, "/a2a") {
		t.Errorf("agent card url = %q, want the /a2a endpoint", card.URL)
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
