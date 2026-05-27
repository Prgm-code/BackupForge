package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"backup-forge-orchestrator/internal/config"
	"backup-forge-orchestrator/internal/db"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type contextKey string

const userContextKey contextKey = "user"
const sessionContextKey contextKey = "session"

type Service struct {
	DB  *gorm.DB
	Cfg config.Config
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func CheckPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

func NewToken() (string, string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	return token, TokenHash(token), nil
}

func TokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s Service) CreateSession(r *http.Request, user db.User) (string, db.Session, error) {
	token, tokenHash, err := NewToken()
	if err != nil {
		return "", db.Session{}, err
	}
	now := time.Now().UTC()
	sess := db.Session{
		ID:         uuid.NewString(),
		UserID:     user.ID,
		TokenHash:  tokenHash,
		UserAgent:  r.UserAgent(),
		IPAddress:  ClientIP(r, s.Cfg),
		ExpiresAt:  now.Add(s.Cfg.SessionTTL),
		CreatedAt:  now,
		LastSeenAt: &now,
	}
	if err := s.DB.Create(&sess).Error; err != nil {
		return "", db.Session{}, err
	}
	return token, sess, nil
}

func (s Service) SetCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.Cfg.SessionCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(s.Cfg.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   s.Cfg.AppEnv == "production",
		SameSite: http.SameSiteLaxMode,
	})
}

func (s Service) ClearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.Cfg.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.Cfg.AppEnv == "production",
		SameSite: http.SameSiteLaxMode,
	})
}

func (s Service) Authenticate(r *http.Request) (db.User, db.Session, error) {
	c, err := r.Cookie(s.Cfg.SessionCookieName)
	if err != nil || c.Value == "" {
		return db.User{}, db.Session{}, errors.New("missing session")
	}
	now := time.Now().UTC()
	var sess db.Session
	err = s.DB.Preload("User").Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", TokenHash(c.Value), now).First(&sess).Error
	if err != nil {
		return db.User{}, db.Session{}, errors.New("invalid session")
	}
	if s.sessionIdleExpired(sess, now) {
		_ = s.revokeSessionAt(sess.ID, now)
		return db.User{}, db.Session{}, errors.New("invalid session")
	}
	if sess.User.DisabledAt != nil {
		return db.User{}, db.Session{}, errors.New("disabled user")
	}
	if sess.LastSeenAt == nil || now.Sub(*sess.LastSeenAt) > time.Minute {
		s.DB.Model(&sess).Update("last_seen_at", now)
	}
	return sess.User, sess, nil
}

func (s Service) RevokeSession(id string) error {
	return s.revokeSessionAt(id, time.Now().UTC())
}

func (s Service) revokeSessionAt(id string, now time.Time) error {
	return s.DB.Model(&db.Session{}).Where("id = ? AND revoked_at IS NULL", id).Update("revoked_at", now).Error
}

func (s Service) sessionIdleExpired(sess db.Session, now time.Time) bool {
	if s.Cfg.SessionIdleTTL <= 0 {
		return false
	}
	if sess.LastSeenAt == nil {
		return true
	}
	return now.Sub(*sess.LastSeenAt) > s.Cfg.SessionIdleTTL
}

func WithIdentity(ctx context.Context, user db.User, session db.Session) context.Context {
	ctx = context.WithValue(ctx, userContextKey, user)
	return context.WithValue(ctx, sessionContextKey, session)
}

func UserFromContext(ctx context.Context) (db.User, bool) {
	u, ok := ctx.Value(userContextKey).(db.User)
	return u, ok
}

func SessionFromContext(ctx context.Context) (db.Session, bool) {
	s, ok := ctx.Value(sessionContextKey).(db.Session)
	return s, ok
}

func ClientIP(r *http.Request, cfg config.Config) string {
	if v := r.Header.Get("X-Forwarded-For"); v != "" && requestFromTrustedProxy(r, cfg) {
		return forwardedClientIP(v, cfg)
	}
	return NormalizeIP(r.RemoteAddr)
}

func requestFromTrustedProxy(r *http.Request, cfg config.Config) bool {
	if len(cfg.TrustedProxyCIDRs) == 0 {
		return false
	}
	addr, ok := parseAddr(NormalizeIP(r.RemoteAddr))
	if !ok {
		return false
	}
	return trustedProxyAddr(addr, cfg)
}

func forwardedClientIP(value string, cfg config.Config) string {
	parts := strings.Split(value, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		ip := normalizeSingleIP(parts[i])
		addr, ok := parseAddr(ip)
		if !ok || !trustedProxyAddr(addr, cfg) {
			return ip
		}
	}
	return NormalizeIP(value)
}

func trustedProxyAddr(addr netip.Addr, cfg config.Config) bool {
	for _, prefix := range cfg.TrustedProxyCIDRs {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func ValidatePasswordInput(email, password string) error {
	if email == "" || password == "" {
		return fmt.Errorf("email and password are required")
	}
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	return nil
}

func NormalizeIP(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	for _, part := range strings.Split(value, ",") {
		if ip := normalizeSingleIP(part); ip != "" {
			return ip
		}
	}
	return value
}

func normalizeSingleIP(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = host
	} else {
		value = strings.Trim(value, "[]")
	}
	ip := net.ParseIP(value)
	if ip == nil {
		return value
	}
	if ip.IsLoopback() && ip.To4() == nil {
		return "127.0.0.1"
	}
	if v4 := ip.To4(); v4 != nil {
		return v4.String()
	}
	return ip.String()
}

func parseAddr(value string) (netip.Addr, bool) {
	addr, err := netip.ParseAddr(value)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr, true
}

func ValidatePassword(password string) error {
	if password == "" {
		return fmt.Errorf("password is required")
	}
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	return nil
}
