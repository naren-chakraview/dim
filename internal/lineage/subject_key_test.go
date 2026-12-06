package lineage

import (
	"strings"
	"testing"

	"github.com/naren-chakraview/dim/internal/secrets"
)

// The key is read through the secret resolver, scoped to the domain it is named in.
func TestLoadSubjectKeyReadsTheNamedSecret(t *testing.T) {
	store := secrets.NewInMemoryStore()
	store.Register(secrets.SecretEntry{Name: "lineage-key", Value: "k-123", Domain: "payments"})
	r := secrets.NewResolver(store)

	key, err := LoadSubjectKey(r, "payments", "lineage-key")
	if err != nil {
		t.Fatalf("LoadSubjectKey: %v", err)
	}
	if string(key) != "k-123" {
		t.Errorf("key = %q, want the secret's value", key)
	}
}

// Missing settings, a missing secret and an empty secret are all refused, so no hash is ever made without a key.
func TestLoadSubjectKeyRefusesMissingOrEmptyKeys(t *testing.T) {
	store := secrets.NewInMemoryStore()
	store.Register(secrets.SecretEntry{Name: "blank", Value: "", Domain: "payments"})
	r := secrets.NewResolver(store)

	cases := []struct {
		name, domain, secret, wantErr string
	}{
		{"no name", "payments", "", "named secret"},
		{"no domain", "", "lineage-key", "named secret"},
		{"secret not registered", "payments", "absent", ""},
		{"empty secret", "payments", "blank", "is empty"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			key, err := LoadSubjectKey(r, c.domain, c.secret)
			if err == nil {
				t.Fatalf("got key %q, want an error", key)
			}
			if c.wantErr != "" && !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("error = %v, want it to mention %q", err, c.wantErr)
			}
			if key != nil {
				t.Errorf("returned a key on error: %q", key)
			}
		})
	}
}
