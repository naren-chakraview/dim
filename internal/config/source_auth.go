package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrSourceAuthMissing means an HTTP source has no auth block. The source fails closed:
// it is refused at load, never started unauthenticated.
var ErrSourceAuthMissing = errors.New("missing auth block")

// SourceAuthSpec is the inbound authentication of one HTTP source, declared as
// sources.<name>.auth. Mode is one of: none, jwt, hmac, static_token. The presets
// "shopify" and "stripe" are hmac configurations with the vendor's header and encoding.
type SourceAuthSpec struct {
	Mode   string `json:"mode,omitempty"`
	Preset string `json:"preset,omitempty"`

	// Secret is a ${SECRET:...} reference (or a literal, for tests). Used by hmac and by
	// jwt in HMAC mode.
	Secret string `json:"secret,omitempty"`
	// PublicKey is a PEM RSA public key for jwt mode. Use instead of Secret.
	PublicKey string `json:"public_key,omitempty"`
	// Token is a ${SECRET:...} reference for static_token mode.
	Token string `json:"token,omitempty"`

	// hmac options; empty means the default for the mode or preset.
	Header          string `json:"header,omitempty"`
	Algorithm       string `json:"algorithm,omitempty"`
	Encoding        string `json:"encoding,omitempty"`
	Prefix          string `json:"prefix,omitempty"`
	SignatureFormat string `json:"signature_format,omitempty"`
	TimestampHeader string `json:"timestamp_header,omitempty"`
	// Tolerance is a Go duration such as "5m", bounding a signed timestamp's age.
	Tolerance string `json:"tolerance,omitempty"`
}

// ParseSourceAuth reads one source's auth value: the string "none", or an object. It
// rejects unknown keys and any mode or preset it does not support, so a typo cannot
// silently weaken a source.
func ParseSourceAuth(raw interface{}) (*SourceAuthSpec, error) {
	if raw == nil {
		return nil, ErrSourceAuthMissing
	}
	if s, ok := raw.(string); ok {
		if s == "none" {
			return &SourceAuthSpec{Mode: "none"}, nil
		}
		return nil, fmt.Errorf("auth %q is not valid: use auth: none or an auth object with a mode", s)
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	var spec SourceAuthSpec
	dec := json.NewDecoder(bytes.NewReader(encoded))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&spec); err != nil {
		return nil, fmt.Errorf("auth: %w", err)
	}
	if err := spec.validate(); err != nil {
		return nil, err
	}
	return &spec, nil
}

func (s *SourceAuthSpec) validate() error {
	switch s.Preset {
	case "":
	case "shopify", "stripe":
		if s.Mode != "" && s.Mode != "hmac" {
			return fmt.Errorf("auth preset %q is an hmac configuration; mode must be hmac or unset, not %q", s.Preset, s.Mode)
		}
		s.Mode = "hmac"
	default:
		return fmt.Errorf("auth preset %q is not one of: shopify, stripe", s.Preset)
	}

	switch s.Mode {
	case "none":
		return nil
	case "jwt":
		if (s.Secret == "") == (s.PublicKey == "") {
			return fmt.Errorf("auth mode jwt needs exactly one of secret or public_key")
		}
	case "hmac":
		if s.Secret == "" {
			return fmt.Errorf("auth mode hmac needs secret (a ${SECRET:...} reference)")
		}
		if s.Preset == "" && s.Header == "" {
			return fmt.Errorf("auth mode hmac needs header (the header carrying the signature), or a preset")
		}
		if s.Preset == "stripe" && s.Tolerance == "" {
			return fmt.Errorf("auth preset stripe needs tolerance (for example \"5m\")")
		}
	case "static_token":
		if s.Token == "" {
			return fmt.Errorf("auth mode static_token needs token (a ${SECRET:...} reference)")
		}
	case "":
		return fmt.Errorf("auth needs a mode (none, jwt, hmac, static_token) or a preset (shopify, stripe)")
	default:
		return fmt.Errorf("auth mode %q is not one of: none, jwt, hmac, static_token", s.Mode)
	}
	// Shared secrets and tokens must come from the secret store, never sit in the YAML.
	for field, v := range map[string]string{"secret": s.Secret, "token": s.Token} {
		if v != "" && !strings.Contains(v, "${SECRET:") {
			return fmt.Errorf("auth %s must be a ${SECRET:...} reference, not a literal value", field)
		}
	}
	if s.Tolerance != "" {
		d, err := time.ParseDuration(s.Tolerance)
		if err != nil || d <= 0 {
			return fmt.Errorf("auth tolerance %q must be a positive duration such as \"5m\"", s.Tolerance)
		}
	}
	return nil
}

// ValidateSourceAuth requires every HTTP source to declare auth. A config with routes and
// no sources: block is refused too: the implicit HTTP source it would create has no
// auth block to declare. Configs with no routes start no source and are not checked.
func ValidateSourceAuth(cfg *RouteConfig) error {
	if len(cfg.Routes) == 0 {
		return nil
	}
	if len(cfg.Sources) == 0 {
		return fmt.Errorf("config has routes but no sources: block; dim would start an HTTP source with no auth block. " +
			"Declare sources: with an http source and auth: none, or an auth mode (jwt, hmac, static_token)")
	}
	for name, src := range cfg.Sources {
		if src.Type != "http" {
			continue
		}
		if _, err := ParseSourceAuth(src.Auth); err != nil {
			if errors.Is(err, ErrSourceAuthMissing) {
				return fmt.Errorf("source %q is type http and has no auth block: declare auth: none, or auth with a mode (jwt, hmac, static_token) or a preset (shopify, stripe)", name)
			}
			return fmt.Errorf("source %q: %w", name, err)
		}
	}
	return nil
}
