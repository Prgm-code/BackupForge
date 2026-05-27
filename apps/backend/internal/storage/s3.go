package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
	"time"

	"backup-forge-orchestrator/internal/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Client struct {
	cfg       config.Config
	mc        *minio.Client
	presigner *minio.Client
}

func New(cfg config.Config) (*Client, error) {
	mc, err := newMinioClient(cfg.S3Endpoint, cfg)
	if err != nil {
		return nil, err
	}
	presignEndpoint := cfg.S3Endpoint
	if cfg.S3PublicEndpoint != "" {
		presignEndpoint = cfg.S3PublicEndpoint
	}
	presigner, err := newMinioClient(presignEndpoint, cfg)
	if err != nil {
		return nil, err
	}
	return &Client{cfg: cfg, mc: mc, presigner: presigner}, nil
}

func newMinioClient(rawEndpoint string, cfg config.Config) (*minio.Client, error) {
	endpoint := strings.TrimPrefix(strings.TrimPrefix(rawEndpoint, "http://"), "https://")
	secure := strings.HasPrefix(rawEndpoint, "https://")
	return minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3AccessKeyID, cfg.S3SecretAccessKey, ""),
		Secure: secure,
		Region: cfg.S3Region,
	})
}

func BuildPrefix(s3Prefix, projectID, deploymentID, jobID string, at time.Time) string {
	parts := []string{}
	if s3Prefix != "" {
		parts = append(parts, strings.Trim(s3Prefix, "/"))
	}
	parts = append(parts, "projects", projectID, "deployments", deploymentID, at.UTC().Format("2006"), at.UTC().Format("01"), at.UTC().Format("02"), jobID)
	return path.Join(parts...)
}

func ObjectKey(prefix, filename string) string {
	return path.Join(prefix, filename)
}

func (c *Client) Upload(ctx context.Context, key, contentType string, r io.Reader, size int64) error {
	_, err := c.mc.PutObject(ctx, c.cfg.S3Bucket, key, r, size, minio.PutObjectOptions{ContentType: contentType})
	return err
}

func (c *Client) PresignedGet(ctx context.Context, key string, ttl time.Duration) (string, time.Time, error) {
	exp := time.Now().UTC().Add(ttl)
	u, err := c.presigner.PresignedGetObject(ctx, c.cfg.S3Bucket, key, ttl, url.Values{})
	if err != nil {
		return "", time.Time{}, err
	}
	return u.String(), exp, nil
}

func ValidateArtifact(cfg config.Config, key, bucket, expectedPrefix string) error {
	if bucket != cfg.S3Bucket {
		return fmt.Errorf("artifact bucket mismatch")
	}
	if !strings.HasPrefix(key, strings.Trim(expectedPrefix, "/")+"/") {
		return fmt.Errorf("artifact key outside expected prefix")
	}
	return nil
}
