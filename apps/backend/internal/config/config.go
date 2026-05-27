package config

import (
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv                          string
	HTTPAddr                        string
	PublicBaseURL                   string
	AllowedOrigins                  map[string]struct{}
	JSONBodyLimitBytes              int64
	AuthIPRateLimitPerMinute        int
	AuthEmailRateLimitPerMinute     int
	SetupIPRateLimitPerMinute       int
	RunnerJobRateLimitPerMinute     int
	RateLimitProgressiveBaseSeconds int
	RateLimitProgressiveMaxSeconds  int

	DataDir      string
	DatabasePath string

	DockerHost             string
	RunnerImage            string
	BackupJobTimeout       time.Duration
	KeepFailedContainers   bool
	RunnerAllowHostGateway bool

	SchedulerEnabled                  bool
	SchedulerTick                     time.Duration
	MaxConcurrentBackups              int
	MaxConcurrentBackupsPerDeployment int

	S3Endpoint        string
	S3Region          string
	S3Bucket          string
	S3Prefix          string
	S3AccessKeyID     string
	S3SecretAccessKey string
	S3ForcePathStyle  bool
	S3PresignedURLTTL time.Duration

	ConvexAllowedHosts     map[string]struct{}
	AllowPrivateConvexURLs bool

	SessionCookieName string
	SessionSecret     string
	SessionTTL        time.Duration
	SessionIdleTTL    time.Duration
	TrustedProxyCIDRs []netip.Prefix

	SecretsEncryptionKey string
	JobLogSQLiteLimit    int
}

func Load() Config {
	appEnv := env("APP_ENV", "development")
	cookieName := os.Getenv("SESSION_COOKIE_NAME")
	if cookieName == "" {
		if appEnv == "production" {
			cookieName = "__Host-backup_session"
		} else {
			cookieName = "backup_session"
		}
	}
	return Config{
		AppEnv:                          appEnv,
		HTTPAddr:                        env("HTTP_ADDR", ":8080"),
		PublicBaseURL:                   env("PUBLIC_BASE_URL", "http://localhost:8080"),
		AllowedOrigins:                  parseOrigins(env("ALLOWED_ORIGINS", "http://localhost:8080,http://localhost:3000")),
		JSONBodyLimitBytes:              int64(intEnv("JSON_BODY_LIMIT_BYTES", 1048576)),
		AuthIPRateLimitPerMinute:        intEnv("AUTH_IP_RATE_LIMIT_PER_MINUTE", 20),
		AuthEmailRateLimitPerMinute:     intEnv("AUTH_EMAIL_RATE_LIMIT_PER_MINUTE", 5),
		SetupIPRateLimitPerMinute:       intEnv("SETUP_IP_RATE_LIMIT_PER_MINUTE", 5),
		RunnerJobRateLimitPerMinute:     intEnv("RUNNER_JOB_RATE_LIMIT_PER_MINUTE", 120),
		RateLimitProgressiveBaseSeconds: intEnv("RATE_LIMIT_PROGRESSIVE_BASE_SECONDS", 5),
		RateLimitProgressiveMaxSeconds:  intEnv("RATE_LIMIT_PROGRESSIVE_MAX_SECONDS", 300),

		DataDir:      env("DATA_DIR", "/data"),
		DatabasePath: env("DATABASE_PATH", "/data/backup-control.db"),

		DockerHost:             env("DOCKER_HOST", "unix:///var/run/docker.sock"),
		RunnerImage:            env("RUNNER_IMAGE", "convex-backup-runner:local"),
		BackupJobTimeout:       seconds("BACKUP_JOB_TIMEOUT_SECONDS", 3600),
		KeepFailedContainers:   boolEnv("KEEP_FAILED_CONTAINERS", false),
		RunnerAllowHostGateway: boolEnv("RUNNER_ALLOW_HOST_GATEWAY", false),

		SchedulerEnabled:                  boolEnv("SCHEDULER_ENABLED", true),
		SchedulerTick:                     seconds("SCHEDULER_TICK_SECONDS", 30),
		MaxConcurrentBackups:              intEnv("MAX_CONCURRENT_BACKUPS", 2),
		MaxConcurrentBackupsPerDeployment: intEnv("MAX_CONCURRENT_BACKUPS_PER_DEPLOYMENT", 1),

		S3Endpoint:        env("S3_ENDPOINT", "http://minio:9000"),
		S3Region:          env("S3_REGION", "us-east-1"),
		S3Bucket:          env("S3_BUCKET", "convex-backups"),
		S3Prefix:          env("S3_PREFIX", ""),
		S3AccessKeyID:     env("S3_ACCESS_KEY_ID", "minioadmin"),
		S3SecretAccessKey: env("S3_SECRET_ACCESS_KEY", "minioadmin"),
		S3ForcePathStyle:  boolEnv("S3_FORCE_PATH_STYLE", true),
		S3PresignedURLTTL: seconds("S3_PRESIGNED_URL_TTL_SECONDS", 900),

		ConvexAllowedHosts:     parseHosts(env("CONVEX_ALLOWED_HOSTS", "")),
		AllowPrivateConvexURLs: boolEnv("ALLOW_PRIVATE_CONVEX_URLS", false),

		SessionCookieName: cookieName,
		SessionSecret:     os.Getenv("SESSION_SECRET"),
		SessionTTL:        hours("SESSION_TTL_HOURS", 168),
		SessionIdleTTL:    hours("SESSION_IDLE_TIMEOUT_HOURS", 24),
		TrustedProxyCIDRs: parseCIDRs(env("TRUSTED_PROXY_CIDRS", "")),

		SecretsEncryptionKey: os.Getenv("SECRETS_ENCRYPTION_KEY"),
		JobLogSQLiteLimit:    intEnv("JOB_LOG_SQLITE_LIMIT", 500),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func intEnv(key string, fallback int) int {
	v, err := strconv.Atoi(os.Getenv(key))
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}

func boolEnv(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	return v == "1" || v == "true" || v == "yes"
}

func seconds(key string, fallback int) time.Duration {
	return time.Duration(intEnv(key, fallback)) * time.Second
}

func hours(key string, fallback int) time.Duration {
	return time.Duration(intEnv(key, fallback)) * time.Hour
}

func parseOrigins(raw string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out[part] = struct{}{}
		}
	}
	return out
}

func parseHosts(raw string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.ToLower(strings.TrimSpace(part))
		part = strings.TrimSuffix(part, ".")
		if part != "" {
			out[part] = struct{}{}
		}
	}
	return out
}

func parseCIDRs(raw string) []netip.Prefix {
	var out []netip.Prefix
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		prefix, err := netip.ParsePrefix(part)
		if err != nil {
			continue
		}
		out = append(out, prefix.Masked())
	}
	return out
}
