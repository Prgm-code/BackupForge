package api

import (
	"net/http"
	"strings"

	"backup-forge-orchestrator/internal/auth"
	"backup-forge-orchestrator/internal/config"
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
}

func NewRouter(s *Server) http.Handler {
	r := chi.NewRouter()
	r.Use(s.originMiddleware)
	mountDocs(r)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ready"}) })

	r.Get("/api/setup/status", s.setupStatus)
	r.Post("/api/setup/admin", s.setupAdmin)
	r.Post("/api/auth/login", s.login)

	r.Group(func(pr chi.Router) {
		pr.Use(s.requireAuth)
		pr.Post("/api/auth/logout", s.logout)
		pr.Get("/api/auth/me", s.me)
		pr.Get("/api/auth/sessions", s.sessions)
		pr.Delete("/api/auth/sessions/{id}", s.revokeSession)
		pr.Get("/api/events", s.Events.ServeHTTP)

		pr.Get("/api/projects", s.listProjects)
		pr.Post("/api/projects", s.createProject)
		pr.Get("/api/projects/{id}", s.getProject)
		pr.Patch("/api/projects/{id}", s.updateProject)
		pr.Delete("/api/projects/{id}", s.deleteProject)

		pr.Get("/api/deployments", s.listDeployments)
		pr.Post("/api/deployments", s.createDeployment)
		pr.Get("/api/deployments/{id}", s.getDeployment)
		pr.Patch("/api/deployments/{id}", s.updateDeployment)
		pr.Delete("/api/deployments/{id}", s.deleteDeployment)

		pr.Get("/api/deployments/{id}/policies", s.listPolicies)
		pr.Post("/api/deployments/{id}/policies", s.createPolicy)
		pr.Get("/api/policies/{id}", s.getPolicy)
		pr.Patch("/api/policies/{id}", s.updatePolicy)
		pr.Delete("/api/policies/{id}", s.deletePolicy)
		pr.Post("/api/policies/{id}/enable", s.enablePolicy)
		pr.Post("/api/policies/{id}/disable", s.disablePolicy)

		pr.Post("/api/deployments/{id}/backups", s.createBackup)
		pr.Get("/api/deployments/{id}/backups", s.listDeploymentBackups)
		pr.Get("/api/backups/{id}", s.getBackup)
		pr.Get("/api/backups/{id}/download-url", s.downloadURL)
		pr.Post("/api/backups/{id}/cancel", s.cancelBackup)
	})

	r.Post("/api/runner/jobs/{id}/progress", s.runnerProgress)
	r.Post("/api/runner/jobs/{id}/logs", s.runnerLogs)
	r.Post("/api/runner/jobs/{id}/complete", s.runnerComplete)
	r.Post("/api/runner/jobs/{id}/fail", s.runnerFail)
	return r
}

func (s *Server) originMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
