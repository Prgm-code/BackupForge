package api

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"sync"
	"time"

	"backup-forge-orchestrator/internal/auth"
	"backup-forge-orchestrator/internal/config"
	"golang.org/x/time/rate"
)

const rateLimitEntryTTL = 15 * time.Minute

type rateLimitSpec struct {
	Name      string
	PerMinute int
	Burst     int
}

type rateLimitEntry struct {
	limiter     *rate.Limiter
	lastSeen    time.Time
	violations  int
	lockedUntil time.Time
}

type rateLimitStore struct {
	mu          sync.Mutex
	entries     map[string]*rateLimitEntry
	lastCleanup time.Time
}

func newRateLimitStore() *rateLimitStore {
	return &rateLimitStore{entries: map[string]*rateLimitEntry{}}
}

func (s *Server) allowRateLimit(w http.ResponseWriter, r *http.Request, spec rateLimitSpec, key string) bool {
	if spec.PerMinute <= 0 {
		return true
	}
	store := s.rateLimitStore()
	allowed, retryAfter := store.allow(rateLimitKey(spec.Name, key), spec, s.Cfg, time.Now().UTC())
	if allowed {
		return true
	}
	retrySeconds := int((retryAfter + time.Second - 1) / time.Second)
	if retrySeconds < 1 {
		retrySeconds = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(retrySeconds))
	writeError(w, http.StatusTooManyRequests, "rate_limited", "Too many requests")
	return false
}

func (s *Server) rateLimitStore() *rateLimitStore {
	if s.rateLimits == nil {
		s.rateLimits = newRateLimitStore()
	}
	return s.rateLimits
}

func (s *Server) loginIPRateLimit() rateLimitSpec {
	perMinute := defaultInt(s.Cfg.AuthIPRateLimitPerMinute, 20)
	return rateLimitSpec{Name: "auth_login_ip", PerMinute: perMinute, Burst: rateLimitBurst(perMinute, 5)}
}

func (s *Server) loginEmailRateLimit() rateLimitSpec {
	perMinute := defaultInt(s.Cfg.AuthEmailRateLimitPerMinute, 5)
	return rateLimitSpec{Name: "auth_login_email", PerMinute: perMinute, Burst: rateLimitBurst(perMinute, 3)}
}

func (s *Server) setupIPRateLimit() rateLimitSpec {
	perMinute := defaultInt(s.Cfg.SetupIPRateLimitPerMinute, 5)
	return rateLimitSpec{Name: "setup_admin_ip", PerMinute: perMinute, Burst: rateLimitBurst(perMinute, 3)}
}

func (s *Server) runnerJobRateLimit() rateLimitSpec {
	perMinute := defaultInt(s.Cfg.RunnerJobRateLimitPerMinute, 120)
	return rateLimitSpec{Name: "runner_job_token", PerMinute: perMinute, Burst: rateLimitBurst(perMinute, 30)}
}

func (s *rateLimitStore) allow(key string, spec rateLimitSpec, cfg config.Config, now time.Time) (bool, time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cleanup(now)

	entry := s.entries[key]
	if entry == nil {
		entry = &rateLimitEntry{limiter: rate.NewLimiter(rate.Every(time.Minute/time.Duration(spec.PerMinute)), spec.Burst)}
		s.entries[key] = entry
	}
	entry.lastSeen = now

	if now.Before(entry.lockedUntil) {
		return false, entry.lockedUntil.Sub(now)
	}
	if entry.limiter.AllowN(now, 1) {
		if entry.violations > 0 {
			entry.violations--
		}
		return true, 0
	}

	entry.violations++
	lockout := progressiveLockout(entry.violations, cfg)
	entry.lockedUntil = now.Add(lockout)
	return false, lockout
}

func (s *rateLimitStore) cleanup(now time.Time) {
	if !s.lastCleanup.IsZero() && now.Sub(s.lastCleanup) < time.Minute {
		return
	}
	for key, entry := range s.entries {
		if now.Sub(entry.lastSeen) > rateLimitEntryTTL && now.After(entry.lockedUntil) {
			delete(s.entries, key)
		}
	}
	s.lastCleanup = now
}

func progressiveLockout(violations int, cfg config.Config) time.Duration {
	base := time.Duration(defaultInt(cfg.RateLimitProgressiveBaseSeconds, 5)) * time.Second
	maximum := time.Duration(defaultInt(cfg.RateLimitProgressiveMaxSeconds, 300)) * time.Second
	lockout := base
	for i := 1; i < violations && lockout < maximum; i++ {
		lockout *= 2
	}
	if lockout > maximum {
		return maximum
	}
	return lockout
}

func requestIP(r *http.Request) string {
	if v := r.Header.Get("X-Forwarded-For"); v != "" {
		return auth.NormalizeIP(v)
	}
	return auth.NormalizeIP(r.RemoteAddr)
}

func runnerRateLimitKey(r *http.Request) string {
	sum := sha256.Sum256([]byte(r.Header.Get("Authorization")))
	return chiURL(r, "id") + ":" + hex.EncodeToString(sum[:])
}

func rateLimitKey(scope, key string) string {
	if key == "" {
		key = "-"
	}
	return scope + ":" + key
}

func defaultInt(value, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

func rateLimitBurst(perMinute, fallback int) int {
	if perMinute < fallback {
		return perMinute
	}
	return fallback
}
