package daemon

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/naren-chakraview/dim/internal/factory"
	"github.com/naren-chakraview/dim/internal/lineage"
	"github.com/naren-chakraview/dim/internal/secrets"
)

// Live against LocalStack (deploy/docker-compose.e2e.yml), with DIM_LIVE_LOCALSTACK set to its endpoint.
// The daemon's lineage start-up resolves the subject key and the export credentials from Secrets Manager, and
// the export client targets the same endpoint. The subject hash must be the one the stored key gives.
func TestDaemonLineageStartsFromLocalStackSecrets(t *testing.T) {
	endpoint := os.Getenv("DIM_LIVE_LOCALSTACK")
	if endpoint == "" {
		t.Skip("set DIM_LIVE_LOCALSTACK=http://localhost:4566 to run against LocalStack")
	}
	ctx := context.Background()
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("DIM_SECRET_PROVIDER", "localstack")
	t.Setenv("DIM_SECRET_ENDPOINT", endpoint)

	suffix := fmt.Sprint(time.Now().UnixNano())
	domain := "lsdomain" + suffix
	bucket := "dim-daemon-export-" + suffix
	const subjectKey = "localstack-daemon-key"
	s3creds := `{"access_key_id":"test","secret_access_key":"test"}`

	cfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion("us-east-1"),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")))
	if err != nil {
		t.Fatal(err)
	}
	sm := secretsmanager.NewFromConfig(cfg, func(o *secretsmanager.Options) { o.BaseEndpoint = aws.String(endpoint) })
	putSecret := func(name, value string) {
		t.Helper()
		path := "dim/" + domain + "/" + name
		_, err := sm.CreateSecret(ctx, &secretsmanager.CreateSecretInput{Name: aws.String(path), SecretString: aws.String(value)})
		if err != nil {
			t.Fatalf("create secret %s: %v", path, err)
		}
	}
	putSecret("lineage-key", subjectKey)
	putSecret("purge-s3", s3creds)

	s3c, err := lineage.NewS3Client(ctx, "us-east-1", lineage.S3Credentials{AccessKeyID: "test", SecretAccessKey: "test"}, endpoint)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s3c.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(bucket)}); err != nil {
		t.Fatalf("create bucket: %v", err)
	}

	env := map[string]string{
		LineagePathEnv:       filepath.Join(t.TempDir(), "lineage.db"),
		LineageDomainEnv:     domain,
		LineageKeySecretEnv:  "lineage-key",
		PurgeLogBucketEnv:    bucket,
		PurgeLogDomainEnv:    domain,
		PurgeLogSecretEnv:    "purge-s3",
		PurgeLogRegionEnv:    "us-east-1",
		PurgeLogEndpointEnv:  endpoint,
		LineageRetentionEnv:  "30",
		PurgeLogRetentionEnv: "365",
	}
	for k, v := range env {
		t.Setenv(k, v)
	}

	rt, err := startLineageFromEnv(ctx, func(ctx context.Context) (*secrets.Resolver, error) {
		return secrets.ResolverFromEnv(ctx)
	})
	if err != nil {
		t.Fatalf("lineage did not start from LocalStack: %v", err)
	}
	defer rt.close()
	if rt.reaper == nil {
		t.Fatal("purge-log export is not running")
	}

	// Write a row through the daemon's writer. Its subject must be the hash under the key from Secrets Manager.
	if err := rt.write(ctx, factory.LineageEvent{CorrelationID: "ls-1", Route: "orders", RetentionPolicy: "default",
		Subject: "alice", IngestedAt: time.Now().UTC()}); err != nil {
		t.Fatal(err)
	}
	rows, err := rt.store.QueryByRoute(ctx, "orders", time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows = %d, err = %v; want 1", len(rows), err)
	}
	if want := lineage.SubjectHash([]byte(subjectKey), "alice"); rows[0].SubjectID != want {
		t.Errorf("subject stored as %q, want the hash under the Secrets Manager key", rows[0].SubjectID)
	}
}
