// Package functions is the function registry: manifests, signed bundles, and the admission check
// that every stored module passes before it reaches the instance database.
package functions

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/naren-chakraview/dim/schemas"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

// MaxModuleBytes caps one module. The module is stored as bytea in the instance database.
const MaxModuleBytes = 5 << 20

// Manifest is a function's metadata. Its canonical JSON is hashed and signed with the module.
type Manifest struct {
	Name          string     `json:"name"`
	Version       string     `json:"version"`
	Description   string     `json:"description"`
	Input         string     `json:"input"`
	Output        string     `json:"output"`
	SideEffects   string     `json:"side_effects"`
	RequiredTools []string   `json:"required_tools,omitempty"`
	RiskClass     string     `json:"risk_class"`
	Tests         []TestCase `json:"tests,omitempty"`
	Origin        Origin     `json:"origin"`
	Scope         string     `json:"scope"`
}

// TestCase is a worked example: the function's output for input should equal expected_output.
type TestCase struct {
	Input          json.RawMessage `json:"input"`
	ExpectedOutput json.RawMessage `json:"expected_output"`
}

// Origin records who or what authored the function. The prompt is held as a hash only: its text is
// kept by the harness, under its own retention (design decision Q5).
type Origin struct {
	Kind         string `json:"kind"`
	Model        string `json:"model,omitempty"`
	PromptSHA256 string `json:"prompt_sha256,omitempty"`
	SessionID    string `json:"session_id,omitempty"`
}

// Version is a parsed semantic version.
type Version struct{ Major, Minor, Patch int }

var (
	nameRE   = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,62}$`)
	semverRE = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
	schemaRE = regexp.MustCompile(`^[a-z][a-z0-9_]*\.v[0-9]+(\[\])?$`)
	sha256RE = regexp.MustCompile(`^[0-9a-f]{64}$`)

	schemaOnce sync.Once
	compiled   *jsonschema.Schema
	schemaErr  error
)

func manifestSchema() (*jsonschema.Schema, error) {
	schemaOnce.Do(func() {
		c := jsonschema.NewCompiler()
		if err := c.AddResource("function.schema.json", bytes.NewReader(schemas.FunctionSchema)); err != nil {
			schemaErr = fmt.Errorf("parse function schema: %w", err)
			return
		}
		compiled, schemaErr = c.Compile("function.schema.json")
	})
	return compiled, schemaErr
}

// ParseManifest validates raw against the manifest schema and the rules the schema cannot
// express. It returns the manifest and its canonical JSON (keys sorted, numbers kept exact), which
// is what the manifest hash and the signature cover.
func ParseManifest(raw []byte) (*Manifest, []byte, error) {
	schema, err := manifestSchema()
	if err != nil {
		return nil, nil, err
	}
	var generic interface{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&generic); err != nil {
		return nil, nil, fmt.Errorf("manifest is not JSON: %w", err)
	}
	if err := schema.Validate(generic); err != nil {
		return nil, nil, fmt.Errorf("manifest: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, nil, fmt.Errorf("manifest: %w", err)
	}
	if err := m.validate(); err != nil {
		return nil, nil, err
	}
	canon, err := json.Marshal(generic)
	if err != nil {
		return nil, nil, fmt.Errorf("canonical manifest: %w", err)
	}
	return &m, canon, nil
}

func (m *Manifest) validate() error {
	if !nameRE.MatchString(m.Name) {
		return fmt.Errorf("manifest: name %q must be a slug", m.Name)
	}
	if !semverRE.MatchString(m.Version) {
		return fmt.Errorf("manifest: version %q must be semver (x.y.z)", m.Version)
	}
	for field, ref := range map[string]string{"input": m.Input, "output": m.Output} {
		if !schemaRE.MatchString(ref) {
			return fmt.Errorf("manifest: %s %q must be a canonical schema reference such as invoice.v1 or invoice.v1[]", field, ref)
		}
	}
	if m.SideEffects == "pure" && len(m.RequiredTools) > 0 {
		return fmt.Errorf("manifest: a pure function cannot require tools (%v)", m.RequiredTools)
	}
	if m.Origin.PromptSHA256 != "" && !sha256RE.MatchString(m.Origin.PromptSHA256) {
		return fmt.Errorf("manifest: origin.prompt_sha256 must be 64 lowercase hex characters")
	}
	return nil
}

// CheckRefs confirms every input and output names a canonical schema that exists.
func (m *Manifest) CheckRefs(known map[string]bool) error {
	for _, ref := range []string{m.Input, m.Output} {
		id := strings.TrimSuffix(ref, "[]")
		if !known[id] {
			return fmt.Errorf("manifest: schema %q is not a canonical schema", id)
		}
	}
	return nil
}

// ParseVersion parses a validated semver string.
func ParseVersion(s string) (Version, error) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return Version{}, fmt.Errorf("version %q must be x.y.z", s)
	}
	var v Version
	nums := []*int{&v.Major, &v.Minor, &v.Patch}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return Version{}, fmt.Errorf("version %q: %w", s, err)
		}
		*nums[i] = n
	}
	return v, nil
}

// Hash returns "sha256:<hex>" for b.
func Hash(b []byte) string {
	sum := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// ValidHash reports whether s has the form sha256:<64 lowercase hex>.
func ValidHash(s string) bool {
	return strings.HasPrefix(s, "sha256:") && sha256RE.MatchString(strings.TrimPrefix(s, "sha256:"))
}

// Ref is a route's pin to one exact module: name@sha256:<hex>.
type Ref struct{ Name, ModuleHash string }

// ParseRef parses name@sha256:<hex>.
func ParseRef(s string) (Ref, error) {
	name, hash, ok := strings.Cut(s, "@")
	if !ok || !nameRE.MatchString(name) || !ValidHash(hash) {
		return Ref{}, fmt.Errorf("function ref %q must be name@sha256:<64 hex>", s)
	}
	return Ref{Name: name, ModuleHash: hash}, nil
}

func (r Ref) String() string { return r.Name + "@" + r.ModuleHash }
