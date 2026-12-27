package management

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/naren-chakraview/dim/internal/pgstore"
)

// The MCP surface exposes the REST operations and the record and usage reads, and calls the same Service.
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
	{Name: "list_records", Description: "List kept records of one schema, oldest first. Only records still within their route's retention. Optional route filter, since (RFC 3339, inclusive) and limit (default 100, max 500).",
		InputSchema: objSchema(map[string]any{"schema": str, "route": str, "since": str, "limit": map[string]any{"type": "integer"}}, "schema")},
	{Name: "get_record", Description: "Get the kept records with this schema and record ID. Empty when the record is unknown or past its retention.",
		InputSchema: objSchema(map[string]any{"schema": str, "id": str}, "schema", "id")},
	{Name: "aggregate_records", Description: "Filter, group and measure kept records of one canonical record, such as what is owed by vendor on bill.v1. Each record counts once, at its latest version. A sum, min, max or avg of money needs one currency: filter to it, or group by currency. On a record with a type (invoice or credit_note) filter to one or group by it; credit notes are never subtracted. Fields are paths in the canonical schema, such as vendor.id or lines.account.id. truncated means that whole groups were left out. Needs the records:read role.",
		InputSchema: objSchema(map[string]any{"record": str, "where": whereSchema, "group_by": listOf(str), "measures": listOf(map[string]any{"type": "object",
			"description": `One of {"sum": field}, {"min": field}, {"max": field}, {"avg": field}, {"count": "*"} for records or {"count": "lines"} for lines.`}),
			"as_of": asOfSchema, "limit": map[string]any{"type": "integer"}}, "record", "measures")},
	{Name: "query_records", Description: "Find kept records of one canonical record by the same conditions as aggregate_records, a page at a time: the records under a total. Each record comes at its latest version, with a record_id for get_lineage. When truncated is true, send the same request with cursor set to next_cursor. Needs the records:read role.",
		InputSchema: objSchema(map[string]any{"record": str, "where": whereSchema, "fields": listOf(str), "sort": listOf(map[string]any{"type": "object",
			"description": `{"field": field, "direction": "asc" or "desc"}`}), "cursor": str, "as_of": asOfSchema, "limit": map[string]any{"type": "integer"}}, "record")},
	{Name: "report_avoided_model_calls", Description: "Report model calls the harness skipped in favour of a function. The function version (module_hash) must have run successfully for this correlation_id, and a repeat with the same count is idempotent. A different count for the same correlation_id is refused. Needs the usage:report role.",
		InputSchema: objSchema(map[string]any{"name": str, "module_hash": str, "correlation_id": str, "count": map[string]any{"type": "integer"}}, "name", "module_hash", "correlation_id", "count")},
	{Name: "function_usage", Description: "Usage counters for each stored version of a function: calls, successes, success rate and model calls avoided, keyed by module hash. Metadata only: no records or tenant data. Needs the functions:read role.",
		InputSchema: objSchema(map[string]any{"name": str}, "name")},
	{Name: "get_lineage", Description: "Where each kept record with this record ID came from: the route, route version and contract version dim recorded on delivery. This is dim's first observation; vendor lineage is not recorded.",
		InputSchema: objSchema(map[string]any{"record_id": str}, "record_id")},
}

var str = map[string]any{"type": "string"}

func listOf(items map[string]any) map[string]any {
	return map[string]any{"type": "array", "items": items}
}

var whereSchema = map[string]any{"type": "array", "items": map[string]any{"type": "object"},
	"description": `Conditions that must all hold. Each has a "field" and one operator: equals, in, less_than, less_than_or_equal, greater_than, greater_than_or_equal (numbers), before, after (dates), is_empty (true or false).`}

