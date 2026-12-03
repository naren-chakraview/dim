package factory

import (
	"fmt"
	"time"

	"github.com/naren-chakraview/dim/internal/adapters/http"
	"github.com/naren-chakraview/dim/internal/authz"
	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// buildInboundAuth turns an HTTP source's declared auth into its verifier. A source with
// no auth block is an error here too, so a config that somehow skipped load-time
// validation still cannot start an open endpoint.
func buildInboundAuth(name string, raw interface{}, domain string, resolver *secrets.Resolver) (http.InboundAuth, error) {
	spec, err := config.ParseSourceAuth(raw)
	if err != nil {
		return nil, fmt.Errorf("source %q: %w", name, err)
	}
	secret := func(field, value string) (string, error) {
		resolved, err := secrets.ResolveScoped(resolver, domain, value)
		if err != nil {
			return "", fmt.Errorf("source %q: auth %s: %w", name, field, err)
		}
		return resolved, nil
	}

	switch spec.Mode {
	case "none":
		return http.NoAuth(), nil

	case "jwt":
		if spec.PublicKey != "" {
			pem, err := secret("public_key", spec.PublicKey)
			if err != nil {
				return nil, err
			}
			v, err := authz.NewJWTValidatorFromPEM(pem)
			if err != nil {
				return nil, fmt.Errorf("source %q: auth: %w", name, err)
			}
			return http.JWTAuth(v), nil
		}
		key, err := secret("secret", spec.Secret)
		if err != nil {
			return nil, err
		}
		return http.JWTAuth(authz.NewJWTValidatorWithSecret(key)), nil

	case "static_token":
		token, err := secret("token", spec.Token)
		if err != nil {
			return nil, err
		}
		return http.StaticTokenAuth([]byte(token)), nil

	case "hmac":
		key, err := secret("secret", spec.Secret)
		if err != nil {
			return nil, err
		}
		cfg, err := hmacConfigFor(spec, []byte(key))
		if err != nil {
			return nil, fmt.Errorf("source %q: auth: %w", name, err)
		}
		a, err := http.HMACAuth(cfg)
		if err != nil {
			return nil, fmt.Errorf("source %q: auth: %w", name, err)
		}
		return a, nil
	}
	return nil, fmt.Errorf("source %q: auth mode %q is not supported", name, spec.Mode)
}

// hmacConfigFor fills an HMAC configuration from the spec, with the preset's values
// where the preset sets them. Explicit fields in the spec win over the preset.
func hmacConfigFor(spec *config.SourceAuthSpec, secret []byte) (http.HMACConfig, error) {
	var cfg http.HMACConfig
	switch spec.Preset {
	case "shopify":
		cfg = http.ShopifyWebhookAuth(secret)
	case "stripe":
		tol, err := time.ParseDuration(spec.Tolerance)
		if err != nil {
			return cfg, fmt.Errorf("stripe tolerance: %w", err)
		}
		cfg = http.StripeWebhookAuth(secret, tol)
	default:
		cfg = http.HMACConfig{Secret: secret}
	}
	if spec.Header != "" {
		cfg.Header = spec.Header
	}
	if spec.Algorithm != "" {
		cfg.Algorithm = spec.Algorithm
	}
	if spec.Encoding != "" {
		cfg.Encoding = spec.Encoding
	}
	if spec.Prefix != "" {
		cfg.Prefix = spec.Prefix
	}
	if spec.SignatureFormat != "" {
		cfg.Format = spec.SignatureFormat
	}
	if spec.TimestampHeader != "" {
		cfg.TimestampHeader = spec.TimestampHeader
	}
	if spec.Tolerance != "" && spec.Preset != "stripe" {
		tol, err := time.ParseDuration(spec.Tolerance)
		if err != nil {
			return cfg, fmt.Errorf("tolerance: %w", err)
		}
		cfg.Tolerance = tol
	}
	if cfg.TimestampHeader != "" && cfg.Tolerance == 0 {
		cfg.Tolerance = 5 * time.Minute
	}
	return cfg, nil
}
