package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseSourceAuthAcceptsDeclaredForms(t *testing.T) {
	cases := map[string]struct {
		raw  interface{}
		mode string
	}{
		"none string":      {"none", "none"},
		"jwt secret":       {map[string]interface{}{"mode": "jwt", "secret": "${SECRET:jwt}"}, "jwt"},
		"jwt public key":   {map[string]interface{}{"mode": "jwt", "public_key": "-----BEGIN PUBLIC KEY-----"}, "jwt"},
		"static token":     {map[string]interface{}{"mode": "static_token", "token": "${SECRET:tok}"}, "static_token"},
		"generic hmac":     {map[string]interface{}{"mode": "hmac", "header": "X-Sig", "secret": "${SECRET:k}", "timestamp_header": "X-Ts", "tolerance": "5m"}, "hmac"},
		"shopify preset":   {map[string]interface{}{"preset": "shopify", "secret": "${SECRET:shop}"}, "hmac"},
		"stripe preset":    {map[string]interface{}{"preset": "stripe", "secret": "${SECRET:whsec}", "tolerance": "5m"}, "hmac"},
		"stripe with mode": {map[string]interface{}{"mode": "hmac", "preset": "stripe", "secret": "${SECRET:whsec}", "tolerance": "5m"}, "hmac"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			spec, err := ParseSourceAuth(tc.raw)
			if err != nil {
				t.Fatalf("ParseSourceAuth: %v", err)
			}
			if spec.Mode != tc.mode {
				t.Errorf("mode = %q, want %q", spec.Mode, tc.mode)
			}
		})
	}
}

func TestParseSourceAuthRefusesWhatItCannotVerify(t *testing.T) {
	cases := map[string]struct {
		raw  interface{}
		want string
	}{
		"missing block":            {nil, "missing auth block"},
		"unknown string":           {"yes", "not valid"},
		"unknown key":              {map[string]interface{}{"mode": "hmac", "header": "X", "secrt": "${SECRET:k}"}, "unknown field"},
		"unknown mode":             {map[string]interface{}{"mode": "basic"}, "not one of"},
		"no mode or preset":        {map[string]interface{}{"secret": "${SECRET:k}"}, "needs a mode"},
		"unknown preset":           {map[string]interface{}{"preset": "github", "secret": "${SECRET:k}"}, "not one of"},
		"literal hmac secret":      {map[string]interface{}{"mode": "hmac", "header": "X", "secret": "hunter2"}, "must be a ${SECRET:...} reference"},
		"literal token":            {map[string]interface{}{"mode": "static_token", "token": "abc"}, "must be a ${SECRET:...} reference"},
		"hmac without header":      {map[string]interface{}{"mode": "hmac", "secret": "${SECRET:k}"}, "needs header"},
		"stripe without tolerance": {map[string]interface{}{"preset": "stripe", "secret": "${SECRET:k}"}, "needs tolerance"},
		"bad tolerance":            {map[string]interface{}{"mode": "hmac", "header": "X", "secret": "${SECRET:k}", "tolerance": "soon"}, "positive duration"},
		"jwt with both keys":       {map[string]interface{}{"mode": "jwt", "secret": "${SECRET:k}", "public_key": "pem"}, "exactly one of"},
		"preset conflicts mode":    {map[string]interface{}{"mode": "jwt", "preset": "shopify", "secret": "${SECRET:k}"}, "must be hmac"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := ParseSourceAuth(tc.raw)
			if err == nil {
				t.Fatalf("ParseSourceAuth accepted %v; want an error", tc.raw)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to contain %q", err, tc.want)
			}
		})
	}
	if _, err := ParseSourceAuth(nil); !errors.Is(err, ErrSourceAuthMissing) {
		t.Errorf("nil auth: err = %v, want ErrSourceAuthMissing", err)
	}
}

func TestValidateSourceAuthNamesTheMissingBlock(t *testing.T) {
	cfg := &RouteConfig{
		Sources: map[string]SourceSpec{"in": {Type: "http"}},
		Routes:  map[string]RouteSpec{"r": {From: "in"}},
	}
	err := ValidateSourceAuth(cfg)
	if err == nil {
		t.Fatal("an http source with no auth block was accepted")
	}
	if !strings.Contains(err.Error(), `source "in" is type http and has no auth block`) {
		t.Errorf("error does not name the source and the missing block: %v", err)
	}
}

func TestValidateSourceAuthRefusesRoutesWithoutSources(t *testing.T) {
	cfg := &RouteConfig{
		Sources: map[string]SourceSpec{},
		Routes:  map[string]RouteSpec{"r": {}},
	}
	err := ValidateSourceAuth(cfg)
	if err == nil || !strings.Contains(err.Error(), "no sources: block") {
		t.Fatalf("routes with no sources: block: err = %v, want a refusal naming the sources: block", err)
	}
}

func TestValidateSourceAuthIgnoresConfigsWithoutRoutes(t *testing.T) {
	cfg := &RouteConfig{Sources: map[string]SourceSpec{"in": {Type: "http"}}}
	if err := ValidateSourceAuth(cfg); err != nil {
		t.Errorf("a config with no routes starts no source, but got %v", err)
	}
}

// The refusal reaches the file loader, so dimd validate and dimd start both fail at load.
func TestLoadRouteConfigRefusesHTTPSourceWithoutAuth(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "route.yaml")
	yaml := `version: 1
sources:
  orders:
    type: http
routes:
  r:
    from: orders
    auth: none
    error_path:
      target: error
    steps:
      - filter:
          expr: "true"
sinks:
  output:
    type: file
    path: ./out.jsonl
  error:
    type: file
    path: ./err.jsonl
`
	if err := os.WriteFile(path, []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := LoadRouteConfig(path)
	if err == nil {
		t.Fatal("LoadRouteConfig accepted an http source with no auth block")
	}
	if !strings.Contains(err.Error(), `source "orders" is type http and has no auth block`) {
		t.Errorf("error does not name the missing block: %v", err)
	}
}
