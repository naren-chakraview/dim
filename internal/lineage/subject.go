package lineage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/naren-chakraview/dim/internal/secrets"
)

// SubjectHash is the keyed hash of a subject ID: HMAC-SHA256 under the instance's lineage key, hex-encoded.
// Lineage and purge evidence store this in place of the subject ID (decision B). The key is what stops
// a guessable subject ID from being recovered by trying candidates, so an unkeyed hash is not used.
// Purge by subject computes the same value from the subject it is given.
func SubjectHash(key []byte, subject string) string {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(subject))
	return hex.EncodeToString(mac.Sum(nil))
}

// Environment variables that name the subject-hash key. The daemon and the CLI read the same two.
const (
	KeyDomainEnv = "DIM_LINEAGE_DOMAIN"
	KeySecretEnv = "DIM_LINEAGE_KEY_SECRET"
)

// LoadSubjectKey reads the subject-hash key: the secret named name, in domain. The daemon and the CLI both
// load it this way, so a subject hashes the same in each. An empty key is refused.
func LoadSubjectKey(r *secrets.Resolver, domain, name string) ([]byte, error) {
	if name == "" || domain == "" {
		return nil, fmt.Errorf("the subject-hash key is a named secret: set its name and domain")
	}
	key, err := secrets.ResolveScoped(r, domain, "${SECRET:"+name+"}")
	if err != nil {
		return nil, fmt.Errorf("subject-hash key: %w", err)
	}
	if key == "" {
		return nil, fmt.Errorf("subject-hash key: secret %q is empty", name)
	}
	return []byte(key), nil
}
