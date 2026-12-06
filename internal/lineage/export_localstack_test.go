package lineage

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Live against LocalStack (deploy/docker-compose.e2e.yml). Runs only when DIM_LIVE_LOCALSTACK is set, to
// the endpoint, for example http://localhost:4566. The export writes real S3 objects; the body must hold the
// subject's hash and not the subject.
func TestPurgeExportToLocalStackHashesAndDoesNotRepeat(t *testing.T) {
	endpoint := os.Getenv("DIM_LIVE_LOCALSTACK")
	if endpoint == "" {
		t.Skip("set DIM_LIVE_LOCALSTACK=http://localhost:4566 to run against LocalStack")
	}
	ctx := context.Background()
	creds := S3Credentials{AccessKeyID: "test", SecretAccessKey: "test"} // LocalStack accepts any pair
	client, err := NewS3Client(ctx, "us-east-1", creds, endpoint)
	if err != nil {
		t.Fatal(err)
	}
	bucket := fmt.Sprintf("dim-purge-export-%d", time.Now().UnixNano())
	if _, err := client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(bucket)}); err != nil {
		t.Fatalf("create bucket: %v", err)
	}

	key := []byte("localstack-subject-key")
	hash := SubjectHash(key, "alice")
	s := openTestStore(t)
	if err := s.RecordPurgeEvent(ctx, "purge-1-"+hash, "manual_purge", hash, "gdpr", 2, time.Now().Add(3*24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	export := &S3ExportConfig{
		Bucket: bucket, PathPrefix: "purge/", BatchSize: 1, FlushIntervalS: 1,
		Uploader: NewS3Uploader(client, bucket),
	}
	run := func(d time.Duration) {
		rctx, cancel := context.WithCancel(ctx)
		r := NewPurgeLogReaper(s, 365*24*time.Hour, 7*24*time.Hour, 20*time.Millisecond, export)
		if err := r.Start(rctx); err != nil {
			cancel()
			t.Fatal(err)
		}
		time.Sleep(d)
		_ = r.Stop()
		cancel()
	}
	objects := func() []string {
		out, err := client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String(bucket), Prefix: aws.String("purge/")})
		if err != nil {
			t.Fatal(err)
		}
		var keys []string
		for _, o := range out.Contents {
			keys = append(keys, aws.ToString(o.Key))
		}
		return keys
	}

	run(3 * time.Second)
	keys := objects()
	if len(keys) != 1 {
		t.Fatalf("objects after the first run = %d, want 1: %v", len(keys), keys)
	}
	obj, err := client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(bucket), Key: aws.String(keys[0])})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(obj.Body)
	obj.Body.Close()
	if !strings.Contains(string(body), hash) {
		t.Errorf("exported object does not hold the subject hash: %s", body)
	}
	if strings.Contains(string(body), "alice") {
		t.Errorf("exported object holds the raw subject: %s", body)
	}

	// A restart on the same store must not export the event again.
	run(2 * time.Second)
	if n := len(objects()); n != 1 {
		t.Errorf("objects after a restart = %d, want still 1", n)
	}
}
