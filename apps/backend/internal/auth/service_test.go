package auth

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"path/filepath"
	"testing"
	"time"

	"backup-forge-orchestrator/internal/config"
	"backup-forge-orchestrator/internal/db"
	"github.com/google/uuid"
)

func TestNormalizeIPPrefersCleanIPv4(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "localhost ipv6 with port", input: "[::1]:55274", want: "127.0.0.1"},
		{name: "localhost ipv6", input: "::1", want: "127.0.0.1"},
		{name: "ipv4 with port", input: "192.168.1.40:55274", want: "192.168.1.40"},
		{name: "forwarded list", input: " 10.0.0.2, 192.168.1.40 ", want: "10.0.0.2"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeIP(tt.input); got != tt.want {
				t.Fatalf("NormalizeIP(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestClientIPTrustsForwardedForOnlyFromTrustedProxy(t *testing.T) {
	cfg := config.Config{
		TrustedProxyCIDRs: []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")},
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.10:55274"
	req.Header.Set("X-Forwarded-For", "198.51.100.20")
	if got := ClientIP(req, cfg); got != "203.0.113.10" {
		t.Fatalf("ClientIP from untrusted remote = %q, want direct remote", got)
	}

	req.RemoteAddr = "10.1.2.3:55274"
	if got := ClientIP(req, cfg); got != "198.51.100.20" {
		t.Fatalf("ClientIP from trusted proxy = %q, want forwarded client", got)
	}

	req.Header.Set("X-Forwarded-For", "192.0.2.99, 198.51.100.20")
	if got := ClientIP(req, cfg); got != "198.51.100.20" {
		t.Fatalf("ClientIP with spoofed forwarded chain = %q, want boundary client", got)
	}
}

func TestAuthenticateRevokesIdleExpiredSession(t *testing.T) {
	gdb, err := db.Open(filepath.Join(t.TempDir(), "backupforge.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	cfg := config.Config{
		SessionCookieName: "backup_session",
		SessionTTL:        time.Hour,
		SessionIdleTTL:    time.Minute,
	}
	svc := Service{DB: gdb, Cfg: cfg}
	user := db.User{
		ID:        uuid.NewString(),
		Email:     "idle-session@example.com",
		Role:      db.RoleAdmin,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if err := gdb.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	token, sess, err := svc.CreateSession(req, user)
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	stale := time.Now().UTC().Add(-2 * time.Minute)
	if err := gdb.Model(&db.Session{}).Where("id = ?", sess.ID).Update("last_seen_at", stale).Error; err != nil {
		t.Fatalf("stale session: %v", err)
	}

	authReq := httptest.NewRequest(http.MethodGet, "/", nil)
	authReq.AddCookie(&http.Cookie{Name: cfg.SessionCookieName, Value: token})
	if _, _, err := svc.Authenticate(authReq); err == nil {
		t.Fatal("expected idle-expired session to be rejected")
	}

	var stored db.Session
	if err := gdb.First(&stored, "id = ?", sess.ID).Error; err != nil {
		t.Fatalf("load session: %v", err)
	}
	if stored.RevokedAt == nil {
		t.Fatal("expected idle-expired session to be revoked")
	}
}
