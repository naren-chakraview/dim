package stub

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/naren-chakraview/dim/internal/broker"
)

// The stub must answer the real client's contract: a token for a known connection, a typed
// reauth for a lapsed one, and a refusal for a wrong instance credential.
func TestStubAnswersTheClientContract(t *testing.T) {
	srv := httptest.NewServer(Handler(Config{
		InstanceCredential: "cred-ok",
		Connections:        []string{"xero", "stripe"},
		Reauth:             []string{"stripe"},
	}))
	defer srv.Close()

	ok, err := broker.NewClient(broker.Options{BaseURL: srv.URL, Credential: func(context.Context) (string, error) { return "cred-ok", nil }, Now: time.Now})
	if err != nil {
		t.Fatal(err)
	}
	tok, err := ok.Token(context.Background(), "xero", false)
	if err != nil || tok == "" {
		t.Fatalf("token for xero: %q, %v", tok, err)
	}

	if _, err := ok.Token(context.Background(), "stripe", false); !errors.Is(err, broker.ErrReauthRequired) {
		t.Errorf("stripe err = %v, want ErrReauthRequired", err)
	}

	bad, _ := broker.NewClient(broker.Options{BaseURL: srv.URL, Credential: func(context.Context) (string, error) { return "wrong", nil }, Now: time.Now})
	if _, err := bad.Token(context.Background(), "xero", false); err == nil || errors.Is(err, broker.ErrTransient) {
		t.Errorf("wrong credential err = %v, want a permanent refusal", err)
	}
}
