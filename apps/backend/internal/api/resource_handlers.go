package api

import (
	"net/http"
	"time"

	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/netpolicy"
	"github.com/google/uuid"
)

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) {
	var items []db.Project
	s.DB.Order("created_at desc").Find(&items)
	writeJSON(w, 200, items)
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name string }
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if req.Name == "" {
		writeError(w, 400, "validation_failed", "Project name is required")
		return
	}
	now := time.Now().UTC()
	item := db.Project{ID: uuid.NewString(), Name: req.Name, CreatedAt: now, UpdatedAt: now}
	if err := s.DB.Create(&item).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not create project")
		return
	}
	writeJSON(w, 201, item)
}

func (s *Server) getProject(w http.ResponseWriter, r *http.Request) {
	var item db.Project
	if err := s.DB.First(&item, "id = ?", chiURL(r, "id")).Error; err != nil {
		writeError(w, 404, "not_found", "Project not found")
		return
	}
	writeJSON(w, 200, item)
}

func (s *Server) updateProject(w http.ResponseWriter, r *http.Request) {
	var req struct{ Name string }
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if req.Name == "" {
		writeError(w, 400, "validation_failed", "Project name is required")
		return
	}
	if err := s.DB.Model(&db.Project{}).Where("id = ?", chiURL(r, "id")).Updates(map[string]any{"name": req.Name, "updated_at": time.Now().UTC()}).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not update project")
		return
	}
	s.getProject(w, r)
}

func (s *Server) deleteProject(w http.ResponseWriter, r *http.Request) {
	s.DB.Delete(&db.Project{}, "id = ?", chiURL(r, "id"))
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) listDeployments(w http.ResponseWriter, r *http.Request) {
	var items []db.Deployment
	s.DB.Order("created_at desc").Find(&items)
	writeJSON(w, 200, items)
}

