package management

import (
	"context"
	"encoding/json"
	"net/http"
)

// The MCP surface exposes the same four operations as the REST routes, and calls the same Service.
// It is served behind the same bearer check.

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolCall struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

type tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

var tools = []tool{
	{Name: "put_connection", Description: "Create or replace a connection and enable it. Credentials in settings must be ${SECRET:...} references.",
		InputSchema: objSchema(map[string]any{"name": str, "kind": str, "settings": map[string]any{"type": "object"}}, "name", "kind")},
	{Name: "disable_connection", Description: "Disable a connection. It is kept, not deleted.",
		InputSchema: objSchema(map[string]any{"name": str}, "name")},
	{Name: "put_route", Description: "Validate a route document with the same checks as a file load, and record it as the route's current version (re-enables a disabled route). The document defines exactly the named route.",
		InputSchema: objSchema(map[string]any{"name": str, "document": str}, "name", "document")},
	{Name: "disable_route", Description: "Disable a route. Its versions are kept; file loads do not re-enable it.",
		InputSchema: objSchema(map[string]any{"name": str}, "name")},
}

var str = map[string]any{"type": "string"}

func objSchema(props map[string]any, required ...string) map[string]any {
	return map[string]any{"type": "object", "properties": props, "required": required}
}

func (a *api) mcp(w http.ResponseWriter, r *http.Request) {
	var req rpcRequest
	if err := readJSON(r, &req); err != nil || req.JSONRPC != "2.0" {
		writeJSON(w, http.StatusBadRequest, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32600, Message: "invalid JSON-RPC request"}})
		return
	}
	resp := rpcResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		resp.Result = map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "dim-management", "version": "1"},
		}
	case "tools/list":
		resp.Result = map[string]any{"tools": tools}
	case "tools/call":
		var call toolCall
		if err := json.Unmarshal(req.Params, &call); err != nil {
			resp.Error = &rpcError{Code: -32602, Message: "invalid tools/call params"}
			break
		}
		resp.Result = a.callTool(r.Context(), call)
	default:
		resp.Error = &rpcError{Code: -32601, Message: "method not found"}
	}
	writeJSON(w, http.StatusOK, resp)
}

// callTool runs one operation. A refusal is returned as a tool error, not a transport error, so
// the caller sees the same text a REST caller gets.
func (a *api) callTool(ctx context.Context, call toolCall) map[string]any {
	text := func(v any) map[string]any {
		b, _ := json.Marshal(v)
		return map[string]any{"content": []map[string]any{{"type": "text", "text": string(b)}}}
	}
	fail := func(err error) map[string]any {
		out := text(map[string]any{"error": err.Error()})
		out["isError"] = true
		return out
	}
	var args struct {
		Name     string          `json:"name"`
		Kind     string          `json:"kind"`
		Settings json.RawMessage `json:"settings"`
		Document string          `json:"document"`
	}
	if err := json.Unmarshal(call.Arguments, &args); err != nil {
		return fail(err)
	}
	switch call.Name {
	case "put_connection":
		if err := a.svc.PutConnection(ctx, args.Name, args.Kind, args.Settings); err != nil {
			return fail(err)
		}
		return text(map[string]any{"name": args.Name, "kind": args.Kind, "disabled": false})
	case "disable_connection":
		if err := a.svc.DisableConnection(ctx, args.Name); err != nil {
			return fail(err)
		}
		return text(map[string]any{"name": args.Name, "disabled": true})
	case "put_route":
		rec, err := a.svc.PutRoute(ctx, args.Name, []byte(args.Document))
		if err != nil {
			return fail(err)
		}
		return text(routeJSON(rec))
	case "disable_route":
		if err := a.svc.DisableRoute(ctx, args.Name); err != nil {
			return fail(err)
		}
		return text(map[string]any{"name": args.Name, "state": "disabled"})
	}
	return fail(errUnknownTool)
}

var errUnknownTool = &ValidationError{Msg: "unknown tool"}
