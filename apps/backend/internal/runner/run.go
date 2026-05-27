package runner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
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

	if err := prepareConvexWorkspace(cfg.WorkDir); err != nil {
		reportLog(client, cfg, logPath, "error", "could not prepare Convex workspace: "+err.Error())
		_ = client.Fail(err.Error())
		return err
	}
	reportProgress(client, cfg, logPath, "preparing", "runner workspace prepared")
	reportProgress(client, cfg, logPath, "exporting", "running convex export")
	convexOutput, err := runConvex(ctx, cfg, outDir, logPath)
	if strings.TrimSpace(convexOutput) != "" {
		client.Log("debug", "convex export output:\n"+tailForCallback(convexOutput))
	}
	if err != nil {
		message := "convex export failed: " + err.Error()
		if output := tailForCallback(convexOutput); output != "" {
			message += "\n\nLast output:\n" + output
		}
		reportLog(client, cfg, logPath, "error", message)
		_ = client.Fail(message)
		return err
	}
	reportLog(client, cfg, logPath, "info", "convex export completed")

	backupPath, backupName, err := exportedBackupArtifact(outDir)
	if err != nil {
		reportLog(client, cfg, logPath, "error", err.Error())
		_ = client.Fail(err.Error())
		return err
	}
	backupSHA, backupSize, err := fileMeta(backupPath)
	if err != nil {
		reportLog(client, cfg, logPath, "error", "could not read backup zip metadata: "+err.Error())
		_ = client.Fail(err.Error())
		return err
	}

	manifestPath := filepath.Join(artDir, "manifest.json")
	manifest := backupManifest(cfg, backupName, backupSHA, backupSize, time.Now().UTC())
	mf, _ := os.Create(manifestPath)
	_ = json.NewEncoder(mf).Encode(manifest)
	_ = mf.Close()
	manifestSHA, manifestSize, err := fileMeta(manifestPath)
	if err != nil {
		reportLog(client, cfg, logPath, "error", "could not read manifest metadata: "+err.Error())
		_ = client.Fail(err.Error())
		return err
	}

	reportProgress(client, cfg, logPath, "uploading", "uploading artifacts")
	logSHA, logSize, _ := fileMeta(logPath)
	artifacts, err := uploadAll(ctx, cfg, []localArtifact{
		{Type: "backup_zip", Path: backupPath, Name: backupName, ContentType: "application/zip", SHA: backupSHA, Size: backupSize},
		{Type: "manifest_json", Path: manifestPath, Name: "manifest.json", ContentType: "application/json", SHA: manifestSHA, Size: manifestSize},
		{Type: "logs_txt", Path: logPath, Name: "logs.txt", ContentType: "text/plain", SHA: logSHA, Size: logSize},
	})
	if err != nil {
		reportLog(client, cfg, logPath, "error", "could not upload artifacts: "+err.Error())
		_ = client.Fail(err.Error())
		return err
	}
	reportProgress(client, cfg, logPath, "verifying", "artifacts uploaded")
	if cfg.Cleanup {
		_ = os.RemoveAll(outDir)
		_ = os.RemoveAll(tmpDir)
	}
	reportLog(client, cfg, logPath, "info", "runner finished successfully")
	return client.Complete(artifacts)
}

func prepareConvexWorkspace(workDir string) error {
	packagePath := filepath.Join(workDir, "package.json")
	if _, err := os.Stat(packagePath); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	packageJSON := map[string]any{
		"private": true,
		"dependencies": map[string]string{
			"convex": "*",
		},
	}
	payload, err := json.MarshalIndent(packageJSON, "", "  ")
	if err != nil {
		return err
	}
	payload = append(payload, '\n')
	return os.WriteFile(packagePath, payload, 0o644)
}

