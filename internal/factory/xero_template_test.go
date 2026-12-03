package factory

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	restsrc "github.com/naren-chakraview/dim/internal/adapters/rest"
	"github.com/naren-chakraview/dim/internal/config"
	"gopkg.in/yaml.v3"
)

// TestXeroTemplateSourcesBuildAndValidate loads each Xero template's source exactly as a route
// would, builds the REST config through the factory, and checks it validates. A template that
// only looks right on paper is refused here.
func TestXeroTemplateSourcesBuildAndValidate(t *testing.T) {
	for _, name := range []string{"invoice", "payment", "customer"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "templates", "xero", name+".template.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			var doc struct {
				Source map[string]interface{} `yaml:"source"`
			}
			if err := yaml.Unmarshal(data, &doc); err != nil {
				t.Fatal(err)
			}
			extra := map[string]interface{}{}
			for k, v := range doc.Source {
				if k != "type" && k != "url" && k != "auth" {
					extra[k] = v
				}
			}
			spec := config.SourceSpec{
				Type:  "rest",
				URL:   doc.Source["url"].(string),
				Auth:  map[string]interface{}{"bearer": "x"},
				Extra: extra,
			}
			identity := func(_, v string) (string, error) { return v, nil }
			cfg, _, err := parseRESTSourceOptions("xero-"+name, spec, identity)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if err := restsrc.ValidateConfig(&cfg); err != nil {
				t.Fatalf("validate: %v", err)
			}
			if cfg.ModifiedHeader != "If-Modified-Since" || cfg.ModifiedParam != "" {
				t.Errorf("modified-since transport: header=%q param=%q", cfg.ModifiedHeader, cfg.ModifiedParam)
			}
			if cfg.ModifiedFormat != "ms_date" || cfg.Pagination.Mode != "page" {
				t.Errorf("format=%q pagination=%q", cfg.ModifiedFormat, cfg.Pagination.Mode)
			}
			if cfg.ModifiedOverlap != time.Minute {
				t.Errorf("overlap = %v, want 1m", cfg.ModifiedOverlap)
			}
		})
	}
}
