package registry

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/policy"
	"github.com/naren-chakraview/dim/internal/sandbox"
)

// A stored function calls dim.get_record and returns what the instance's own store holds, through
// the same grant check as a tool call. Runs against the live database.
func TestGetRecordReadsTheInstanceStore(t *testing.T) {
	st, _, _ := newUpgradeStore(t)
	ctx := context.Background()

	// The function: the get_record fixture, stored and signed like any admitted module.
	fnPub, fnPriv, _ := ed25519.GenerateKey(rand.Reader)
	fnTrust, _ := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(fnPub))
	module, err := os.ReadFile("../sandbox/testdata/get_record.wasm")
	if err != nil {
		t.Fatal(err)
	}
	manifest := `{"name":"auto-getrecord","version":"1.0.0","description":"reads r1 through dim.get_record",` +
		`"input":"invoice.v1","output":"invoice.v1[]","side_effects":"pure","risk_class":"low","scope":"shared",` +
		`"origin":{"kind":"author"},"tests":[]}`
	b, err := functions.Sign(fnPriv, []byte(manifest), module, map[string]bool{"invoice.v1": true})
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(b)
	admitted, err := Install(ctx, st, raw, fnTrust)
	if err != nil {
		t.Fatalf("install: %v", err)
	}

	// The record the function reads: kept for route auto-getrecord, schema invoice.v1, ID r1.
	if err := st.PutRecord(ctx, pgstore.RecordRow{
		Route: "auto-getrecord", Schema: "invoice.v1", RecordID: "r1", RouteVersion: "rv-1", ContractVersion: "sha256:abc",
		Body: json.RawMessage(invoiceSample), IngestedAt: time.Now().UTC(), ExpiresAt: time.Now().UTC().Add(time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	// The grant: a policy key the instance trusts, naming get_record for this run and record.
	polPub, polPriv, _ := ed25519.GenerateKey(rand.Reader)
	polTrust := "ed25519:" + base64.StdEncoding.EncodeToString(polPub)
	cfg, err := sandbox.ConfigFromEnv(func(k string) string {
		switch k {
		case sandbox.PolicyTrustEnv:
			return polTrust
		case sandbox.ToolCeilingEnv:
			return sandbox.ReservedTool
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	eng, err := sandbox.New(ctx, cfg, Source{St: st}, nil, sandbox.WithRecords(Records{St: st}))
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close(ctx)

	now := time.Now()
	g, err := policy.Sign(polPriv, policy.Body{GrantID: "g", IssuedAt: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour),
		RunID: "run-1", Tools: []policy.GrantTool{{Name: "get_record", Args: map[string]interface{}{"schema": "invoice.v1", "id": "r1"}}}})
	if err != nil {
		t.Fatal(err)
	}

	out, err := eng.Invoke(ctx, sandbox.Call{Domain: "d", ModuleHash: admitted.ModuleHash, Input: json.RawMessage(invoiceSample), RunID: "run-1", Grant: &g})
	if err != nil {
		t.Fatalf("granted get_record: %v", err)
	}
	if !strings.Contains(string(out), `"number":"INV-0"`) {
		t.Fatalf("output = %s, want the stored record", out)
	}

	// Without a grant the same function is refused, and the store is not read for it.
	_, err = eng.Invoke(ctx, sandbox.Call{Domain: "d", ModuleHash: admitted.ModuleHash, Input: json.RawMessage(invoiceSample), RunID: "run-1"})
	if !errors.Is(err, sandbox.ErrDenied) {
		t.Fatalf("ungranted get_record: err = %v, want ErrDenied", err)
	}
}
