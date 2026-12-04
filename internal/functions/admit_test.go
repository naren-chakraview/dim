package functions

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/schemas"
)

const validManifest = `{"name":"invoice-total","version":"1.0.0","description":"Sum invoice line totals",` +
	`"input":"invoice.v1","output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared",` +
	`"origin":{"kind":"author"}}`

func known() map[string]bool { return schemas.CanonicalIDs() }

func newKey(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return priv
}

func trustFor(t *testing.T, priv ed25519.PrivateKey) *Trust {
	t.Helper()
	pub := priv.Public().(ed25519.PublicKey)
	tr, err := ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(pub))
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

func bundleJSON(t *testing.T, b Bundle) []byte {
	t.Helper()
	raw, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// A module signed by a trusted key is admitted, and the hashes come from the bytes admitted.
func TestAdmitAcceptsASignedModule(t *testing.T) {
	priv := newKey(t)
	module := []byte("module-bytes-v1")
	b, err := Sign(priv, []byte(validManifest), module, known())
	if err != nil {
		t.Fatal(err)
	}
	got, err := Admit(bundleJSON(t, b), trustFor(t, priv), known())
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if got.ModuleHash != Hash(module) {
		t.Errorf("module hash = %s, want %s", got.ModuleHash, Hash(module))
	}
	if got.Manifest.Name != "invoice-total" || got.Version != (Version{1, 0, 0}) {
		t.Errorf("manifest = %+v version %+v", got.Manifest, got.Version)
	}
}

// A module changed after signing is refused: the signature covers the module bytes.
func TestAdmitRefusesATamperedModule(t *testing.T) {
	priv := newKey(t)
	b, _ := Sign(priv, []byte(validManifest), []byte("original"), known())
	b.Module = base64.StdEncoding.EncodeToString([]byte("tampered"))
	_, err := Admit(bundleJSON(t, b), trustFor(t, priv), known())
	if !errors.Is(err, ErrBadSignature) {
		t.Fatalf("err = %v, want ErrBadSignature", err)
	}
}

// A manifest changed after signing is refused: the signature covers the manifest hash.
func TestAdmitRefusesATamperedManifest(t *testing.T) {
	priv := newKey(t)
	b, _ := Sign(priv, []byte(validManifest), []byte("m"), known())
	b.Manifest = json.RawMessage(strings.Replace(string(b.Manifest), "Sum invoice line totals", "Drop all rows", 1))
	_, err := Admit(bundleJSON(t, b), trustFor(t, priv), known())
	if !errors.Is(err, ErrBadSignature) {
		t.Fatalf("err = %v, want ErrBadSignature", err)
	}
}

// An unsigned bundle has no signature that verifies, so it is refused.
func TestAdmitRefusesAnUnsignedModule(t *testing.T) {
	priv := newKey(t)
	b, _ := Sign(priv, []byte(validManifest), []byte("m"), known())
	b.Signature = ""
	_, err := Admit(bundleJSON(t, b), trustFor(t, priv), known())
	if !errors.Is(err, ErrBadSignature) {
		t.Fatalf("err = %v, want ErrBadSignature", err)
	}
}

// A module signed by a key outside the trust list is refused, even with a valid signature.
func TestAdmitRefusesAnUntrustedSigner(t *testing.T) {
	signer := newKey(t)
	other := newKey(t)
	b, _ := Sign(signer, []byte(validManifest), []byte("m"), known())
	_, err := Admit(bundleJSON(t, b), trustFor(t, other), known())
	if !errors.Is(err, ErrUntrustedSigner) {
		t.Fatalf("err = %v, want ErrUntrustedSigner", err)
	}
	// With the empty trust list, nothing is admitted.
	none, _ := ParseTrust("none")
	if _, err := Admit(bundleJSON(t, b), none, known()); !errors.Is(err, ErrUntrustedSigner) {
		t.Fatalf("with none: err = %v, want ErrUntrustedSigner", err)
	}
}

// A module over the size limit is refused before its manifest or signature is looked at.
func TestAdmitRefusesAnOversizeModule(t *testing.T) {
	priv := newKey(t)
	big := make([]byte, MaxModuleBytes+1)
	b := Bundle{
		Manifest:    json.RawMessage(validManifest),
		Module:      base64.StdEncoding.EncodeToString(big),
		SignerKeyID: KeyID(priv.Public().(ed25519.PublicKey)),
		Signature:   "",
	}
	if _, err := Admit(bundleJSON(t, b), trustFor(t, priv), known()); err == nil || !strings.Contains(err.Error(), "limit") {
		t.Fatalf("err = %v, want a size error", err)
	}
}

// Manifest rules the schema cannot express, and the schema rules, are refused.
func TestManifestRefusals(t *testing.T) {
	cases := map[string]struct{ manifest, want string }{
		"pure with tools": {
			`{"name":"f","version":"1.0.0","description":"d","input":"invoice.v1","output":"invoice.v1","side_effects":"pure","required_tools":["x"],"risk_class":"low","scope":"shared","origin":{"kind":"author"}}`,
			"pure function cannot require tools",
		},
		"bad name": {
			`{"name":"Bad Name","version":"1.0.0","description":"d","input":"invoice.v1","output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared","origin":{"kind":"author"}}`,
			"name",
		},
		"bad version": {
			`{"name":"f","version":"1.0","description":"d","input":"invoice.v1","output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared","origin":{"kind":"author"}}`,
			"version",
		},
		"missing description": {
			`{"name":"f","version":"1.0.0","input":"invoice.v1","output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared","origin":{"kind":"author"}}`,
			"description",
		},
		"unknown field": {
			`{"name":"f","version":"1.0.0","description":"d","input":"invoice.v1","output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared","origin":{"kind":"author"},"extra":1}`,
			"extra",
		},
		"bad prompt hash": {
			`{"name":"f","version":"1.0.0","description":"d","input":"invoice.v1","output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared","origin":{"kind":"agent","prompt_sha256":"abc"}}`,
			"prompt_sha256",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, _, err := ParseManifest([]byte(c.manifest))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err = %v, want one mentioning %q", err, c.want)
			}
		})
	}
}

