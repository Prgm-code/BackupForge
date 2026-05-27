package api

import (
	"net/http"
	"time"

	"backup-forge-orchestrator/internal/auth"
	"backup-forge-orchestrator/internal/db"
	"github.com/google/uuid"
)

func (s *Server) setupStatus(w http.ResponseWriter, r *http.Request) {
	var count int64
	s.DB.Model(&db.User{}).Count(&count)
	writeJSON(w, 200, map[string]bool{"needs_setup": count == 0})
}

func (s *Server) setupAdmin(w http.ResponseWriter, r *http.Request) {
	var count int64
	s.DB.Model(&db.User{}).Count(&count)
	if count > 0 {
		writeError(w, http.StatusConflict, "conflict", "Setup already completed")
		return
	}
	var req struct{ Email, Name, Password string }
	if err := decodeJSON(r, &req); err != nil || auth.ValidatePasswordInput(req.Email, req.Password) != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "Valid email and password are required")
		return
	}
	hash, _ := auth.HashPassword(req.Password)
	now := time.Now().UTC()
	user := db.User{ID: uuid.NewString(), Email: req.Email, Name: &req.Name, PasswordHash: &hash, Role: "admin", CreatedAt: now, UpdatedAt: now}
	if err := s.DB.Create(&user).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not create admin")
		return
	}
	token, _, err := s.Auth.CreateSession(r, user)
	if err != nil {
		writeError(w, 500, "internal_error", "Could not create session")
		return
	}
	s.Auth.SetCookie(w, token)
	writeJSON(w, 201, userDTO(user))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req struct{ Email, Password string }
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, 400, "bad_request", "Invalid JSON")
		return
	}
	var user db.User
	if err := s.DB.First(&user, "email = ?", req.Email).Error; err != nil || user.PasswordHash == nil || auth.CheckPassword(*user.PasswordHash, req.Password) != nil {
		writeError(w, 401, "unauthorized", "Invalid credentials")
		return
	}
	token, _, err := s.Auth.CreateSession(r, user)
	if err != nil {
		writeError(w, 500, "internal_error", "Could not create session")
		return
	}
	s.Auth.SetCookie(w, token)
	writeJSON(w, 200, userDTO(user))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if sess, ok := auth.SessionFromContext(r.Context()); ok {
		_ = s.Auth.RevokeSession(sess.ID)
	}
	s.Auth.ClearCookie(w)
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	writeJSON(w, 200, userDTO(user))
}

func (s *Server) sessions(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	var sessions []db.Session
	s.DB.Where("user_id = ? AND revoked_at IS NULL AND expires_at > ?", user.ID, time.Now().UTC()).Find(&sessions)
	writeJSON(w, 200, sessions)
}

func (s *Server) revokeSession(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	id := chiURL(r, "id")
	if err := s.DB.Model(&db.Session{}).Where("id = ? AND user_id = ?", id, user.ID).Update("revoked_at", time.Now().UTC()).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not revoke session")
		return
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func userDTO(u db.User) map[string]any {
	return map[string]any{"id": u.ID, "email": u.Email, "name": u.Name, "role": u.Role}
}
