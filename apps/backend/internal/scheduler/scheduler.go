package scheduler

import (
	"context"
	"fmt"
	"time"

	"backup-forge-orchestrator/internal/config"
	"backup-forge-orchestrator/internal/db"
	"backup-forge-orchestrator/internal/events"
	"backup-forge-orchestrator/internal/jobs"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

type Scheduler struct {
	DB     *gorm.DB
	Cfg    config.Config
	Jobs   jobs.Service
	Events *events.Broker
}

func (s Scheduler) Run(ctx context.Context) {
	if !s.Cfg.SchedulerEnabled {
		return
	}
	t := time.NewTicker(s.Cfg.SchedulerTick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_ = s.Tick(ctx)
		}
	}
}

func (s Scheduler) Tick(ctx context.Context) error {
	var policies []db.BackupPolicy
	now := time.Now().UTC()
	if err := s.DB.Where("enabled = ? AND next_run_at <= ?", true, now).Find(&policies).Error; err != nil {
		return err
	}
	for _, p := range policies {
		ok, err := s.Jobs.HasCapacity(p.DeploymentID, p.MaxConcurrent)
		if err != nil {
			continue
		}
		next := nextRun(p.CronExpr, p.Timezone, now)
		if !ok {
			s.DB.Create(&db.AuditLog{ID: uuid.NewString(), ActorType: "system", Action: "backup_job.skipped_concurrency", TargetType: "backup_policy", TargetID: &p.ID, CreatedAt: now})
			s.DB.Model(&p).Updates(map[string]any{"next_run_at": next, "updated_at": now})
			s.Events.Publish("backup_job.skipped_concurrency", map[string]any{"policy_id": p.ID, "deployment_id": p.DeploymentID})
			continue
		}
		job := db.BackupJob{ID: uuid.NewString(), DeploymentID: p.DeploymentID, PolicyID: &p.ID, Source: "scheduled", Status: db.JobQueued, Attempt: 1, MaxAttempts: 3, CreatedAt: now, UpdatedAt: now}
		if err := s.DB.Create(&job).Error; err == nil {
			s.DB.Model(&p).Updates(map[string]any{"last_run_at": now, "next_run_at": next, "updated_at": now})
			s.DB.Create(&db.AuditLog{ID: uuid.NewString(), ActorType: "system", Action: "backup_job.scheduled", TargetType: "backup_policy", TargetID: &p.ID, CreatedAt: now})
			s.Events.Publish("backup_job.created", job)
			s.Jobs.RecordLog(job.ID, "info", fmt.Sprintf("Scheduled backup requested by policy %s", p.ID))
			if err := s.Jobs.Launch(ctx, job.ID); err != nil {
				message := err.Error()
				failedAt := time.Now().UTC()
				_ = s.DB.Model(&job).Updates(map[string]any{
					"status":        db.JobFailed,
					"error_message": &message,
					"finished_at":   failedAt,
					"updated_at":    failedAt,
				}).Error
				job.Status = db.JobFailed
				job.ErrorMessage = &message
				job.FinishedAt = &failedAt
				s.Jobs.RecordLog(job.ID, "error", "Scheduled backup launch failed: "+message)
				s.Events.Publish("backup_job.failed", job)
			}
		}
	}
	return nil
}

func nextRun(expr, timezone string, from time.Time) time.Time {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	schedule, err := cron.ParseStandard(expr)
	if err != nil {
		return from.Add(time.Hour)
	}
	return schedule.Next(from.In(loc)).UTC()
}
