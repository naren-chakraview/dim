package daemon

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/config"
	"github.com/naren-chakraview/dim/internal/factory"
	"github.com/naren-chakraview/dim/internal/lineage"
	"github.com/naren-chakraview/dim/internal/secrets"
)

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

// Each misconfiguration is refused at startup, and the refusal names the setting that is missing.
func TestLineageSettingsRefuseMisconfigurationNamingTheSetting(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"export without lineage", map[string]string{PurgeLogBucketEnv: "b", PurgeLogSecretEnv: "s", PurgeLogDomainEnv: "d"}, LineagePathEnv},
		{"lineage without key secret", map[string]string{LineagePathEnv: "/x.db", LineageDomainEnv: "d"}, LineageKeySecretEnv},
		{"lineage without domain", map[string]string{LineagePathEnv: "/x.db", LineageKeySecretEnv: "k"}, LineageDomainEnv},
		{"export without credentials secret", map[string]string{LineagePathEnv: "/x.db", LineageKeySecretEnv: "k", LineageDomainEnv: "d", PurgeLogBucketEnv: "b"}, PurgeLogSecretEnv},
		{"zero retention", map[string]string{LineagePathEnv: "/x.db", LineageKeySecretEnv: "k", LineageDomainEnv: "d", LineageRetentionEnv: "0"}, LineageRetentionEnv},
		{"non-numeric purge retention", map[string]string{LineagePathEnv: "/x.db", LineageKeySecretEnv: "k", LineageDomainEnv: "d", PurgeLogRetentionEnv: "a year"}, PurgeLogRetentionEnv},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := lineageSettingsFromEnv(envOf(tc.env))
			if err == nil {
				t.Fatal("misconfiguration accepted")
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %q does not name %s", err, tc.want)
			}
		})
	}
}

// With nothing set, lineage and the export are off, and the defaults are the decided ones.
func TestLineageOffByDefaultWithDecidedDefaults(t *testing.T) {
	s, err := lineageSettingsFromEnv(envOf(map[string]string{}))
	if err != nil {
		t.Fatal(err)
	}
	if s.path != "" || s.purgeBucket != "" {
		t.Errorf("lineage or export on with no settings: %+v", s)
	}
	full, err := lineageSettingsFromEnv(envOf(map[string]string{LineagePathEnv: "/x.db", LineageKeySecretEnv: "k", LineageDomainEnv: "d"}))
	if err != nil {
		t.Fatal(err)
	}
	if full.retentionDays != 30 || full.purgeRetentionDays != 365 || full.purgeRegion != "us-east-1" || full.purgePrefix != "purge-log/" {
		t.Errorf("defaults = %+v", full)
	}
}

// The runtime's writer keeps the keyed hash of the subject, never the subject, and no body.
func TestLineageWriterStoresTheKeyedHashNotTheSubject(t *testing.T) {
	mem := secrets.NewInMemoryStore()
	if err := mem.Register(secrets.SecretEntry{Name: "lin-key", Value: "instance-key-1", Domain: "acme"}); err != nil {
		t.Fatal(err)
	}
	settings := lineageSettings{path: filepath.Join(t.TempDir(), "lineage.db"), domain: "acme", keySecret: "lin-key", retentionDays: 30}
	rt, err := startLineage(context.Background(), settings, secrets.NewResolver(mem))
	if err != nil {
		t.Fatal(err)
	}
	defer rt.close()

	ctx := context.Background()
	ingested := time.Now().UTC()
	if err := rt.write(ctx, factory.LineageEvent{CorrelationID: "m-1", Route: "orders", RouteVersion: "v1", Subject: "alice@example.com", IngestedAt: ingested}); err != nil {
		t.Fatal(err)
	}

	byHash, err := rt.store.QueryBySubject(ctx, lineage.SubjectHash([]byte("instance-key-1"), "alice@example.com"))
	if err != nil {
		t.Fatal(err)
	}
	if len(byHash) != 1 {
		t.Fatalf("rows under the keyed hash = %d, want 1", len(byHash))
	}
	if byRaw, _ := rt.store.QueryBySubject(ctx, "alice@example.com"); len(byRaw) != 0 {
		t.Errorf("rows under the raw subject = %d, want 0", len(byRaw))
	}
	if b := byHash[0].MessageBody; b != "" {
		t.Errorf("metadata row holds a body: %q", b)
	}
}

// A missing or empty key secret stops startup: without the key, the subject hash cannot be made.
func TestMissingKeySecretStopsStartup(t *testing.T) {
	mem := secrets.NewInMemoryStore()
	settings := lineageSettings{path: filepath.Join(t.TempDir(), "l.db"), domain: "acme", keySecret: "absent", retentionDays: 30}
	if _, err := startLineage(context.Background(), settings, secrets.NewResolver(mem)); err == nil {
		t.Fatal("lineage started without its key")
	}
}

// A file may hold settings that this instance does not honour. The log says so, for each route.
func TestSettingsThatKeepNothingAreLogged(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	cfg := &config.RouteConfig{Routes: map[string]config.RouteSpec{
		"a": {Records: &config.RecordsSpec{RetentionDays: 1}}, "b": {RetentionPolicy: "pci"},
		"c": {RetentionPolicyExpr: `"pci"`}, "d": {SubjectIDExpr: "body.x"}, "plain": {},
	}}
	warnNotKept(cfg, true, true)
	if out.Len() != 0 {
		t.Errorf("logged with both stores on: %s", &out)
	}
	warnNotKept(cfg, false, false)
	for route, setting := range map[string]string{"a": DatabaseURLEnv, "b": LineagePathEnv, "c": LineagePathEnv, "d": LineagePathEnv} {
		if !regexp.MustCompile(`route "` + route + `" .*` + setting).Match(out.Bytes()) {
			t.Errorf("no warning for route %s that names %s: %s", route, setting, &out)
		}
	}
	if strings.Contains(out.String(), "plain") {
		t.Error("warned about a route with no such settings")
	}
}
