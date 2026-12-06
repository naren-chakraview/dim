package lineage

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// The uploader sends the batch as a PUT to the bucket and key, signed with the given credentials.
func TestS3UploaderPutsTheBatch(t *testing.T) {
	var mu sync.Mutex
	var gotMethod, gotPath, gotAuth string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		gotMethod, gotPath, gotAuth, gotBody = r.Method, r.URL.Path, r.Header.Get("Authorization"), b
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	creds := S3Credentials{AccessKeyID: "AKIDTEST", SecretAccessKey: "secret-test"}
	client, err := NewS3Client(context.Background(), "us-east-1", creds, srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	up := NewS3Uploader(client, "audit")
	if err := up.Put(context.Background(), "purge/2026/12/05/batch.jsonl", []byte("{\"id\":1}\n")); err != nil {
		t.Fatalf("Put: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if gotMethod != http.MethodPut || gotPath != "/audit/purge/2026/12/05/batch.jsonl" {
		t.Errorf("request = %s %s, want PUT /audit/purge/2026/12/05/batch.jsonl", gotMethod, gotPath)
	}
	if string(gotBody) != "{\"id\":1}\n" {
		t.Errorf("body = %q", gotBody)
	}
	if !strings.Contains(gotAuth, "AKIDTEST") {
		t.Errorf("Authorization = %q, want it signed with the access key", gotAuth)
	}
}

func TestParseS3CredentialsRequiresBothFields(t *testing.T) {
	if _, err := ParseS3Credentials(`{"access_key_id":"a","secret_access_key":"s"}`); err != nil {
		t.Fatalf("valid credentials refused: %v", err)
	}
	for _, bad := range []string{`{"access_key_id":"a"}`, `{}`, `not json`} {
		if _, err := ParseS3Credentials(bad); err == nil {
			t.Errorf("ParseS3Credentials(%s) accepted", bad)
		}
	}
}
