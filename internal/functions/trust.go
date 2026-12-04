package functions

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
)

// TrustEnv names the instance's trust list. It is required whenever the instance database is in
// use: a value lists the Ed25519 public keys whose signatures admit a module, and "none" names
// an empty list explicitly. Unset is an error, so an instance cannot start by accident with no
// decision about which signers it trusts.
const TrustEnv = "DIM_FUNCTION_TRUST"

const keyPrefix = "ed25519:"

// Trust maps signer key IDs to public keys.
type Trust struct{ keys map[string]ed25519.PublicKey }

// KeyID is the stable identifier of a public key: "ed25519:" plus 16 hex characters of its SHA-256.
func KeyID(pub ed25519.PublicKey) string {
	sum := sha256.Sum256(pub)
	return keyPrefix + hex.EncodeToString(sum[:])[:16]
}

// ParseTrust reads a trust list. Entries are separated by commas and are either
// "ed25519:<base64 public key>" or "file:<path>", where the file holds one such entry per line
// (blank lines and # comments are ignored).
func ParseTrust(spec string) (*Trust, error) {
	spec = strings.TrimSpace(spec)
	switch spec {
	case "":
		return nil, fmt.Errorf("%s is required: list signer keys, or \"none\" for an empty trust list", TrustEnv)
	case "none":
		return &Trust{keys: map[string]ed25519.PublicKey{}}, nil
	}
	t := &Trust{keys: map[string]ed25519.PublicKey{}}
	for _, entry := range strings.Split(spec, ",") {
		entry = strings.TrimSpace(entry)
		switch {
		case strings.HasPrefix(entry, "file:"):
			data, err := os.ReadFile(strings.TrimPrefix(entry, "file:"))
			if err != nil {
				return nil, fmt.Errorf("%s: %w", TrustEnv, err)
			}
			for _, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				if err := t.add(line); err != nil {
					return nil, err
				}
			}
		case entry == "":
			return nil, fmt.Errorf("%s: empty entry", TrustEnv)
		default:
			if err := t.add(entry); err != nil {
				return nil, err
			}
		}
	}
	return t, nil
}

func (t *Trust) add(entry string) error {
	b64, ok := strings.CutPrefix(entry, keyPrefix)
	if !ok {
		return fmt.Errorf("%s: entry %q must start with %s", TrustEnv, entry, keyPrefix)
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return fmt.Errorf("%s: entry %q is not a base64 Ed25519 public key", TrustEnv, entry)
	}
	pub := ed25519.PublicKey(raw)
	t.keys[KeyID(pub)] = pub
	return nil
}

// Lookup returns the public key for a signer ID.
func (t *Trust) Lookup(keyID string) (ed25519.PublicKey, bool) {
	if t == nil {
		return nil, false
	}
	pub, ok := t.keys[keyID]
	return pub, ok
}

// Len is the number of trusted keys.
func (t *Trust) Len() int {
	if t == nil {
		return 0
	}
	return len(t.keys)
}

// ErrUntrustedSigner is returned when a bundle's signer is not in the trust list.
var ErrUntrustedSigner = errors.New("signer is not in the trust list")

// ErrBadSignature is returned when a signature does not cover the module and manifest it arrived with.
var ErrBadSignature = errors.New("signature does not verify: the module or manifest was changed, or was not signed by this key")
