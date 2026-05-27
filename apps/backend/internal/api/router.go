package api

import (
	"context"
	"log"
	"mime"
	"net/http"
	"strings"
	"time"

	"backup-forge-orchestrator/internal/auth"
	"backup-forge-orchestrator/internal/config"
	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/events"
	"backup-forge-orchestrator/internal/jobs"
	"backup-forge-orchestrator/internal/secrets"
	"backup-forge-orchestrator/internal/storage"
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type Server struct {
	DB      *gorm.DB
	Cfg     config.Config
	Auth    auth.Service
	Secrets secrets.Service
	Jobs    jobs.Service
	Events  *events.Broker
	Storage *storage.Client

	rateLimits *rateLimitStore
}

func NewRouter(s *Server) http.Handler {
	s.rateLimitStore()
	r := chi.NewRouter()
	r.Use(requestLogMiddleware)
	r.Use(s.originMiddleware)
	r.Use(s.jsonBodyMiddleware)
	mountDocs(r)
	r.Get("/healthz", s.trace("healthz", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) }))
	r.Get("/readyz", s.trace("readyz", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ready"}) }))

	r.Get("/api/setup/status", s.trace("setup.status", s.setupStatus))
	r.Post("/api/setup/admin", s.trace("setup.admin", s.setupAdmin))
	r.Post("/api/auth/login", s.trace("auth.login", s.login))

	r.Group(func(pr chi.Router) {
		pr.Use(s.requireAuth)
		pr.Post("/api/auth/logout", s.trace("auth.logout", s.logout))
		pr.Get("/api/auth/me", s.trace("auth.me", s.me))
		pr.Get("/api/auth/sessions", s.trace("auth.sessions.list", s.sessions))
		pr.Delete("/api/auth/sessions/{id}", s.trace("auth.sessions.revoke", s.revokeSession))
		pr.Post("/api/auth/password", s.trace("auth.password.change", s.changePassword))
		pr.Get("/api/events", s.trace("events.stream", s.eventsStream))

		pr.Get("/api/users", s.requireAnyRole(db.RoleAdmin)(s.trace("users.list", s.listUsers)))
		pr.Post("/api/users", s.requireAnyRole(db.RoleAdmin)(s.trace("users.create", s.createUser)))
		pr.Patch("/api/users/{id}", s.requireAnyRole(db.RoleAdmin)(s.trace("users.update", s.updateUser)))
		pr.Post("/api/users/{id}/password", s.requireAnyRole(db.RoleAdmin)(s.trace("users.password.reset", s.resetUserPassword)))
		pr.Post("/api/users/{id}/disable", s.requireAnyRole(db.RoleAdmin)(s.trace("users.disable", s.disableUser)))
		pr.Post("/api/users/{id}/enable", s.requireAnyRole(db.RoleAdmin)(s.trace("users.enable", s.enableUser)))

		pr.Get("/api/projects", s.trace("projects.list", s.listProjects))
		pr.Post("/api/projects", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("projects.create", s.createProject)))
		pr.Get("/api/projects/{id}", s.trace("projects.get", s.getProject))
		pr.Patch("/api/projects/{id}", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("projects.update", s.updateProject)))
		pr.Delete("/api/projects/{id}", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("projects.delete", s.deleteProject)))

		pr.Get("/api/deployments", s.trace("deployments.list", s.listDeployments))
		pr.Post("/api/deployments", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("deployments.create", s.createDeployment)))
		pr.Get("/api/deployments/{id}", s.trace("deployments.get", s.getDeployment))
		pr.Patch("/api/deployments/{id}", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("deployments.update", s.updateDeployment)))
		pr.Delete("/api/deployments/{id}", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("deployments.delete", s.deleteDeployment)))

		pr.Get("/api/deployments/{id}/policies", s.trace("policies.list", s.listPolicies))
		pr.Post("/api/deployments/{id}/policies", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("policies.create", s.createPolicy)))
		pr.Get("/api/policies/{id}", s.trace("policies.get", s.getPolicy))
		pr.Patch("/api/policies/{id}", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("policies.update", s.updatePolicy)))
		pr.Delete("/api/policies/{id}", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("policies.delete", s.deletePolicy)))
		pr.Post("/api/policies/{id}/enable", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("policies.enable", s.enablePolicy)))
		pr.Post("/api/policies/{id}/disable", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("policies.disable", s.disablePolicy)))
		pr.Get("/api/policies/{id}/runs", s.trace("policies.runs", s.listPolicyRuns))

		pr.Post("/api/deployments/{id}/backups", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("backups.create", s.createBackup)))
		pr.Get("/api/deployments/{id}/backups", s.trace("backups.list_by_deployment", s.listDeploymentBackups))
		pr.Get("/api/backups/{id}", s.trace("backups.get", s.getBackup))
		pr.Get("/api/backups/{id}/logs", s.trace("backups.logs", s.listBackupLogs))
		pr.Get("/api/backups/{id}/download-url", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("backups.download_url", s.downloadURL)))
		pr.Post("/api/backups/{id}/cancel", s.requireAnyRole(db.RoleAdmin, db.RoleOperator)(s.trace("backups.cancel", s.cancelBackup)))
	})

	r.Post("/api/runner/jobs/{id}/progress", s.trace("runner.progress", s.runnerProgress))
	r.Post("/api/runner/jobs/{id}/logs", s.trace("runner.logs", s.runnerLogs))
	r.Post("/api/runner/jobs/{id}/complete", s.trace("runner.complete", s.runnerComplete))
	r.Post("/api/runner/jobs/{id}/fail", s.trace("runner.fail", s.runnerFail))
	return r
}

