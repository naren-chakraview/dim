package lineage

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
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
