package functions

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
)

// Bundle is a signed function as it travels: the manifest, the module, and the signature over
// both. The bundle carries no hashes of its own; admission recomputes them, so nothing declared
// by the bundle is trusted.
type Bundle struct {
	Manifest    json.RawMessage `json:"manifest"`
	Module      string          `json:"module"`    // base64
	SignerKeyID string          `json:"signer"`    // see KeyID
	Signature   string          `json:"signature"` // base64
}

// signable is what the signature covers: a domain tag, the module hash and the manifest hash.
// Covering both means neither can change without breaking the signature.
func signable(moduleHash, manifestHash string) []byte {
	return []byte("dim-function-v1\n" + moduleHash + "\n" + manifestHash)
}

// Sign builds a bundle. manifestRaw is validated before signing, so a signer cannot produce a
// bundle that admission would refuse for its manifest.
func Sign(priv ed25519.PrivateKey, manifestRaw, module []byte, known map[string]bool) (Bundle, error) {
	m, canon, err := ParseManifest(manifestRaw)
	if err != nil {
		return Bundle{}, err
	}
	if err := m.CheckRefs(known); err != nil {
		return Bundle{}, err
	}
	if len(module) > MaxModuleBytes {
		return Bundle{}, fmt.Errorf("module is %d bytes; the limit is %d", len(module), MaxModuleBytes)
	}
	pub := priv.Public().(ed25519.PublicKey)
	sig := ed25519.Sign(priv, signable(Hash(module), Hash(canon)))
	return Bundle{
		Manifest:    canon,
		Module:      base64.StdEncoding.EncodeToString(module),
		SignerKeyID: KeyID(pub),
		Signature:   base64.StdEncoding.EncodeToString(sig),
	}, nil
}

// Admitted is a bundle that passed every check, with the hashes it was stored under.
type Admitted struct {
	Manifest      *Manifest
	ManifestCanon []byte
	ManifestHash  string
	ModuleHash    string
	Module        []byte
	SignerKeyID   string
	Signature     string
	Version       Version
}

// Admit is the only way a module gets into the registry. It refuses, with no partial effect:
//   - a module over MaxModuleBytes;
//   - a manifest that fails validation;
//   - a schema reference that is not a canonical schema;
//   - a signer that is not in the trust list (ErrUntrustedSigner);
//   - a signature that does not cover this module and manifest (ErrBadSignature).
func Admit(raw []byte, trust *Trust, known map[string]bool) (*Admitted, error) {
	var b Bundle
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("bundle is not JSON: %w", err)
	}
	module, err := base64.StdEncoding.DecodeString(b.Module)
	if err != nil {
		return nil, fmt.Errorf("bundle module is not base64: %w", err)
	}
	if len(module) > MaxModuleBytes {
		return nil, fmt.Errorf("module is %d bytes; the limit is %d", len(module), MaxModuleBytes)
	}
	m, canon, err := ParseManifest(b.Manifest)
	if err != nil {
		return nil, err
	}
	if err := m.CheckRefs(known); err != nil {
		return nil, err
	}
	pub, ok := trust.Lookup(b.SignerKeyID)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUntrustedSigner, b.SignerKeyID)
	}
	sig, err := base64.StdEncoding.DecodeString(b.Signature)
	if err != nil {
		return nil, fmt.Errorf("bundle signature is not base64: %w", err)
	}
	moduleHash := Hash(module)
	manifestHash := Hash(canon)
	if !ed25519.Verify(pub, signable(moduleHash, manifestHash), sig) {
		return nil, ErrBadSignature
	}
	v, err := ParseVersion(m.Version)
	if err != nil {
		return nil, err
	}
	return &Admitted{
		Manifest: m, ManifestCanon: canon, ManifestHash: manifestHash, ModuleHash: moduleHash,
		Module: module, SignerKeyID: b.SignerKeyID, Signature: b.Signature, Version: v,
	}, nil
}
