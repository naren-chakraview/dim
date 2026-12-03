package http

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/naren-chakraview/dim/internal/authz"
)

// InboundAuth verifies one inbound request before its body is parsed. body is the
// raw request body exactly as sent. A nil principal with a nil error means the source
// accepts the request without identifying a caller.
type InboundAuth interface {
	Verify(r *http.Request, body []byte) (*authz.Principal, error)
}

var (
	// ErrCredentialMissing means the request carried no credential or signature.
	ErrCredentialMissing = errors.New("credential missing")
	// ErrCredentialInvalid means a credential or signature was present and did not verify.
	ErrCredentialInvalid = errors.New("credential invalid")
	// ErrTimestampStale means the signature verified but the signed timestamp is outside
	// the configured tolerance: a replay of an old, correctly signed request.
	ErrTimestampStale = errors.New("timestamp outside tolerance")
)

// NoAuth accepts every request. Only a source that declares auth: none uses it.
func NoAuth() InboundAuth { return noAuth{} }

type noAuth struct{}

func (noAuth) Verify(*http.Request, []byte) (*authz.Principal, error) { return nil, nil }

// JWTAuth requires a bearer JWT that the validator accepts, and returns its principal.
func JWTAuth(v *authz.JWTValidator) InboundAuth { return jwtAuth{v: v} }

type jwtAuth struct{ v *authz.JWTValidator }

func (a jwtAuth) Verify(r *http.Request, _ []byte) (*authz.Principal, error) {
	token := authz.ExtractBearerToken(r.Header.Get("Authorization"))
	if token == "" {
		return nil, ErrCredentialMissing
	}
	p, err := a.v.ValidateToken(token)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCredentialInvalid, err)
	}
	return p, nil
}

// StaticTokenAuth requires "Authorization: Bearer <token>" to equal token. The comparison
// is constant-time.
func StaticTokenAuth(token []byte) InboundAuth {
	return staticTokenAuth{token: append([]byte(nil), token...)}
}

type staticTokenAuth struct{ token []byte }

func (a staticTokenAuth) Verify(r *http.Request, _ []byte) (*authz.Principal, error) {
	presented := authz.ExtractBearerToken(r.Header.Get("Authorization"))
	if presented == "" {
		return nil, ErrCredentialMissing
	}
	if subtle.ConstantTimeCompare([]byte(presented), a.token) != 1 {
		return nil, ErrCredentialInvalid
	}
	return nil, nil
}

// HMACConfig describes how a sender signs a request body.
type HMACConfig struct {
	Secret []byte
	// Header carries the signature.
	Header string
	// Algorithm is the HMAC hash: "sha256" (default), "sha512", or "sha1".
	Algorithm string
	// Encoding of the signature in the header: "hex" (default) or "base64".
	Encoding string
	// Prefix stripped from the header value before decoding, e.g. "sha256=".
	Prefix string
	// Format is "plain" (default): the header is the signature. "stripe": the header is
	// "t=<unix>,v1=<sig>[,v1=<sig>]" and the signed payload is "<t>.<body>".
	Format string
	// TimestampHeader, when set, names a header with a unix-seconds timestamp. The signed
	// payload becomes "<timestamp>.<body>" and a timestamp outside Tolerance is rejected.
	// Stripe's "t=" is always used this way.
	TimestampHeader string
	// Tolerance bounds |now - timestamp|. Required when a timestamp is signed.
	Tolerance time.Duration
	// Now returns the current time; nil uses time.Now. Tests set it.
	Now func() time.Time
}

// ShopifyWebhookAuth is the Shopify webhook preset: base64 HMAC-SHA256 of the raw body in
// X-Shopify-Hmac-Sha256. Shopify signs no timestamp.
func ShopifyWebhookAuth(secret []byte) HMACConfig {
	return HMACConfig{
		Secret:    secret,
		Header:    "X-Shopify-Hmac-Sha256",
		Algorithm: "sha256",
		Encoding:  "base64",
	}
}

// StripeWebhookAuth is the Stripe webhook preset: "t=<unix>,v1=<hex HMAC-SHA256>" in
// Stripe-Signature, signed over "<t>.<body>". tolerance bounds the accepted age; Stripe's
// own SDKs default to five minutes.
func StripeWebhookAuth(secret []byte, tolerance time.Duration) HMACConfig {
	return HMACConfig{
		Secret:    secret,
		Header:    "Stripe-Signature",
		Algorithm: "sha256",
		Encoding:  "hex",
		Format:    "stripe",
		Tolerance: tolerance,
	}
}