const defaultJSONBodyLimitBytes int64 = 1 << 20

type traceMetaKey struct{}

type traceMeta struct {
	handler string
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(data []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(data)
	r.bytes += n
	return n, err
}

func (r *statusRecorder) Flush() {
	if flusher, ok := r.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

func requestLogMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		meta := &traceMeta{}
		r = r.WithContext(context.WithValue(r.Context(), traceMetaKey{}, meta))
		recorder := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(recorder, r)
		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}
		route := ""
		if routeCtx := chi.RouteContext(r.Context()); routeCtx != nil {
			route = routeCtx.RoutePattern()
		}
		handler := meta.handler
		if handler == "" {
			handler = "middleware"
		}
		log.Printf(
			"[api]\n  request : %s %s\n  route   : %s\n  handler : %s\n  status  : %d\n  bytes   : %d\n  took    : %s\n  origin  : %s\n  referer : %s\n  remote  : %s",
			r.Method,
			requestPath(r),
			emptyDash(route),
			handler,
			status,
			recorder.bytes,
			time.Since(start).Round(time.Millisecond),
			emptyDash(r.Header.Get("Origin")),
			emptyDash(r.Header.Get("Referer")),
			r.RemoteAddr,
		)
	})
}

func (s *Server) trace(name string, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if meta, ok := r.Context().Value(traceMetaKey{}).(*traceMeta); ok {
			meta.handler = name
		}
		handler(w, r)
	}
}

func requestPath(r *http.Request) string {
	if r.URL.RawQuery == "" {
		return r.URL.Path
	}
	return r.URL.Path + "?" + r.URL.RawQuery
}

func emptyDash(value string) string {
	if value == "" {
		return "-"
	}
	return value
}

func (s *Server) originMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			if _, ok := s.Cfg.AllowedOrigins[origin]; ok {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
				w.Header().Add("Vary", "Origin")
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/runner/") || r.URL.Path == "/openapi.yaml" || strings.HasPrefix(r.URL.Path, "/docs") {
			next.ServeHTTP(w, r)
			return
		}
		if !auth.CheckOrigin(s.Cfg, r) {
			writeError(w, http.StatusForbidden, "forbidden", "Invalid origin")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) jsonBodyMiddleware(next http.Handler) http.Handler {
	limit := s.Cfg.JSONBodyLimitBytes
	if limit <= 0 {
		limit = defaultJSONBodyLimitBytes
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, limit)
		}
		if requiresJSONContentType(r) && !hasJSONContentType(r) {
			writeError(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func requiresJSONContentType(r *http.Request) bool {
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		return false
	}
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
	default:
		return false
	}
	return r.ContentLength != 0
}

func hasJSONContentType(r *http.Request) bool {
	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		return false
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && mediaType == "application/json"
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, sess, err := s.Auth.Authenticate(r)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized", "Unauthorized")
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithIdentity(r.Context(), user, sess)))
	})
}

func (s *Server) requireAnyRole(roles ...string) func(http.HandlerFunc) http.HandlerFunc {
	allowed := map[string]struct{}{}
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			user, ok := auth.UserFromContext(r.Context())
			if !ok {
				writeError(w, http.StatusUnauthorized, "unauthorized", "Unauthorized")
				return
			}
			if _, ok := allowed[user.Role]; !ok {
				writeError(w, http.StatusForbidden, "forbidden", "Forbidden")
				return
			}
			next.ServeHTTP(w, r)
		}
	}
}

func (s *Server) eventsStream(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.UserFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Unauthorized")
		return
	}
	s.Events.ServeHTTPForRole(w, r, user.Role)
}
