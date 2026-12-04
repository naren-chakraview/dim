package registry

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/schemas"
)

const dsnEnv = "DIM_TEST_DATABASE_URL"

const manifest = `{"name":"reg-total","version":"1.0.0","description":"Sum invoice totals",` +
	`"input":"invoice.v1","output":"invoice.v1","side_effects":"pure","risk_class":"low","scope":"shared",` +
	`"origin":{"kind":"author"}}`

// open connects to the test database, migrates it, and removes this package's rows afterwards.
func open(t *testing.T) (*pgstore.Store, *sql.DB) {
	t.Helper()
	dsn := os.Getenv(dsnEnv)
	if dsn == "" {
		t.Skipf("%s not set: live registry tests skipped", dsnEnv)
	}
	st, err := pgstore.Open(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Exec(`DELETE FROM function_pins WHERE name LIKE 'reg-%'`)
		db.Exec(`DELETE FROM function_usage WHERE name LIKE 'reg-%'`)
		db.Exec(`DELETE FROM function_versions WHERE name LIKE 'reg-%'`)
		db.Exec(`DELETE FROM functions WHERE name LIKE 'reg-%'`)
		db.Exec(`DELETE FROM function_modules WHERE hash NOT IN (SELECT module_hash FROM function_versions)`)
		db.Close()
	})
	return st, db
}

func signedBundle(t *testing.T, priv ed25519.PrivateKey, manifestRaw, module string) []byte {
	t.Helper()
	b, err := functions.Sign(priv, []byte(manifestRaw), []byte(module), schemas.CanonicalIDs())
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(b)
	return raw
}

func trustFor(t *testing.T, priv ed25519.PrivateKey) *functions.Trust {
	t.Helper()
	pub := priv.Public().(ed25519.PublicKey)
	tr, err := functions.ParseTrust("ed25519:" + base64.StdEncoding.EncodeToString(pub))
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

// The acceptance check: an unsigned or tampered shared module is refused at storage time, and
// nothing is stored. A signed module from a trusted key is stored and can be found.
func TestInstallRefusesUnsignedAndTamperedModules(t *testing.T) {
	st, db := open(t)
	ctx := context.Background()
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	trust := trustFor(t, priv)

	// Tampered: sign, then change the module bytes.
	raw := signedBundle(t, priv, manifest, "original-module")
	var b functions.Bundle
	json.Unmarshal(raw, &b)
	b.Module = base64.StdEncoding.EncodeToString([]byte("tampered-module"))
	tampered, _ := json.Marshal(b)
	if _, err := Install(ctx, st, tampered, trust); !errors.Is(err, functions.ErrBadSignature) {
		t.Fatalf("tampered module: err = %v, want ErrBadSignature", err)
	}

	// Unsigned: empty signature.
	b.Module = base64.StdEncoding.EncodeToString([]byte("original-module"))
	b.Signature = ""
	unsigned, _ := json.Marshal(b)
	if _, err := Install(ctx, st, unsigned, trust); !errors.Is(err, functions.ErrBadSignature) {
		t.Fatalf("unsigned module: err = %v, want ErrBadSignature", err)
	}

	var n int
	db.QueryRow(`SELECT count(*) FROM function_versions WHERE name = 'reg-total'`).Scan(&n)
	if n != 0 {
		t.Fatalf("refused bundles left %d version rows", n)
	}

	good := signedBundle(t, priv, manifest, "original-module")
	a, err := Install(ctx, st, good, trust)
	if err != nil {
		t.Fatalf("signed module: %v", err)
	}
	found, err := st.SearchFunctions(ctx, pgstore.SearchFilter{Input: "invoice.v1", Text: "reg-total"})
	if err != nil || len(found) != 1 || found[0].ModuleHash != a.ModuleHash {
		t.Fatalf("search after install = %+v, %v", found, err)
	}
}

// A bundle signed by a key outside the trust list is refused and stores nothing.
func TestInstallRefusesAnUntrustedSigner(t *testing.T) {
	st, _ := open(t)
	_, signer, _ := ed25519.GenerateKey(rand.Reader)
	_, other, _ := ed25519.GenerateKey(rand.Reader)
	raw := signedBundle(t, signer, manifest, "m")
	if _, err := Install(context.Background(), st, raw, trustFor(t, other)); !errors.Is(err, functions.ErrUntrustedSigner) {
		t.Fatalf("err = %v, want ErrUntrustedSigner", err)
	}
}
