package api

import (
	"net/http"
	"strings"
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
	if !s.allowRateLimit(w, r, s.setupIPRateLimit(), requestIP(r, s.Cfg)) {
		return
	}
	var count int64
	s.DB.Model(&db.User{}).Count(&count)
	if count > 0 {
		writeError(w, http.StatusConflict, "conflict", "Setup already completed")
		return
	}
	var req struct{ Email, Name, Password string }
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if auth.ValidatePasswordInput(req.Email, req.Password) != nil {
		writeError(w, http.StatusBadRequest, "validation_failed", "Valid email and password are required")
		return
	}
	req.Email = normalizeEmail(req.Email)
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, 500, "internal_error", "Could not create admin")
		return
	}
	now := time.Now().UTC()
	user := db.User{ID: uuid.NewString(), Email: req.Email, Name: strPtr(req.Name), PasswordHash: &hash, Role: db.RoleAdmin, CreatedAt: now, UpdatedAt: now}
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
	if !s.allowRateLimit(w, r, s.loginIPRateLimit(), requestIP(r, s.Cfg)) {
		return
	}
	var req struct{ Email, Password string }
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if email := normalizeEmail(req.Email); email != "" {
		if !s.allowRateLimit(w, r, s.loginEmailRateLimit(), email) {
			return
		}
	}
	var user db.User
	if err := s.DB.First(&user, "email = ?", normalizeEmail(req.Email)).Error; err != nil || user.PasswordHash == nil || user.DisabledAt != nil || auth.CheckPassword(*user.PasswordHash, req.Password) != nil {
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
	current, _ := auth.SessionFromContext(r.Context())
	scope := r.URL.Query().Get("scope")
	if scope == "" {
		scope = "mine"
	}
	var sessions []db.Session
	query := s.DB.Preload("User").Where("revoked_at IS NULL AND expires_at > ?", time.Now().UTC()).Order("created_at desc")
	if scope == "all" {
		if user.Role != db.RoleAdmin {
			writeError(w, http.StatusForbidden, "forbidden", "Forbidden")
			return
		}
	} else if scope == "mine" {
		query = query.Where("user_id = ?", user.ID)
	} else {
		writeError(w, 400, "validation_failed", "Invalid session scope")
		return
	}
	if err := query.Find(&sessions).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not load sessions")
		return
	}
	items := make([]map[string]any, 0, len(sessions))
	for _, sess := range sessions {
		items = append(items, sessionDTO(sess, sess.ID == current.ID))
	}
	writeJSON(w, 200, items)
}

