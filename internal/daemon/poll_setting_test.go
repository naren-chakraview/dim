package daemon

import (
	"strings"
	"testing"
	"time"
)

func TestRoutePollIntervalSetting(t *testing.T) {
	cases := []struct {
		value   string
		want    time.Duration
		wantErr bool
	}{
		{"", 2 * time.Second, false},
		{"0", 0, false},
		{"250ms", 250 * time.Millisecond, false},
		{"soon", 0, true},
		{"-1s", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			t.Setenv(RoutePollIntervalEnv, tc.value)
			got, err := routePollInterval()
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tc.wantErr)
			}
			if !tc.wantErr && got != tc.want {
				t.Fatalf("interval = %s, want %s", got, tc.want)
			}
		})
	}
}

// The poll reads the database. Without one, a poll setting is a configuration error, not a silent
// no-op.
func TestPollWithoutDatabaseIsRefused(t *testing.T) {
	t.Setenv(RoutePollIntervalEnv, "5s")
	err := Run(Options{})
	if err == nil || !strings.Contains(err.Error(), DatabaseURLEnv) {
		t.Fatalf("err = %v, want it to name %s", err, DatabaseURLEnv)
	}
}
