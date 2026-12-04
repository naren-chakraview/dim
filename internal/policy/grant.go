// Package policy decides whether a function may call a tool. The harness signs a grant per run; dim
// verifies it against a policy trust list and bounds it by the instance's own ceiling. The effective
// permission is the intersection, so a grant can narrow the ceiling but never widen it. No grant,
// a bad grant, or a tool outside the ceiling is a denial.
package policy

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/naren-chakraview/dim/internal/functions"
)

// Errors returned by Verify. Callers test them with errors.Is.
var (
	ErrNoGrant      = errors.New("no grant: tool calls need a harness-signed grant")
	ErrBadGrant     = errors.New("grant does not verify")
	ErrUntrusted    = errors.New("grant issuer is not in the policy trust list")
	ErrExpired      = errors.New("grant has expired or is not yet valid")
	ErrWrongRun     = errors.New("grant is for another run")
	ErrNotGranted   = errors.New("grant does not name this tool")
	ErrNotInCeiling = errors.New("tool is outside this instance's ceiling")
	ErrArgsMismatch = errors.New("call arguments do not match the grant's constraints")
)

// clockSkew allows a grant issued a little in the future, for clocks that disagree.
const clockSkew = time.Minute

// Body is what a grant says, and what its signature covers.
type Body struct {
	GrantID   string      `json:"grant_id"`
	Issuer    string      `json:"issuer"` // key ID of the signing key (functions.KeyID)
	IssuedAt  time.Time   `json:"issued_at"`
	ExpiresAt time.Time   `json:"expires_at"`
	RunID     string      `json:"run_id"`
	Tools     []GrantTool `json:"tools"`
}

// GrantTool names one tool the grant allows. Args, when set, must match the call's arguments
// exactly for each field it lists. Other fields of the call are not constrained.
type GrantTool struct {
	Name string                 `json:"name"`
	Args map[string]interface{} `json:"args,omitempty"`
}

// Grant is a signed Body.
type Grant struct {
	Body      Body   `json:"body"`
	Signature string `json:"signature"` // base64 Ed25519 over signable(Body)
}

// Ceiling is the set of tools this instance may ever call. The zero value denies every tool.
type Ceiling struct{ tools map[string]bool }

// NewCeiling returns a ceiling of the named tools.
func NewCeiling(tools ...string) Ceiling {
	c := Ceiling{tools: map[string]bool{}}
	for _, t := range tools {
		if t = strings.TrimSpace(t); t != "" {
			c.tools[t] = true
		}
	}
	return c
}

// Allows reports whether the ceiling includes tool.
func (c Ceiling) Allows(tool string) bool { return c.tools[tool] }

func signable(b Body) ([]byte, error) {
	raw, err := json.Marshal(b)
	if err != nil {
		return nil, err
	}
	// Canonical JSON: sorted keys, so the same body always signs to the same bytes.
	var generic interface{}
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil, err
	}
	canon, err := json.Marshal(generic)
	if err != nil {
		return nil, err
	}
	return append([]byte("dim-grant-v1\n"), canon...), nil
}

// Sign produces a grant signed with priv. Issuer is set from priv, so the body always names the
// key that signed it.
func Sign(priv ed25519.PrivateKey, b Body) (Grant, error) {
	pub := priv.Public().(ed25519.PublicKey)
	b.Issuer = functions.KeyID(pub)
	msg, err := signable(b)
	if err != nil {
		return Grant{}, err
	}
	return Grant{Body: b, Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, msg))}, nil
}

// Parse decodes a grant from its JSON form.
func Parse(raw []byte) (Grant, error) {
	var g Grant
	if err := json.Unmarshal(raw, &g); err != nil {
		return Grant{}, fmt.Errorf("%w: %v", ErrBadGrant, err)
	}
	return g, nil
}

// Verify checks that g permits a call to tool with args, made in run at now, under the policy trust
// list and the instance ceiling. A nil or empty grant is ErrNoGrant.
func Verify(g *Grant, trust *functions.Trust, ceiling Ceiling, run, tool string, args json.RawMessage, now time.Time) error {
	if g == nil {
		return ErrNoGrant
	}
	pub, ok := trust.Lookup(g.Body.Issuer)
	if !ok {
		return ErrUntrusted
	}
	msg, err := signable(g.Body)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrBadGrant, err)
	}
	sig, err := base64.StdEncoding.DecodeString(g.Signature)
	if err != nil || !ed25519.Verify(pub, msg, sig) {
		return ErrBadGrant
	}
	if now.Before(g.Body.IssuedAt.Add(-clockSkew)) || !now.Before(g.Body.ExpiresAt) {
		return ErrExpired
	}
	if g.Body.RunID != run {
		return ErrWrongRun
	}
	if !ceiling.Allows(tool) {
		return ErrNotInCeiling
	}
	var matched *GrantTool
	for i := range g.Body.Tools {
		if g.Body.Tools[i].Name == tool {
			matched = &g.Body.Tools[i]
			break
		}
	}
	if matched == nil {
		return ErrNotGranted
	}
	if len(matched.Args) > 0 && !argsMatch(matched.Args, args) {
		return ErrArgsMismatch
	}
	return nil
}

// argsMatch reports whether every constrained field equals the call's field, compared as decoded JSON.
func argsMatch(constraints map[string]interface{}, args json.RawMessage) bool {
	var got map[string]interface{}
	dec := json.NewDecoder(bytes.NewReader(args))
	dec.UseNumber()
	if err := dec.Decode(&got); err != nil {
		return false
	}
	for k, want := range constraints {
		have, ok := got[k]
		if !ok || !reflect.DeepEqual(normalize(want), normalize(have)) {
			return false
		}
	}
	return true
}

// normalize turns numbers into one representation so 1 and 1.0 compare equal.
func normalize(v interface{}) interface{} {
	switch x := v.(type) {
	case int:
		return float64(x)
	case int32:
		return float64(x)
	case int64:
		return float64(x)
	case uint64:
		return float64(x)
	case float32:
		return float64(x)
	case json.Number:
		if f, err := x.Float64(); err == nil {
			return f
		}
		return x.String()
	case []interface{}:
		out := make([]interface{}, len(x))
		for i := range x {
			out[i] = normalize(x[i])
		}
		return out
	case map[string]interface{}:
		out := make(map[string]interface{}, len(x))
		for k, val := range x {
			out[k] = normalize(val)
		}
		return out
	}
	return v
}