func runConvex(ctx context.Context, cfg Config, backupPath, logPath string) (string, error) {
	args := []string{"export", "--path", backupPath}
	if cfg.IncludeFileStorage {
		args = append(args, "--include-file-storage")
	}
	cmd := exec.CommandContext(ctx, "convex", args...)
	cmd.Env = append(os.Environ(), "CONVEX_SELF_HOSTED_URL="+cfg.ConvexURL, "CONVEX_SELF_HOSTED_ADMIN_KEY="+cfg.ConvexAdminKey)
	out, err := cmd.CombinedOutput()
	output := sanitize(string(out), cfg)
	if strings.TrimSpace(output) == "" {
		appendRunnerLog(logPath, "debug", "convex export produced no console output")
	} else {
		appendRunnerLog(logPath, "debug", "convex export output:\n"+output)
	}
	if err != nil {
		return output, err
	}
	return output, nil
}

func exportedBackupArtifact(outDir string) (string, string, error) {
	paths := []string{}
	err := filepath.WalkDir(outDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".zip") {
			return nil
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		return "", "", fmt.Errorf("could not inspect Convex export output: %w", err)
	}
	if len(paths) == 0 {
		return "", "", fmt.Errorf("convex export did not produce a zip artifact")
	}
	sort.Strings(paths)
	path := paths[len(paths)-1]
	return path, filepath.Base(path), nil
}

func backupManifest(cfg Config, backupName, backupSHA string, backupSize int64, createdAt time.Time) map[string]any {
	return map[string]any{
		"job_id":            cfg.JobID,
		"project_name":      cfg.ProjectName,
		"deployment_name":   cfg.DeploymentName,
		"created_at":        createdAt,
		"backup_filename":   backupName,
		"backup_sha256":     backupSHA,
		"backup_size_bytes": backupSize,
	}
}

func reportProgress(client CallbackClient, cfg Config, logPath, status, message string) {
	appendRunnerLog(logPath, "info", sanitize(message, cfg))
	client.Progress(status, message)
}

func reportLog(client CallbackClient, cfg Config, logPath, level, message string) {
	message = sanitize(message, cfg)
	appendRunnerLog(logPath, level, message)
	client.Log(level, tailForCallback(message))
}

func appendRunnerLog(logPath, level, message string) {
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	line := fmt.Sprintf("%s [%s] %s\n", time.Now().UTC().Format(time.RFC3339), level, strings.TrimRight(message, "\n"))
	_, _ = f.WriteString(line)
}

func tailForCallback(message string) string {
	message = strings.TrimSpace(message)
	const maxRunes = 4000
	runes := []rune(message)
	if len(runes) <= maxRunes {
		return message
	}
	return "... " + string(runes[len(runes)-maxRunes:])
}

func fileMeta(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	size, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), size, nil
}

type localArtifact struct {
	Type, Path, Name, ContentType, SHA string
	Size                               int64
}

func uploadAll(ctx context.Context, cfg Config, locals []localArtifact) ([]Artifact, error) {
	endpoint := strings.TrimPrefix(strings.TrimPrefix(cfg.S3Endpoint, "http://"), "https://")
	mc, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""), Secure: strings.HasPrefix(cfg.S3Endpoint, "https://"), Region: cfg.S3Region})
	if err != nil {
		return nil, err
	}
	arts := []Artifact{}
	for _, local := range locals {
		f, err := os.Open(local.Path)
		if err != nil {
			return nil, err
		}
		key := strings.Trim(cfg.S3Prefix, "/") + "/" + local.Name
		_, err = mc.PutObject(ctx, cfg.S3Bucket, key, f, local.Size, minio.PutObjectOptions{ContentType: local.ContentType})
		_ = f.Close()
		if err != nil {
			return nil, err
		}
		arts = append(arts, Artifact{ArtifactType: local.Type, Provider: "s3", Endpoint: cfg.S3Endpoint, Bucket: cfg.S3Bucket, ObjectKey: key, SizeBytes: local.Size, SHA256: local.SHA, ContentType: local.ContentType})
	}
	return arts, nil
}
