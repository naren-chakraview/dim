package factory

import (
	"path/filepath"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
)

// The shipped example routes are standalone route files. They must pass the same load-time check
// dimd runs, so a schema/builder mismatch in a shipped file fails here rather than at startup.
func TestShippedRouteFilesPassLoadValidation(t *testing.T) {
	files := []string{
		"domains/fraud/transaction-screening.yaml",
		"domains/inventory/stock-update.yaml",
		"domains/notifications/email-notification.yaml",
	}
	for _, f := range files {
		t.Run(f, func(t *testing.T) {
			cfg, err := config.LoadRouteConfig(filepath.Join("..", "..", f))
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if err := ValidateRouteConfig(cfg); err != nil {
				t.Fatalf("shared load check: %v", err)
			}
		})
	}
}
