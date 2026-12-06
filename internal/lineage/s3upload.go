package lineage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Uploader writes one object. The purge-log reaper exports each batch through it.
type Uploader interface {
	Put(ctx context.Context, key string, body []byte) error
}

// S3Uploader writes objects to one S3 bucket.
type S3Uploader struct {
	client *s3.Client
	bucket string
}

// NewS3Uploader returns an uploader for bucket, using client.
func NewS3Uploader(client *s3.Client, bucket string) *S3Uploader {
	return &S3Uploader{client: client, bucket: bucket}
}

// Put writes body under key.
func (u *S3Uploader) Put(ctx context.Context, key string, body []byte) error {
	_, err := u.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(u.bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(body),
		ContentType: aws.String("application/x-ndjson"),
	})
	return err
}

// S3Credentials is the JSON value of the secret that holds the purge-log export's credentials (decision Q-S).
type S3Credentials struct {
	AccessKeyID     string `json:"access_key_id"`
	SecretAccessKey string `json:"secret_access_key"`
}

// ParseS3Credentials decodes a secret's value. Both fields are required.
func ParseS3Credentials(value string) (S3Credentials, error) {
	var c S3Credentials
	if err := json.Unmarshal([]byte(value), &c); err != nil {
		return c, fmt.Errorf("credentials must be a JSON object with access_key_id and secret_access_key: %w", err)
	}
	if c.AccessKeyID == "" || c.SecretAccessKey == "" {
		return c, fmt.Errorf("credentials need both access_key_id and secret_access_key")
	}
	return c, nil
}

// NewS3Client returns an S3 client that signs with creds. A non-empty endpoint replaces the AWS endpoint
// (for S3-compatible stores and tests); the default AWS credential chain is not used.
func NewS3Client(ctx context.Context, region string, creds S3Credentials, endpoint string) (*s3.Client, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(region),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(creds.AccessKeyID, creds.SecretAccessKey, "")),
	)
	if err != nil {
		return nil, fmt.Errorf("load AWS configuration: %w", err)
	}
	return s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		}
	}), nil
}