var asOfSchema = map[string]any{"type": "null", "description": "Not supported yet: dim keeps no history. Leave it out."}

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
	// These two take their own request, checked as a whole.
	if op := map[string]func(context.Context, []byte) (map[string]any, error){
		"aggregate_records": a.svc.AggregateRecords, "query_records": a.svc.QueryRecords,
	}[call.Name]; op != nil {
		out, err := op(ctx, call.Arguments)
		if err != nil {
			return fail(err)
		}
		return text(out)
	}
	var args struct {
		Name          string          `json:"name"`
		Kind          string          `json:"kind"`
		Settings      json.RawMessage `json:"settings"`
		Document      string          `json:"document"`
		Schema        string          `json:"schema"`
		Route         string          `json:"route"`
		Since         string          `json:"since"`
		Limit         int             `json:"limit"`
		ID            string          `json:"id"`
		RecordID      string          `json:"record_id"`
		ModuleHash    string          `json:"module_hash"`
		CorrelationID string          `json:"correlation_id"`
		Count         int64           `json:"count"`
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
		rec, warnings, err := a.svc.PutRoute(ctx, args.Name, []byte(args.Document))
		if err != nil {
			return fail(err)
		}
		return text(routeResult(rec, warnings))
	case "disable_route":
		if err := a.svc.DisableRoute(ctx, args.Name); err != nil {
			return fail(err)
		}
		return text(map[string]any{"name": args.Name, "state": "disabled"})
	case "list_records":
		var since time.Time
		if args.Since != "" {
			t, err := time.Parse(time.RFC3339, args.Since)
			if err != nil {
				return fail(&ValidationError{Msg: "since must be RFC 3339"})
			}
			since = t
		}
		rows, err := a.svc.ListRecords(ctx, args.Schema, args.Route, since, args.Limit)
		if err != nil {
			return fail(err)
		}
		return text(map[string]any{"records": recordsJSON(rows)})
	case "get_record":
		rows, err := a.svc.GetRecord(ctx, args.Schema, args.ID)
		if err != nil {
			return fail(err)
		}
		return text(map[string]any{"records": recordsJSON(rows)})
	case "report_avoided_model_calls":
		status, err := a.svc.ReportAvoidedModelCalls(ctx, args.Name, args.ModuleHash, args.CorrelationID, args.Count)
		if err != nil {
			return fail(err)
		}
		return text(map[string]any{"name": args.Name, "module_hash": args.ModuleHash, "correlation_id": args.CorrelationID, "count": args.Count, "status": status})
	case "function_usage":
		rows, err := a.svc.FunctionUsage(ctx, args.Name)
		if err != nil {
			return fail(err)
		}
		return text(map[string]any{"name": args.Name, "versions": usageJSON(rows)})
	case "get_lineage":
		rows, err := a.svc.Lineage(ctx, args.RecordID)
		if err != nil {
			return fail(err)
		}
		return text(map[string]any{"record_id": args.RecordID, "lineage": lineageJSON(rows)})
	}
	return fail(errUnknownTool)
}

var errUnknownTool = &ValidationError{Msg: "unknown tool"}

// recordsJSON renders kept records for a tool result.
func recordsJSON(rows []pgstore.StoredRecord) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"record_id":        r.RecordID,
			"schema":           r.Schema,
			"route":            r.Route,
			"route_version":    r.RouteVersion,
			"contract_version": r.ContractVersion,
			"ingested_at":      r.IngestedAt.Format(time.RFC3339Nano),
			"headers":          r.Headers,
			"body":             r.Body,
		})
	}
	return out
}

// usageJSON renders the counters of each version. A success rate is null until a call has run.
func usageJSON(rows []pgstore.Usage) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, u := range rows {
		var rate any
		if u.Calls > 0 {
			rate = float64(u.Successes) / float64(u.Calls)
		}
		out = append(out, map[string]any{
			"module_hash":         u.ModuleHash,
			"calls":               u.Calls,
			"successes":           u.Successes,
			"success_rate":        rate,
			"model_calls_avoided": u.ModelCallsAvoided,
			"updated_at":          u.UpdatedAt.Format(time.RFC3339Nano),
		})
	}
	return out
}

// lineageJSON renders where a record came from. The basis says it is dim's own capture.
func lineageJSON(rows []pgstore.StoredRecord) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		out = append(out, map[string]any{
			"schema":           r.Schema,
			"route":            r.Route,
			"route_version":    r.RouteVersion,
			"contract_version": r.ContractVersion,
			"function_hash":    r.FunctionHash,
			"ingested_at":      r.IngestedAt.Format(time.RFC3339Nano),
			"basis":            "dim_capture",
		})
	}
	return out
}