func (s *Server) createDeployment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectID          string `json:"project_id"`
		Name               string `json:"name"`
		Kind               string `json:"kind"`
		ConvexURL          string `json:"convex_url"`
		ConvexAdminKey     string `json:"convex_admin_key"`
		IncludeFileStorage bool   `json:"include_file_storage"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if req.ProjectID == "" || req.Name == "" {
		writeError(w, 400, "validation_failed", "project_id and name are required")
		return
	}
	if req.Kind == "" {
		req.Kind = "self_hosted"
	}
	if !validDeploymentKind(req.Kind) {
		writeError(w, 400, "validation_failed", "kind must be self_hosted or convex_cloud")
		return
	}
	if !s.projectExists(req.ProjectID) {
		writeError(w, 404, "not_found", "Project not found")
		return
	}
	if req.Kind == "self_hosted" && req.ConvexAdminKey == "" {
		writeError(w, 400, "validation_failed", "convex_admin_key is required for self-hosted deployments")
		return
	}
	convexURL, err := netpolicy.ValidateConvexURL(req.ConvexURL, s.Cfg)
	if err != nil {
		writeError(w, 400, "validation_failed", err.Error())
		return
	}
	var credentialRef *string
	if req.ConvexAdminKey != "" {
		id, err := s.Secrets.Store(req.Name+" convex admin key", "convex_admin_key", req.ConvexAdminKey)
		if err != nil {
			writeError(w, 500, "internal_error", "Could not store credential")
			return
		}
		credentialRef = &id
	}
	now := time.Now().UTC()
	item := db.Deployment{ID: uuid.NewString(), ProjectID: req.ProjectID, Name: req.Name, Kind: req.Kind, ConvexURL: strPtr(convexURL), CredentialRef: credentialRef, IncludeFileStorage: req.IncludeFileStorage, CreatedAt: now, UpdatedAt: now}
	if err := s.DB.Create(&item).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not create deployment")
		return
	}
	writeJSON(w, 201, deploymentDTO(item))
}

func (s *Server) getDeployment(w http.ResponseWriter, r *http.Request) {
	var item db.Deployment
	if err := s.DB.First(&item, "id = ?", chiURL(r, "id")).Error; err != nil {
		writeError(w, 404, "not_found", "Deployment not found")
		return
	}
	writeJSON(w, 200, deploymentDTO(item))
}

func (s *Server) updateDeployment(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProjectID          *string `json:"project_id"`
		Name               *string `json:"name"`
		Kind               *string `json:"kind"`
		ConvexURL          *string `json:"convex_url"`
		ConvexAdminKey     *string `json:"convex_admin_key"`
		IncludeFileStorage *bool   `json:"include_file_storage"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	var existing db.Deployment
	if err := s.DB.First(&existing, "id = ?", chiURL(r, "id")).Error; err != nil {
		writeError(w, 404, "not_found", "Deployment not found")
		return
	}
	updates := map[string]any{"updated_at": time.Now().UTC()}
	if req.ProjectID != nil {
		if *req.ProjectID == "" {
			writeError(w, 400, "validation_failed", "project_id is required")
			return
		}
		if !s.projectExists(*req.ProjectID) {
			writeError(w, 404, "not_found", "Project not found")
			return
		}
		updates["project_id"] = *req.ProjectID
	}
	if req.Name != nil {
		if *req.Name == "" {
			writeError(w, 400, "validation_failed", "name is required")
			return
		}
		updates["name"] = *req.Name
	}
	if req.Kind != nil {
		if !validDeploymentKind(*req.Kind) {
			writeError(w, 400, "validation_failed", "kind must be self_hosted or convex_cloud")
			return
		}
		updates["kind"] = *req.Kind
	}
	if req.ConvexURL != nil {
		convexURL, err := netpolicy.ValidateConvexURL(*req.ConvexURL, s.Cfg)
		if err != nil {
			writeError(w, 400, "validation_failed", err.Error())
			return
		}
		updates["convex_url"] = strPtr(convexURL)
	}
	if req.IncludeFileStorage != nil {
		updates["include_file_storage"] = *req.IncludeFileStorage
	}
	if req.ConvexAdminKey != nil && *req.ConvexAdminKey != "" {
		name := "deployment convex admin key"
		if req.Name != nil && *req.Name != "" {
			name = *req.Name + " convex admin key"
		}
		id, err := s.Secrets.Store(name, "convex_admin_key", *req.ConvexAdminKey)
		if err != nil {
			writeError(w, 500, "internal_error", "Could not store credential")
			return
		}
		updates["credential_ref"] = id
	}
	nextKind := existing.Kind
	if req.Kind != nil {
		nextKind = *req.Kind
	}
	hasCredential := existing.CredentialRef != nil
	if _, ok := updates["credential_ref"]; ok {
		hasCredential = true
	}
	if nextKind == "self_hosted" && !hasCredential {
		writeError(w, 400, "validation_failed", "convex_admin_key is required for self-hosted deployments")
		return
	}
	if err := s.DB.Model(&db.Deployment{}).Where("id = ?", chiURL(r, "id")).Updates(updates).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not update deployment")
		return
	}
	s.getDeployment(w, r)
}

func (s *Server) deleteDeployment(w http.ResponseWriter, r *http.Request) {
	s.DB.Delete(&db.Deployment{}, "id = ?", chiURL(r, "id"))
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func deploymentDTO(d db.Deployment) map[string]any {
	return map[string]any{"id": d.ID, "project_id": d.ProjectID, "name": d.Name, "kind": d.Kind, "convex_url": d.ConvexURL, "include_file_storage": d.IncludeFileStorage, "created_at": d.CreatedAt, "updated_at": d.UpdatedAt}
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (s *Server) projectExists(id string) bool {
	var count int64
	if err := s.DB.Model(&db.Project{}).Where("id = ?", id).Count(&count).Error; err != nil {
		return false
	}
	return count > 0
}

func validDeploymentKind(kind string) bool {
	return kind == "self_hosted" || kind == "convex_cloud"
}