// HMACAuth builds a verifier for one HMAC configuration. It rejects an unusable
// configuration up front, so a bad config cannot start a source that accepts everything.
func HMACAuth(cfg HMACConfig) (InboundAuth, error) {
	if len(cfg.Secret) == 0 {
		return nil, fmt.Errorf("hmac: secret is empty")
	}
	if cfg.Header == "" {
		return nil, fmt.Errorf("hmac: header is required")
	}
	if _, err := hashFor(cfg.Algorithm); err != nil {
		return nil, err
	}
	switch cfg.Encoding {
	case "", "hex", "base64":
	default:
		return nil, fmt.Errorf("hmac: encoding %q is not hex or base64", cfg.Encoding)
	}
	switch cfg.Format {
	case "", "plain", "stripe":
	default:
		return nil, fmt.Errorf("hmac: signature format %q is not plain or stripe", cfg.Format)
	}
	if cfg.Format == "stripe" && cfg.Tolerance <= 0 {
		return nil, fmt.Errorf("hmac: stripe format needs a tolerance greater than zero")
	}
	if cfg.TimestampHeader != "" && cfg.Tolerance <= 0 {
		return nil, fmt.Errorf("hmac: timestamp_header needs a tolerance greater than zero")
	}
	cfg.Secret = append([]byte(nil), cfg.Secret...)
	return hmacAuth{cfg: cfg}, nil
}

type hmacAuth struct{ cfg HMACConfig }

func hashFor(name string) (func() hash.Hash, error) {
	switch name {
	case "", "sha256":
		return sha256.New, nil
	case "sha512":
		return sha512.New, nil
	case "sha1":
		return sha1.New, nil
	}
	return nil, fmt.Errorf("hmac: algorithm %q is not sha256, sha512 or sha1", name)
}

func (a hmacAuth) Verify(r *http.Request, body []byte) (*authz.Principal, error) {
	cfg := a.cfg
	header := r.Header.Get(cfg.Header)
	if header == "" {
		return nil, ErrCredentialMissing
	}

	// Collect the timestamp and the candidate signatures from the header.
	var timestamp string
	var candidates []string
	if cfg.Format == "stripe" {
		for _, part := range strings.Split(header, ",") {
			k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
			if !ok {
				continue
			}
			switch k {
			case "t":
				timestamp = v
			case "v1":
				candidates = append(candidates, v)
			}
		}
		if timestamp == "" || len(candidates) == 0 {
			return nil, fmt.Errorf("%w: stripe header has no t= or v1=", ErrCredentialInvalid)
		}
	} else {
		candidates = []string{strings.TrimPrefix(header, cfg.Prefix)}
	}
	if cfg.TimestampHeader != "" {
		if cfg.Format != "stripe" {
			timestamp = r.Header.Get(cfg.TimestampHeader)
			if timestamp == "" {
				return nil, ErrCredentialMissing
			}
		}
	}

	// The signed payload: "<timestamp>.<body>" when a timestamp is signed, else the body.
	payload := body
	if timestamp != "" && (cfg.Format == "stripe" || cfg.TimestampHeader != "") {
		payload = append([]byte(timestamp+"."), body...)
	}

	// Verify the signature first, then check the age. A stale request that is not
	// correctly signed is simply invalid, and one that is correctly signed is a replay.
	hashFn, _ := hashFor(cfg.Algorithm)
	mac := hmac.New(hashFn, cfg.Secret)
	mac.Write(payload)
	expected := mac.Sum(nil)

	verified := false
	for _, c := range candidates {
		got, err := decodeSig(c, cfg.Encoding)
		if err != nil {
			continue
		}
		// hmac.Equal is constant-time over the raw digest bytes.
		if hmac.Equal(got, expected) {
			verified = true
		}
	}
	if !verified {
		return nil, ErrCredentialInvalid
	}

	if timestamp != "" && (cfg.Format == "stripe" || cfg.TimestampHeader != "") {
		ts, err := strconv.ParseInt(timestamp, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("%w: timestamp is not unix seconds", ErrCredentialInvalid)
		}
		now := time.Now
		if cfg.Now != nil {
			now = cfg.Now
		}
		age := now().Sub(time.Unix(ts, 0))
		if age < 0 {
			age = -age
		}
		if age > cfg.Tolerance {
			return nil, ErrTimestampStale
		}
	}
	return nil, nil
}

func decodeSig(s, encoding string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if encoding == "base64" {
		return base64.StdEncoding.DecodeString(s)
	}
	return hex.DecodeString(s)
}
