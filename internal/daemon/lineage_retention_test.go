package daemon

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/factory"
	"github.com/naren-chakraview/dim/internal/lineage"
)

func TestRetentionPoliciesFromEnv(t *testing.T) {
	ok, err := parseRetentionPolicies(" pci=365 , short-term=7 ")
	if err != nil {
		t.Fatalf("valid policies refused: %v", err)
	}
	if ok["pci"] != 365 || ok["short-term"] != 7 || len(ok) != 2 {
		t.Errorf("parsed %v", ok)
	}
	if empty, err := parseRetentionPolicies(""); err != nil || len(empty) != 0 {
		t.Errorf("empty setting = %v, %v; want none", empty, err)
	}

	bad := map[string]string{
		"no equals":        "pci",
		"bad name":         "PCI=365",
		"default is taken": "default=10",
		"zero days":        "pci=0",
		"not a number":     "pci=forever",
		"named twice":      "pci=365,pci=90",
	}
	for why, raw := range bad {
		if _, err := parseRetentionPolicies(raw); err == nil {
			t.Errorf("%s: %q was accepted", why, raw)
		}
	}
}

// A route's policy name gives its window. A name that is not configured, or no name, keeps the default window.
func TestRetentionTableResolvesNames(t *testing.T) {
	tab := newRetentionTable(30, map[string]int{"pci": 365})
	cases := []struct {
		name       string
		wantPolicy string
		wantWindow time.Duration
	}{
		{"pci", "pci", 365 * 24 * time.Hour},
		{"", "default", 30 * 24 * time.Hour},
		{"default", "default", 30 * 24 * time.Hour},
		{"pci-typo", "default", 30 * 24 * time.Hour},
	}
	for _, c := range cases {
		policy, window := tab.resolve(c.name)
		if policy != c.wantPolicy || window != c.wantWindow {
			t.Errorf("resolve(%q) = %q, %v; want %q, %v", c.name, policy, window, c.wantPolicy, c.wantWindow)
		}
	}
}

// Each stored row expires by its own policy, and its subject is stored as the keyed hash.
func TestLineageRowsExpireByTheirPolicy(t *testing.T) {
	store, err := lineage.NewStore(filepath.Join(t.TempDir(), "lineage.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	key := []byte("instance-key")
	write := newLineageWriter(store, key, newRetentionTable(30, map[string]int{"pci": 365}))

	ingested := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	ctx := context.Background()
	for _, ev := range []factory.LineageEvent{
		{CorrelationID: "card", Route: "orders", RetentionPolicy: "pci", Subject: "alice", IngestedAt: ingested},
		{CorrelationID: "plain", Route: "orders", RetentionPolicy: "", Subject: "alice", IngestedAt: ingested},
	} {
		if err := write(ctx, ev); err != nil {
			t.Fatal(err)
		}
	}

	rows, err := store.QueryByRoute(ctx, "orders", ingested.Add(-time.Hour), ingested.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]struct {
		policy string
		window time.Duration
	}{
		"card":  {"pci", 365 * 24 * time.Hour},
		"plain": {"default", 30 * 24 * time.Hour},
	}
	if len(rows) != len(want) {
		t.Fatalf("rows = %d, want %d", len(rows), len(want))
	}
	for _, r := range rows {
		w, ok := want[r.ID]
		if !ok {
			t.Fatalf("unexpected row %q", r.ID)
		}
		if r.RetentionPolicy != w.policy {
			t.Errorf("%s: policy = %q, want %q", r.ID, r.RetentionPolicy, w.policy)
		}
		if got := r.ExpiresAt.Sub(ingested); got < w.window-time.Second || got > w.window+time.Second {
			t.Errorf("%s: expires after %v, want %v", r.ID, got, w.window)
		}
		if r.SubjectID != lineage.SubjectHash(key, "alice") {
			t.Errorf("%s: subject stored as %q, want the keyed hash", r.ID, r.SubjectID)
		}
	}
}
