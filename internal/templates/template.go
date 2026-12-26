// Package templates checks vendor templates (templates/<vendor>/<resource>.template.yaml), and its tests
// run every shipped template against its golden files.
package templates

import (
	"errors"
	"fmt"
	"strings"

	"github.com/naren-chakraview/dim/internal/steps"
	"github.com/naren-chakraview/dim/schemas"
	"gopkg.in/yaml.v3"
)

// Template is the shape of templates/<vendor>/<resource>.template.yaml.
type Template struct {
	Template  int                    `yaml:"template"`
	Vendor    string                 `yaml:"vendor"`
	Resource  string                 `yaml:"resource"`
	Canonical string                 `yaml:"canonical"`
	Source    map[string]interface{} `yaml:"source"`
	Auth      map[string]interface{} `yaml:"auth"`
	Mapping   string                 `yaml:"mapping"`
}

// IsTemplate reports whether a YAML file is a vendor template rather than a route: only a template has
// a top-level "template" key.
func IsTemplate(data []byte) bool {
	var doc map[string]interface{}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return false
	}
	_, ok := doc["template"]
	return ok
}

// Check parses a template and confirms that its canonical schema exists, its mapping compiles, and it
// names its credential by secret reference. It does not check that the mapping's output satisfies the
// schema: that needs a record, and is what the golden tests do.
func Check(data []byte) (*Template, error) {
	var tpl Template
	if err := yaml.Unmarshal(data, &tpl); err != nil {
		return nil, fmt.Errorf("template: %w", err)
	}
	if tpl.Template != 1 {
		return nil, fmt.Errorf("template: format version %d is not supported, want 1", tpl.Template)
	}
	if _, ok := schemas.CanonicalSchema(tpl.Canonical); !ok {
		return nil, fmt.Errorf("template: canonical %q is not a canonical schema", tpl.Canonical)
	}
	if err := validateAuth(tpl.Auth); err != nil {
		return nil, fmt.Errorf("template: %w", err)
	}
	if _, err := steps.NewTranslateStep(tpl.Mapping); err != nil {
		return nil, fmt.Errorf("template: mapping: %w", err)
	}
	return &tpl, nil
}

// validateAuth enforces the M7.4 auth rule: a template names a secret reference, never a
// literal credential. OAuth vendors use the token broker (M7.3); API keys use a bearer
// secret from the existing providers.
func validateAuth(auth map[string]interface{}) error {
	bearer, hasBearer := auth["bearer"].(string)
	broker, hasBroker := auth["broker"].(map[string]interface{})
	switch {
	case hasBearer == hasBroker:
		return errors.New("auth must set exactly one of bearer or broker")
	case hasBearer:
		if !strings.HasPrefix(bearer, "${SECRET:") {
			return errors.New("auth.bearer must be a ${SECRET:...} reference")
		}
	default:
		conn, _ := broker["connection"].(string)
		cred, _ := broker["credential"].(string)
		if conn == "" {
			return errors.New("auth.broker.connection is required")
		}
		if !strings.HasPrefix(cred, "${SECRET:") {
			return errors.New("auth.broker.credential must be a ${SECRET:...} reference")
		}
	}
	return nil
}
