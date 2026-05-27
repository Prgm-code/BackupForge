package runner

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	JobID              string
	ProjectName        string
	DeploymentName     string
	ServerURL          string
	RunnerToken        string
	ConvexURL          string
	ConvexAdminKey     string
	IncludeFileStorage bool
	S3Endpoint         string
	S3Region           string
	S3Bucket           string
	S3Prefix           string
	S3AccessKey        string
	S3SecretKey        string
	S3ForcePathStyle   bool
	WorkDir            string
	Cleanup            bool
	JobTimeout         time.Duration
}

func LoadConfig() Config {
	return Config{
		JobID:              os.Getenv("JOB_ID"),
		ProjectName:        os.Getenv("PROJECT_NAME"),
		DeploymentName:     os.Getenv("DEPLOYMENT_NAME"),
		ServerURL:          os.Getenv("SERVER_URL"),
		RunnerToken:        os.Getenv("RUNNER_TOKEN"),
		ConvexURL:          os.Getenv("CONVEX_SELF_HOSTED_URL"),
		ConvexAdminKey:     os.Getenv("CONVEX_SELF_HOSTED_ADMIN_KEY"),
		IncludeFileStorage: boolEnv("INCLUDE_FILE_STORAGE", false),
		S3Endpoint:         os.Getenv("S3_ENDPOINT"),
		S3Region:           getenv("S3_REGION", "us-east-1"),
		S3Bucket:           os.Getenv("S3_BUCKET"),
		S3Prefix:           os.Getenv("S3_PREFIX"),
		S3AccessKey:        os.Getenv("S3_ACCESS_KEY_ID"),
		S3SecretKey:        os.Getenv("S3_SECRET_ACCESS_KEY"),
		S3ForcePathStyle:   boolEnv("S3_FORCE_PATH_STYLE", true),
		WorkDir:            getenv("RUNNER_WORKDIR", "/work"),
		Cleanup:            boolEnv("RUNNER_CLEANUP", true),
		JobTimeout:         secondsEnv("BACKUP_JOB_TIMEOUT_SECONDS", 0),
	}
}

func getenv(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

func boolEnv(k string, fallback bool) bool {
	v := os.Getenv(k)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func secondsEnv(k string, fallback int) time.Duration {
	v := os.Getenv(k)
	if v == "" {
		return time.Duration(fallback) * time.Second
	}
	seconds, err := strconv.Atoi(v)
	if err != nil || seconds <= 0 {
		return time.Duration(fallback) * time.Second
	}
	return time.Duration(seconds) * time.Second
}
