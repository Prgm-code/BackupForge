package api

import (
	"net/http"
	"time"

	"backup-forge-orchestrator/internal/db"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
)

func (s *Server) listPolicies(w http.ResponseWriter, r *http.Request) {
	var items []db.BackupPolicy
	s.DB.Where("deployment_id = ?", chiURL(r, "id")).Order("created_at desc").Find(&items)
	writeJSON(w, 200, items)
}

func (s *Server) createPolicy(w http.ResponseWriter, r *http.Request) {
	deploymentID := chiURL(r, "id")
	var deployment db.Deployment
	if err := s.DB.Select("id").First(&deployment, "id = ?", deploymentID).Error; err != nil {
		writeError(w, 404, "not_found", "Deployment not found")
		return
	}
	var req struct {
		CronExpr       string `json:"cron_expr"`
		Timezone       string `json:"timezone"`
		RetentionCount int    `json:"retention_count"`
		RetentionDays  *int   `json:"retention_days"`
		MaxConcurrent  int    `json:"max_concurrent"`
		Enabled        *bool  `json:"enabled"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	if req.CronExpr == "" {
		writeError(w, 400, "validation_failed", "cron_expr is required")
		return
	}
	next, err := nextRun(req.CronExpr, req.Timezone, time.Now().UTC())
	if err != nil {
		writeError(w, 400, "validation_failed", "Invalid cron expression or timezone")
		return
	}
	if req.RetentionCount == 0 {
		req.RetentionCount = 7
	}
	if req.MaxConcurrent == 0 {
		req.MaxConcurrent = 1
	}
	if req.RetentionCount < 0 || req.MaxConcurrent < 1 {
		writeError(w, 400, "validation_failed", "retention_count and max_concurrent must be positive")
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	now := time.Now().UTC()
	item := db.BackupPolicy{ID: uuid.NewString(), DeploymentID: deploymentID, Enabled: enabled, CronExpr: req.CronExpr, Timezone: defaultString(req.Timezone, "UTC"), RetentionCount: req.RetentionCount, RetentionDays: req.RetentionDays, MaxConcurrent: req.MaxConcurrent, NextRunAt: next, CreatedAt: now, UpdatedAt: now}
	if err := s.DB.Create(&item).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not create policy")
		return
	}
	writeJSON(w, 201, item)
}

func (s *Server) getPolicy(w http.ResponseWriter, r *http.Request) {
	var item db.BackupPolicy
	if err := s.DB.First(&item, "id = ?", chiURL(r, "id")).Error; err != nil {
		writeError(w, 404, "not_found", "Policy not found")
		return
	}
	writeJSON(w, 200, item)
}

func (s *Server) updatePolicy(w http.ResponseWriter, r *http.Request) {
	var item db.BackupPolicy
	if err := s.DB.First(&item, "id = ?", chiURL(r, "id")).Error; err != nil {
		writeError(w, 404, "not_found", "Policy not found")
		return
	}
	var req struct {
		CronExpr       *string `json:"cron_expr"`
		Timezone       *string `json:"timezone"`
		RetentionCount *int    `json:"retention_count"`
		RetentionDays  *int    `json:"retention_days"`
		MaxConcurrent  *int    `json:"max_concurrent"`
		Enabled        *bool   `json:"enabled"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeDecodeJSONError(w, err)
		return
	}
	cronExpr, tz := item.CronExpr, item.Timezone
	if req.CronExpr != nil {
		cronExpr = *req.CronExpr
	}
	if req.Timezone != nil {
		tz = *req.Timezone
	}
	next, err := nextRun(cronExpr, tz, time.Now().UTC())
	if err != nil {
		writeError(w, 400, "validation_failed", "Invalid cron expression or timezone")
		return
	}
	updates := map[string]any{"cron_expr": cronExpr, "timezone": tz, "next_run_at": next, "updated_at": time.Now().UTC()}
	if req.RetentionCount != nil {
		if *req.RetentionCount < 0 {
			writeError(w, 400, "validation_failed", "retention_count must be positive")
			return
		}
		updates["retention_count"] = *req.RetentionCount
	}
	if req.RetentionDays != nil {
		updates["retention_days"] = *req.RetentionDays
	}
	if req.MaxConcurrent != nil {
		if *req.MaxConcurrent < 1 {
			writeError(w, 400, "validation_failed", "max_concurrent must be positive")
			return
		}
		updates["max_concurrent"] = *req.MaxConcurrent
	}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
	}
	s.DB.Model(&item).Updates(updates)
	s.getPolicy(w, r)
}

func (s *Server) deletePolicy(w http.ResponseWriter, r *http.Request) {
	s.DB.Delete(&db.BackupPolicy{}, "id = ?", chiURL(r, "id"))
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

func (s *Server) enablePolicy(w http.ResponseWriter, r *http.Request) {
	var item db.BackupPolicy
	if err := s.DB.First(&item, "id = ?", chiURL(r, "id")).Error; err != nil {
		writeError(w, 404, "not_found", "Policy not found")
		return
	}
	next, err := nextRun(item.CronExpr, item.Timezone, time.Now().UTC())
	if err != nil {
		writeError(w, 400, "validation_failed", "Invalid cron expression or timezone")
		return
	}
	s.DB.Model(&item).Updates(map[string]any{"enabled": true, "next_run_at": next, "updated_at": time.Now().UTC()})
	s.getPolicy(w, r)
}

func (s *Server) disablePolicy(w http.ResponseWriter, r *http.Request) {
	s.DB.Model(&db.BackupPolicy{}).Where("id = ?", chiURL(r, "id")).Updates(map[string]any{"enabled": false, "updated_at": time.Now().UTC()})
	s.getPolicy(w, r)
}

func (s *Server) listPolicyRuns(w http.ResponseWriter, r *http.Request) {
	policyID := chiURL(r, "id")
	var policy db.BackupPolicy
	if err := s.DB.Select("id").First(&policy, "id = ?", policyID).Error; err != nil {
		writeError(w, 404, "not_found", "Policy not found")
		return
	}
	var items []db.BackupJob
	if err := s.DB.Where("policy_id = ?", policyID).Order("created_at desc").Find(&items).Error; err != nil {
		writeError(w, 500, "internal_error", "Could not load policy runs")
		return
	}
	writeJSON(w, 200, backupsWithArtifacts(s, items))
}

func nextRun(expr, timezone string, from time.Time) (time.Time, error) {
	loc, err := time.LoadLocation(defaultString(timezone, "UTC"))
	if err != nil {
		return time.Time{}, err
	}
	schedule, err := cron.ParseStandard(expr)
	if err != nil {
		return time.Time{}, err
	}
	return schedule.Next(from.In(loc)).UTC(), nil
}

func defaultString(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