func (s *Server) revokeSession(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	current, _ := auth.SessionFromContext(r.Context())
	id := chiURL(r, "id")
	query := s.DB.Model(&db.Session{}).Where("id = ? AND revoked_at IS NULL", id)
	if user.Role != db.RoleAdmin {
		query = query.Where("user_id = ?", user.ID)
	}
	if err := query.Update("revoked_at", time.Now().UTC()).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not revoke session")
		return
	}
	s.audit(user, "session.revoked", "session", &id)
	if id == current.ID {
		s.Auth.ClearCookie(w)
	}
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.UserFromContext(r.Context())
	current, _ := auth.SessionFromContext(r.Context())
	var req struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if err := auth.ValidatePassword(req.NewPassword); err != nil {
		writeError(w, 400, "validation_failed", "Password must be at least 8 characters")
		return
	}
	var stored db.User
	if err := s.DB.First(&stored, "id = ?", user.ID).Error; err != nil || stored.PasswordHash == nil || auth.CheckPassword(*stored.PasswordHash, req.CurrentPassword) != nil {
		writeError(w, 401, "unauthorized", "Invalid current password")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeError(w, 500, "internal_error", "Could not update password")
		return
	}
	now := time.Now().UTC()
	if err := s.DB.Model(&db.User{}).Where("id = ?", user.ID).Updates(map[string]any{"password_hash": hash, "updated_at": now}).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not update password")
		return
	}
	s.DB.Model(&db.Session{}).Where("user_id = ? AND id <> ? AND revoked_at IS NULL", user.ID, current.ID).Update("revoked_at", now)
	s.audit(user, "user.password_changed", "user", &user.ID)
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	var users []db.User
	if err := s.DB.Order("created_at desc").Find(&users).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not load users")
		return
	}
	items := make([]map[string]any, 0, len(users))
	for _, user := range users {
		items = append(items, userDTO(user))
	}
	writeJSON(w, 200, items)
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	var req struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	req.Email = normalizeEmail(req.Email)
	if req.Role == "" {
		req.Role = db.RoleViewer
	}
	if err := auth.ValidatePasswordInput(req.Email, req.Password); err != nil || !validRole(req.Role) {
		writeError(w, 400, "validation_failed", "Valid email, password, and role are required")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, 500, "internal_error", "Could not create user")
		return
	}
	now := time.Now().UTC()
	user := db.User{ID: uuid.NewString(), Email: req.Email, Name: strPtr(req.Name), PasswordHash: &hash, Role: req.Role, CreatedAt: now, UpdatedAt: now}
	if err := s.DB.Create(&user).Error; err != nil {
		writeError(w, 409, "conflict", "User already exists")
		return
	}
	s.audit(actor, "user.created", "user", &user.ID)
	writeJSON(w, 201, userDTO(user))
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	id := chiURL(r, "id")
	var user db.User
	if err := s.DB.First(&user, "id = ?", id).Error; err != nil {
		writeError(w, 404, "not_found", "User not found")
		return
	}
	var req struct {
		Email *string `json:"email"`
		Name  *string `json:"name"`
		Role  *string `json:"role"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	updates := map[string]any{"updated_at": time.Now().UTC()}
	if req.Email != nil {
		email := normalizeEmail(*req.Email)
		if !strings.Contains(email, "@") {
			writeError(w, 400, "validation_failed", "Valid email is required")
			return
		}
		updates["email"] = email
	}
	if req.Name != nil {
		updates["name"] = strPtr(*req.Name)
	}
	if req.Role != nil {
		if !validRole(*req.Role) {
			writeError(w, 400, "validation_failed", "Invalid role")
			return
		}
		if user.Role == db.RoleAdmin && *req.Role != db.RoleAdmin && s.activeAdminCount(user.ID) == 0 {
			writeError(w, 409, "conflict", "At least one active admin is required")
			return
		}
		updates["role"] = *req.Role
	}
	if err := s.DB.Model(&user).Updates(updates).Error; err != nil {
		writeError(w, 409, "conflict", "Could not update user")
		return
	}
	s.audit(actor, "user.updated", "user", &id)
	s.DB.First(&user, "id = ?", id)
	writeJSON(w, 200, userDTO(user))
}

func (s *Server) resetUserPassword(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	id := chiURL(r, "id")
	if actor.ID == id {
		writeError(w, 400, "validation_failed", "Use the account password form for your own password")
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if err := auth.ValidatePassword(req.Password); err != nil {
		writeError(w, 400, "validation_failed", "Password must be at least 8 characters")
		return
	}
	if err := s.DB.First(&db.User{}, "id = ?", id).Error; err != nil {
		writeError(w, 404, "not_found", "User not found")
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, 500, "internal_error", "Could not reset password")
		return
	}
	now := time.Now().UTC()
	if err := s.DB.Model(&db.User{}).Where("id = ?", id).Updates(map[string]any{"password_hash": hash, "updated_at": now}).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not reset password")
		return
	}
	s.DB.Model(&db.Session{}).Where("user_id = ? AND revoked_at IS NULL", id).Update("revoked_at", now)
	s.audit(actor, "user.password_reset", "user", &id)
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) disableUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	id := chiURL(r, "id")
	if actor.ID == id {
		writeError(w, 400, "validation_failed", "You cannot disable your own user")
		return
	}
	var user db.User
	if err := s.DB.First(&user, "id = ?", id).Error; err != nil {
		writeError(w, 404, "not_found", "User not found")
		return
	}
	if user.Role == db.RoleAdmin && s.activeAdminCount(user.ID) == 0 {
		writeError(w, 409, "conflict", "At least one active admin is required")
		return
	}
	now := time.Now().UTC()
	if err := s.DB.Model(&user).Updates(map[string]any{"disabled_at": now, "updated_at": now}).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not disable user")
		return
	}
	s.DB.Model(&db.Session{}).Where("user_id = ? AND revoked_at IS NULL", id).Update("revoked_at", now)
	s.audit(actor, "user.disabled", "user", &id)
	s.DB.First(&user, "id = ?", id)
	writeJSON(w, 200, userDTO(user))
}

func (s *Server) enableUser(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.UserFromContext(r.Context())
	id := chiURL(r, "id")
	var user db.User
	if err := s.DB.First(&user, "id = ?", id).Error; err != nil {
		writeError(w, 404, "not_found", "User not found")
		return
	}
	if err := s.DB.Model(&user).Updates(map[string]any{"disabled_at": nil, "updated_at": time.Now().UTC()}).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not enable user")
		return
	}
	s.audit(actor, "user.enabled", "user", &id)
	s.DB.First(&user, "id = ?", id)
	writeJSON(w, 200, userDTO(user))
}

func userDTO(u db.User) map[string]any {
	return map[string]any{"id": u.ID, "email": u.Email, "name": u.Name, "role": u.Role, "created_at": u.CreatedAt, "updated_at": u.UpdatedAt, "disabled_at": u.DisabledAt}
}

func sessionDTO(sess db.Session, current bool) map[string]any {
	item := map[string]any{
		"id":           sess.ID,
		"user_id":      sess.UserID,
		"user_agent":   sess.UserAgent,
		"ip_address":   auth.NormalizeIP(sess.IPAddress),
		"expires_at":   sess.ExpiresAt,
		"created_at":   sess.CreatedAt,
		"last_seen_at": sess.LastSeenAt,
		"revoked_at":   sess.RevokedAt,
		"current":      current,
	}
	if sess.User.ID != "" {
		item["user"] = userDTO(sess.User)
	}
	return item
}

func validRole(role string) bool {
	return role == db.RoleAdmin || role == db.RoleOperator || role == db.RoleViewer
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *Server) activeAdminCount(excludeUserID string) int64 {
	var count int64
	query := s.DB.Model(&db.User{}).Where("role = ? AND disabled_at IS NULL", db.RoleAdmin)
	if excludeUserID != "" {
		query = query.Where("id <> ?", excludeUserID)
	}
	query.Count(&count)
	return count
}

func (s *Server) audit(actor db.User, action, targetType string, targetID *string) {
	actorID := actor.ID
	_ = s.DB.Create(&db.AuditLog{
		ID:          uuid.NewString(),
		ActorType:   "user",
		ActorUserID: &actorID,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		CreatedAt:   time.Now().UTC(),
	}).Error
}
