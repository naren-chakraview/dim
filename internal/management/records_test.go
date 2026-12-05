package management

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/pgstore"
)

// callRead runs one tools/call and returns the tool's text and whether it was a tool error.
func callRead(t *testing.T, srv *httptest.Server, name, args string) (string, bool) {
	t.Helper()
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + name + `","arguments":` + args + `}}`
	_, raw := do(t, srv, "POST", "/mcp", "Bearer "+testToken, body)
	var resp struct {
		Result struct {
			Content []struct{ Text string } `json:"content"`
			IsError bool                    `json:"isError"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("decode %s: %v (%s)", name, err, raw)
	}
	if len(resp.Result.Content) == 0 {
		t.Fatalf("%s: no content: %s", name, raw)
	}
	return resp.Result.Content[0].Text, resp.Result.IsError
}

// With no instance database the read tools refuse, and say why, rather than reporting no records.
func TestReadToolsWithoutDatabaseSayWhy(t *testing.T) {
	srv := httptest.NewServer(Handler((&Service{}).WithRoles([]string{RecordsReadRole}), static(testToken, nil)))
	defer srv.Close()
	for _, c := range []struct{ name, args string }{
		{"list_records", `{"schema":"invoice.v1"}`},
		{"get_record", `{"schema":"invoice.v1","id":"r1"}`},
		{"get_lineage", `{"record_id":"r1"}`},
	} {
		text, isErr := callRead(t, srv, c.name, c.args)
		if !isErr || !strings.Contains(text, "instance database") {
			t.Errorf("%s without a database: isError=%v text=%s", c.name, isErr, text)
		}
	}
}

// The read tools return what the daemon kept, and only what is still within retention.
func TestReadToolsServeKeptRecordsWithinRetention(t *testing.T) {
	svc, st := liveService(t)
	svc = svc.WithRoles([]string{RecordsReadRole})
	ctx := context.Background()
	t.Cleanup(func() { cleanupRecords(t) })
	now := time.Now().UTC()
	put := func(route, id string, ingested time.Time, retention time.Duration) {
		err := st.PutRecord(ctx, pgstore.RecordRow{
			Route: route, Schema: "invoice.v1", RecordID: id,
			RouteVersion: "rv-1", ContractVersion: "sha256:abc",
			Body: map[string]interface{}{"number": "INV-" + id}, IngestedAt: ingested, ExpiresAt: ingested.Add(retention),
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	put("mg-invoices", "kept", now, time.Hour)
	put("mg-invoices", "expired", now.Add(-48*time.Hour), time.Hour)
	const producedBy = "sha256:" + "cd34cd34cd34cd34cd34cd34cd34cd34cd34cd34cd34cd34cd34cd34cd34cd34"
	err := st.PutRecord(ctx, pgstore.RecordRow{
		Route: "mg-invoices", Schema: "invoice.v1", RecordID: "produced",
		RouteVersion: "rv-1", ContractVersion: "sha256:abc", FunctionHash: producedBy,
		Body: map[string]interface{}{"number": "INV-produced"}, IngestedAt: now, ExpiresAt: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(Handler(svc, static(testToken, nil)))
	defer srv.Close()

	text, isErr := callRead(t, srv, "list_records", `{"schema":"invoice.v1","route":"mg-invoices"}`)
	if isErr || !strings.Contains(text, `"kept"`) || strings.Contains(text, `"expired"`) {
		t.Fatalf("list_records = %s (isError %v); want only kept", text, isErr)
	}
	text, _ = callRead(t, srv, "get_record", `{"schema":"invoice.v1","id":"expired"}`)
	if !strings.Contains(text, `"records":[]`) {
		t.Fatalf("get_record for an expired record = %s, want no records", text)
	}
	text, _ = callRead(t, srv, "get_lineage", `{"record_id":"kept"}`)
	if !strings.Contains(text, `"basis":"dim_capture"`) || !strings.Contains(text, `"route_version":"rv-1"`) {
		t.Fatalf("get_lineage = %s; want dim_capture basis with the route version", text)
	}
	// The function that produced a record is part of its lineage; a record no function produced
	// shows an empty hash.
	text, _ = callRead(t, srv, "get_lineage", `{"record_id":"produced"}`)
	if !strings.Contains(text, `"function_hash":"`+producedBy+`"`) {
		t.Fatalf("get_lineage for a function-produced record = %s; want its function_hash", text)
	}
	text, _ = callRead(t, srv, "get_lineage", `{"record_id":"kept"}`)
	if !strings.Contains(text, `"function_hash":""`) {
		t.Fatalf("get_lineage for a record with no producing function = %s; want an empty function_hash", text)
	}
}

// Bad input is refused with a clear tool error.
func TestReadToolsRefuseBadInput(t *testing.T) {
	svc, _ := liveService(t)
	svc = svc.WithRoles([]string{RecordsReadRole})
	srv := httptest.NewServer(Handler(svc, static(testToken, nil)))
	defer srv.Close()
	for _, c := range []struct{ name, args, want string }{
		{"list_records", `{}`, "schema is required"},
		{"list_records", `{"schema":"invoice.v1","limit":501}`, "at most 500"},
		{"list_records", `{"schema":"invoice.v1","since":"yesterday"}`, "RFC 3339"},
		{"get_record", `{"schema":"invoice.v1"}`, "required"},
		{"get_lineage", `{}`, "record_id is required"},
	} {
		text, isErr := callRead(t, srv, c.name, c.args)
		if !isErr || !strings.Contains(text, c.want) {
			t.Errorf("%s %s: isError=%v text=%s; want error containing %q", c.name, c.args, isErr, text, c.want)
		}
	}
}

func cleanupRecords(t *testing.T) {
	t.Helper()
	db := cleanupDB(t)
	if _, err := db.Exec(`DELETE FROM records WHERE route LIKE 'mg-%'`); err != nil {
		t.Errorf("cleanup records: %v", err)
	}
}

// A credential that holds no read role is refused before the database is consulted: with no
// database at all, the refusal is the policy's, which shows the check runs first.
func TestReadsDeniedWithoutTheRecordsRole(t *testing.T) {
	srv := httptest.NewServer(Handler(&Service{}, static(testToken, nil)))
	defer srv.Close()
	for _, c := range []struct{ name, args string }{
		{"list_records", `{"schema":"invoice.v1"}`},
		{"get_record", `{"schema":"invoice.v1","id":"r1"}`},
		{"get_lineage", `{"record_id":"r1"}`},
	} {
		text, isErr := callRead(t, srv, c.name, c.args)
		if !isErr || !strings.Contains(text, "read denied") || !strings.Contains(text, RecordsReadRole) {
			t.Errorf("%s with no roles: isError=%v text=%s; want a policy denial naming %s", c.name, isErr, text, RecordsReadRole)
		}
		if strings.Contains(text, "instance database") {
			t.Errorf("%s: the denial reached the database check: %s", c.name, text)
		}
	}
}

// Other roles do not grant reads: only records:read does.
func TestReadsDeniedForOtherRoles(t *testing.T) {
	svc, _ := liveService(t)
	svc = svc.WithRoles([]string{"ops", "admin"})
	srv := httptest.NewServer(Handler(svc, static(testToken, nil)))
	defer srv.Close()
	text, isErr := callRead(t, srv, "list_records", `{"schema":"invoice.v1"}`)
	if !isErr || !strings.Contains(text, "read denied") {
		t.Fatalf("list_records with other roles = %s (isError %v); want a policy denial", text, isErr)
	}
}
