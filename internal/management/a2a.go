package management

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// The A2A binding is a second way to call the same operations as the MCP endpoint. It sits behind the
// same bearer check and dispatches through the same tool handler, so the role rules and the
// validation apply to both alike.
//
// A call is a SendMessage whose message carries one data part: {"operation": "...", "request": {...}}.
// The operation is one of the served tools. The answer is a completed task whose artifact is the
// tool's result, or a failed task whose artifact carries the refusal.

// A2AProtocolVersion is the A2A revision this endpoint speaks. It matches the agent server's.
const A2AProtocolVersion = "1.0"

func (a *api) a2a(w http.ResponseWriter, r *http.Request) {
	var req rpcRequest
	if err := readJSON(r, &req); err != nil || req.JSONRPC != "2.0" || len(req.ID) == 0 {
		writeJSON(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", ID: json.RawMessage("null"),
			Error: &rpcError{Code: -32600, Message: "A2A requests need jsonrpc 2.0 and an id"}})
		return
	}
	resp := rpcResponse{JSONRPC: "2.0", ID: req.ID}
	if req.Method != "SendMessage" {
		resp.Error = &rpcError{Code: -32601, Message: fmt.Sprintf("method %q not supported", req.Method)}
		writeJSON(w, http.StatusOK, resp)
		return
	}
	task, rpcErr := a.sendMessage(r.Context(), req.Params)
	if rpcErr != nil {
		resp.Error = rpcErr
	} else {
		resp.Result = task
	}
	writeJSON(w, http.StatusOK, resp)
}

// sendMessage runs the operation a message asks for and returns it as a task.
func (a *api) sendMessage(ctx context.Context, params json.RawMessage) (map[string]any, *rpcError) {
	var p struct {
		Message struct {
			MessageID string `json:"messageId"`
			Parts     []struct {
				Data map[string]any `json:"data"`
			} `json:"parts"`
		} `json:"message"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, &rpcError{Code: -32602, Message: err.Error()}
	}
	var call struct {
		Operation string          `json:"operation"`
		Request   json.RawMessage `json:"request"`
	}
	found := false
	for _, part := range p.Message.Parts {
		if part.Data == nil {
			continue
		}
		raw, _ := json.Marshal(part.Data)
		if err := json.Unmarshal(raw, &call); err == nil && call.Operation != "" {
			found = true
			break
		}
	}
	if !found {
		return nil, &rpcError{Code: -32602, Message: `message needs a data part with {"operation": ..., "request": ...}`}
	}
	if !servedTool(call.Operation) {
		return nil, &rpcError{Code: -32602, Message: fmt.Sprintf("unknown skill %q", call.Operation)}
	}
	args := call.Request
	if len(args) == 0 {
		args = json.RawMessage("{}")
	}

	result := a.callTool(ctx, toolCall{Name: call.Operation, Arguments: args})
	state := "TASK_STATE_COMPLETED"
	if isErr, _ := result["isError"].(bool); isErr {
		state = "TASK_STATE_FAILED"
	}
	id := fmt.Sprintf("task-%d", time.Now().UnixNano())
	return map[string]any{
		"task": map[string]any{
			"id":        id,
			"contextId": p.Message.MessageID,
			"status":    map[string]any{"state": state},
			"artifacts": []any{map[string]any{
				"artifactId": id + "-result",
				"parts":      []any{map[string]any{"data": result}},
			}},
		},
	}, nil
}

// agentCard describes the skills, which are the served tools.
func (a *api) agentCard(w http.ResponseWriter, r *http.Request) {
	skills := make([]map[string]any, 0, len(tools))
	for _, tl := range tools {
		skills = append(skills, map[string]any{"id": tl.Name, "name": tl.Name, "description": tl.Description})
	}
	base := "http://" + r.Host
	if r.TLS != nil {
		base = "https://" + r.Host
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"name":            "dim-management",
		"description":     "Management and read operations for one dim instance. Each call needs the instance credential.",
		"url":             base + "/a2a",
		"protocolVersion": A2AProtocolVersion,
		"version":         "1",
		"skills":          skills,
	})
}

// servedTool reports whether name is one of the tools this endpoint serves.
func servedTool(name string) bool {
	for _, tl := range tools {
		if tl.Name == name {
			return true
		}
	}
	return false
}
