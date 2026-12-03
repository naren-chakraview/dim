package factory

import (
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/config"
)

// Sink options live under the spec's extra keys, which the schema does not check, so
// validation must catch a bad HTTP sink option here, at load, not when the daemon starts.
func TestValidateSinkTypesRejectsBadHTTPSinkOptions(t *testing.T) {
	base := func(extra map[string]interface{}) *config.RouteConfig {
		return &config.RouteConfig{Sinks: map[string]config.SinkSpec{
			"output": {Type: "http", URL: "https://example.invalid/hook", Extra: extra},
		}}
	}
	cases := map[string]struct {
		extra map[string]interface{}
		want  string
	}{
		"GET method":        {map[string]interface{}{"method": "GET"}, "not POST, PUT or PATCH"},
		"zero attempts":     {map[string]interface{}{"max_attempts": 0}, "at least 1"},
		"non-string header": {map[string]interface{}{"headers": map[string]interface{}{"X-N": 5}}, "must be a string"},
		"bad auth shape":    {map[string]interface{}{"auth": "token"}, "auth must be an object"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := ValidateSinkTypes(base(tc.extra))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want it to contain %q", err, tc.want)
			}
		})
	}
	valid := base(map[string]interface{}{
		"method": "PUT", "max_attempts": 3,
		"headers": map[string]interface{}{"X-Tenant": "acme"},
		"auth":    map[string]interface{}{"bearer": "${SECRET:tok}"},
	})
	if err := ValidateSinkTypes(valid); err != nil {
		t.Errorf("a valid HTTP sink was rejected: %v", err)
	}
}
