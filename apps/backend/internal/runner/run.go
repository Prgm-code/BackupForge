package runner

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Artifact struct {
	ArtifactType string `json:"artifact_type"`
	Provider     string `json:"provider"`
	Endpoint     string `json:"endpoint"`
	Bucket       string `json:"bucket"`
	ObjectKey    string `json:"object_key"`
	SizeBytes    int64  `json:"size_bytes"`
	SHA256       string `json:"sha256"`
	ContentType  string `json:"content_type"`
}

func Run(ctx context.Context, cfg Config) error {
	client := NewCallbackClient(cfg)
	outDir := filepath.Join(cfg.WorkDir, "out")
	artDir := filepath.Join(cfg.WorkDir, "artifacts")
	tmpDir := filepath.Join(cfg.WorkDir, "tmp")
	logPath := filepath.Join(artDir, "logs.txt")
	_ = os.MkdirAll(outDir, 0o755)
	_ = os.MkdirAll(artDir, 0o755)
	_ = os.MkdirAll(tmpDir, 0o755)
	defer func() {
		if cfg.Cleanup {
			_ = os.RemoveAll(outDir)
			_ = os.RemoveAll(tmpDir)
		}
	}()

	client.Progress("preparing", "runner prepared")
	client.Progress("exporting", "running convex export")
	if err := runConvex(ctx, cfg, outDir, logPath); err != nil {
		_ = client.Fail(err.Error())
		return err
	}

	backupPath := filepath.Join(artDir, "backup.zip")
	if err := zipDir(outDir, backupPath); err != nil {
		_ = client.Fail(err.Error())
		return err
	}
	backupSHA, backupSize, err := fileMeta(backupPath)
	if err != nil { _ = client.Fail(err.Error()); return err }

	manifestPath := filepath.Join(artDir, "manifest.json")
	manifest := map[string]any{"job_id": cfg.JobID, "created_at": time.Now().UTC(), "backup_sha256": backupSHA, "backup_size_bytes": backupSize}
	mf, _ := os.Create(manifestPath)
	_ = json.NewEncoder(mf).Encode(manifest)
	_ = mf.Close()
	manifestSHA, manifestSize, err := fileMeta(manifestPath)
	if err != nil { _ = client.Fail(err.Error()); return err }
	logSHA, logSize, _ := fileMeta(logPath)

	client.Progress("uploading", "uploading artifacts")
	artifacts, err := uploadAll(ctx, cfg, []localArtifact{
		{Type: "backup_zip", Path: backupPath, Name: "backup.zip", ContentType: "application/zip", SHA: backupSHA, Size: backupSize},
		{Type: "manifest_json", Path: manifestPath, Name: "manifest.json", ContentType: "application/json", SHA: manifestSHA, Size: manifestSize},
		{Type: "logs_txt", Path: logPath, Name: "logs.txt", ContentType: "text/plain", SHA: logSHA, Size: logSize},
	})
	if err != nil { _ = client.Fail(err.Error()); return err }
	client.Progress("verifying", "artifacts uploaded")
	if cfg.Cleanup {
		_ = os.RemoveAll(outDir)
		_ = os.RemoveAll(tmpDir)
	}
	return client.Complete(artifacts)
}

func runConvex(ctx context.Context, cfg Config, outDir, logPath string) error {
	args := []string{"export", "--path", outDir}
	if cfg.IncludeFileStorage { args = append(args, "--include-file-storage") }
	cmd := exec.CommandContext(ctx, "convex", args...)
	cmd.Env = append(os.Environ(), "CONVEX_SELF_HOSTED_URL="+cfg.ConvexURL, "CONVEX_SELF_HOSTED_ADMIN_KEY="+cfg.ConvexAdminKey)
	out, err := cmd.CombinedOutput()
	_ = os.WriteFile(logPath, []byte(sanitize(string(out), cfg)), 0o644)
	if err != nil {
		return fmt.Errorf("convex export failed: %w", err)
	}
	return nil
}

func zipDir(src, dst string) error {
	out, err := os.Create(dst)
	if err != nil { return err }
	defer out.Close()
	zw := zip.NewWriter(out)
	defer zw.Close()
	return filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() { return err }
		rel, _ := filepath.Rel(src, p)
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil { return err }
		f, err := os.Open(p)
		if err != nil { return err }
		defer f.Close()
		_, err = io.Copy(w, f)
		return err
	})
}

func fileMeta(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil { return "", 0, err }
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil { return "", 0, err }
	return hex.EncodeToString(h.Sum(nil)), size, nil
}

type localArtifact struct{ Type, Path, Name, ContentType, SHA string; Size int64 }

func uploadAll(ctx context.Context, cfg Config, locals []localArtifact) ([]Artifact, error) {
	endpoint := strings.TrimPrefix(strings.TrimPrefix(cfg.S3Endpoint, "http://"), "https://")
	mc, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""), Secure: strings.HasPrefix(cfg.S3Endpoint, "https://"), Region: cfg.S3Region})
	if err != nil { return nil, err }
	arts := []Artifact{}
	for _, local := range locals {
		f, err := os.Open(local.Path)
		if err != nil { return nil, err }
		key := strings.Trim(cfg.S3Prefix, "/") + "/" + local.Name
		_, err = mc.PutObject(ctx, cfg.S3Bucket, key, f, local.Size, minio.PutObjectOptions{ContentType: local.ContentType})
		_ = f.Close()
		if err != nil { return nil, err }
		arts = append(arts, Artifact{ArtifactType: local.Type, Provider: "s3", Endpoint: cfg.S3Endpoint, Bucket: cfg.S3Bucket, ObjectKey: key, SizeBytes: local.Size, SHA256: local.SHA, ContentType: local.ContentType})
	}
	return arts, nil
}
