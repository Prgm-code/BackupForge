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
		IPAddress:  clientIP(r),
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
	var sess db.Session
	err = s.DB.Preload("User").Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", TokenHash(c.Value), time.Now().UTC()).First(&sess).Error
	if err != nil {
		return db.User{}, db.Session{}, errors.New("invalid session")
	}
	if sess.User.DisabledAt != nil {
		return db.User{}, db.Session{}, errors.New("disabled user")
	}
	now := time.Now().UTC()
	if sess.LastSeenAt == nil || now.Sub(*sess.LastSeenAt) > time.Minute {
		s.DB.Model(&sess).Update("last_seen_at", now)
	}
	return sess.User, sess, nil
}

func (s Service) RevokeSession(id string) error {
	now := time.Now().UTC()
	return s.DB.Model(&db.Session{}).Where("id = ? AND revoked_at IS NULL", id).Update("revoked_at", now).Error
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

func clientIP(r *http.Request) string {
	if v := r.Header.Get("X-Forwarded-For"); v != "" {
		return NormalizeIP(v)
	}
	return NormalizeIP(r.RemoteAddr)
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

func ValidatePassword(password string) error {
	if password == "" {
		return fmt.Errorf("password is required")
	}
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	return nil
}
