package jobs

import (
	"errors"
	"time"

	"backup-forge-orchestrator/internal/auth"
	"backup-forge-orchestrator/internal/db"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func CreateRunnerToken(gdb *gorm.DB, jobID string, ttl time.Duration) (string, error) {
	token, hash, err := auth.NewToken()
	if err != nil {
		return "", err
	}
	rt := db.RunnerToken{
		ID:        uuid.NewString(),
		JobID:     jobID,
		TokenHash: hash,
		ExpiresAt: time.Now().UTC().Add(ttl),
		CreatedAt: time.Now().UTC(),
	}
	return token, gdb.Create(&rt).Error
}

func ValidateRunnerToken(gdb *gorm.DB, jobID, token string) (db.RunnerToken, error) {
	var rt db.RunnerToken
	err := gdb.Where("job_id = ? AND token_hash = ? AND used_at IS NULL AND revoked_at IS NULL AND expires_at > ?", jobID, auth.TokenHash(token), time.Now().UTC()).First(&rt).Error
	if err != nil {
		return db.RunnerToken{}, errors.New("invalid runner token")
	}
	return rt, nil
}

func RevokeRunnerTokensForJob(gdb *gorm.DB, jobID string, now time.Time) error {
	return gdb.Model(&db.RunnerToken{}).
		Where("job_id = ? AND revoked_at IS NULL", jobID).
		Update("revoked_at", now).Error
}