// A schema reference must name a canonical schema that exists.
func TestSchemaReferencesMustBeCanonical(t *testing.T) {
	m, _, err := ParseManifest([]byte(strings.Replace(validManifest, `"output":"invoice.v1"`, `"output":"widget.v1"`, 1)))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := m.CheckRefs(known()); err == nil || !strings.Contains(err.Error(), "widget") {
		t.Fatalf("CheckRefs = %v, want a widget refusal", err)
	}
	m, _, _ = ParseManifest([]byte(strings.Replace(validManifest, `"input":"invoice.v1"`, `"input":"invoice.v1[]"`, 1)))
	if err := m.CheckRefs(known()); err != nil {
		t.Fatalf("array of a canonical schema should pass: %v", err)
	}
}

// Key order in the manifest does not change its hash: the canonical form sorts keys.
func TestManifestHashIgnoresKeyOrder(t *testing.T) {
	reordered := `{"scope":"shared","origin":{"kind":"author"},"risk_class":"low","side_effects":"pure",` +
		`"output":"invoice.v1","input":"invoice.v1","description":"Sum invoice line totals","version":"1.0.0","name":"invoice-total"}`
	_, a, err := ParseManifest([]byte(validManifest))
	if err != nil {
		t.Fatal(err)
	}
	_, b, err := ParseManifest([]byte(reordered))
	if err != nil {
		t.Fatal(err)
	}
	if Hash(a) != Hash(b) {
		t.Fatalf("hashes differ for reordered keys:\n%s\n%s", a, b)
	}
}

// Trust is required: an unset list is an error, "none" is an empty list, and entries must be keys.
func TestParseTrust(t *testing.T) {
	if _, err := ParseTrust(""); err == nil {
		t.Fatal("unset trust must be an error")
	}
	none, err := ParseTrust("none")
	if err != nil || none.Len() != 0 {
		t.Fatalf("none: len %d err %v", none.Len(), err)
	}
	priv := newKey(t)
	pub := priv.Public().(ed25519.PublicKey)
	entry := "ed25519:" + base64.StdEncoding.EncodeToString(pub)
	if _, err := ParseTrust(entry); err != nil {
		t.Fatalf("valid entry: %v", err)
	}
	for _, bad := range []string{"rsa:abc", "ed25519:not-base64!", "ed25519:" + base64.StdEncoding.EncodeToString([]byte("short"))} {
		if _, err := ParseTrust(bad); err == nil {
			t.Errorf("ParseTrust(%q) accepted a bad entry", bad)
		}
	}

	file := filepath.Join(t.TempDir(), "trust.txt")
	if err := os.WriteFile(file, []byte("# signers\n\n"+entry+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fromFile, err := ParseTrust("file:" + file)
	if err != nil || fromFile.Len() != 1 {
		t.Fatalf("file: len %d err %v", fromFile.Len(), err)
	}
	if _, ok := fromFile.Lookup(KeyID(pub)); !ok {
		t.Fatal("key from file not found by its ID")
	}
}

func TestParseRef(t *testing.T) {
	hash := Hash([]byte("x"))
	if r, err := ParseRef("invoice-total@" + hash); err != nil || r.ModuleHash != hash {
		t.Fatalf("valid ref: %+v %v", r, err)
	}
	for _, bad := range []string{"invoice-total", "Bad@" + hash, "f@sha256:xyz", "f@" + strings.Repeat("a", 64)} {
		if _, err := ParseRef(bad); err == nil {
			t.Errorf("ParseRef(%q) accepted a bad ref", bad)
		}
	}
}

// Signing a manifest that would be refused at admission is refused up front.
func TestSignRefusesAnInvalidManifest(t *testing.T) {
	priv := newKey(t)
	if _, err := Sign(priv, []byte(`{"name":"f"}`), []byte("m"), known()); err == nil {
		t.Fatal("sign accepted an invalid manifest")
	}
}
