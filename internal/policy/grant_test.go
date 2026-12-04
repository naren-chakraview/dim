package policy

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/functions"
)

var t0 = time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)

func keys(t *testing.T) (ed25519.PrivateKey, *functions.Trust) {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub := priv.Public().(ed25519.PublicKey)
	tr, err := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(pub))
	if err != nil {
		t.Fatal(err)
	}
	return priv, tr
}

func body(run string, tools ...GrantTool) Body {
	return Body{GrantID: "g-1", IssuedAt: t0, ExpiresAt: t0.Add(time.Hour), RunID: run, Tools: tools}
}

// A grant from a trusted key, for a tool in the grant and the ceiling, permits the call.
func TestValidGrantPermitsTheCall(t *testing.T) {
	priv, trust := keys(t)
	g, err := Sign(priv, body("run-1", GrantTool{Name: "lookup"}))
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(&g, trust, NewCeiling("lookup"), "run-1", "lookup", json.RawMessage(`{}`), t0.Add(time.Minute)); err != nil {
		t.Fatalf("valid grant: %v", err)
	}
}

// Each way a grant can fail is a denial with its own error.
func TestEveryDenialIsRefused(t *testing.T) {
	priv, trust := keys(t)
	other, _ := keys(t)
	good, _ := Sign(priv, body("run-1", GrantTool{Name: "lookup"}))
	expired, _ := Sign(priv, Body{GrantID: "e", IssuedAt: t0.Add(-2 * time.Hour), ExpiresAt: t0.Add(-time.Hour), RunID: "run-1", Tools: []GrantTool{{Name: "lookup"}}})
	ceilingOnly := NewCeiling("lookup")
	now := t0.Add(time.Minute)

	tampered := good
	tampered.Body.Tools = []GrantTool{{Name: "delete_everything"}}
	fromOther, _ := Sign(other, body("run-1", GrantTool{Name: "lookup"}))
	untrusted := fromOther

	cases := []struct {
		name    string
		grant   *Grant
		run     string
		tool    string
		ceiling Ceiling
		want    error
	}{
		{"no grant", nil, "run-1", "lookup", ceilingOnly, ErrNoGrant},
		{"tampered body", &tampered, "run-1", "delete_everything", NewCeiling("delete_everything"), ErrBadGrant},
		{"untrusted issuer", &untrusted, "run-1", "lookup", ceilingOnly, ErrUntrusted},
		{"expired", &expired, "run-1", "lookup", ceilingOnly, ErrExpired},
		{"another run", &good, "run-2", "lookup", ceilingOnly, ErrWrongRun},
		{"tool outside the ceiling", &good, "run-1", "lookup", NewCeiling("other"), ErrNotInCeiling},
		{"tool not in the grant", &good, "run-1", "send_email", NewCeiling("send_email"), ErrNotGranted},
		{"empty ceiling denies everything", &good, "run-1", "lookup", Ceiling{}, ErrNotInCeiling},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Verify(c.grant, trust, c.ceiling, c.run, c.tool, json.RawMessage(`{}`), now)
			if !errors.Is(err, c.want) {
				t.Fatalf("err = %v, want %v", err, c.want)
			}
		})
	}
}

// A grant is not yet valid before its issue time (with skew allowed), and a signature from a key
// that is not the body's issuer fails.
func TestNotYetValidAndWrongSigner(t *testing.T) {
	priv, trust := keys(t)
	g, _ := Sign(priv, body("run-1", GrantTool{Name: "lookup"}))
	if err := Verify(&g, trust, NewCeiling("lookup"), "run-1", "lookup", nil, t0.Add(-time.Hour)); !errors.Is(err, ErrExpired) {
		t.Fatalf("before issue: %v", err)
	}
	forged := g
	forged.Signature = base64.StdEncoding.EncodeToString(make([]byte, ed25519.SignatureSize))
	if err := Verify(&forged, trust, NewCeiling("lookup"), "run-1", "lookup", nil, t0.Add(time.Minute)); !errors.Is(err, ErrBadGrant) {
		t.Fatalf("forged signature: %v", err)
	}
}

// Argument constraints are exact: a listed field must equal the call's value, and an unlisted
// field is not constrained.
func TestArgumentConstraintsAreExact(t *testing.T) {
	priv, trust := keys(t)
	g, _ := Sign(priv, body("run-1", GrantTool{Name: "lookup", Args: map[string]interface{}{"account": "A-7", "limit": 10}}))
	ceiling := NewCeiling("lookup")
	now := t0.Add(time.Minute)
	cases := map[string]struct {
		args string
		want error
	}{
		"exact match":            {`{"account":"A-7","limit":10}`, nil},
		"extra field allowed":    {`{"account":"A-7","limit":10,"note":"x"}`, nil},
		"different account":      {`{"account":"A-8","limit":10}`, ErrArgsMismatch},
		"different limit":        {`{"account":"A-7","limit":11}`, ErrArgsMismatch},
		"missing constrained":    {`{"limit":10}`, ErrArgsMismatch},
		"not an object":          {`[1,2]`, ErrArgsMismatch},
		"limit as string is not": {`{"account":"A-7","limit":"10"}`, ErrArgsMismatch},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			err := Verify(&g, trust, ceiling, "run-1", "lookup", json.RawMessage(c.args), now)
			if !errors.Is(err, c.want) && !(c.want == nil && err == nil) {
				t.Fatalf("err = %v, want %v", err, c.want)
			}
		})
	}
}

// Signing and parsing round-trip: a grant that is stored and read back still verifies.
func TestGrantRoundTripsThroughJSON(t *testing.T) {
	priv, trust := keys(t)
	g, _ := Sign(priv, body("run-1", GrantTool{Name: "lookup"}))
	raw, _ := json.Marshal(g)
	back, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := Verify(&back, trust, NewCeiling("lookup"), "run-1", "lookup", nil, t0.Add(time.Minute)); err != nil {
		t.Fatalf("after round trip: %v", err)
	}
}
