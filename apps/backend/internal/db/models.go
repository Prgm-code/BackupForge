package db

import "time"

const (
	RoleAdmin    = "admin"
	RoleOperator = "operator"
	RoleViewer   = "viewer"

	JobQueued    = "queued"
	JobClaimed   = "claimed"
	JobPreparing = "preparing"
	JobExporting = "exporting"
	JobUploading = "uploading"
	JobVerifying = "verifying"
	JobCompleted = "completed"
	JobFailed    = "failed"
	JobCancelled = "cancelled"
	JobExpired   = "expired"

	ArtifactBackupZip    = "backup_zip"
	ArtifactManifestJSON = "manifest_json"
	ArtifactLogsTxt      = "logs_txt"
)

type User struct {
	ID           string `gorm:"primaryKey"`
	Email        string `gorm:"uniqueIndex;not null"`
	Name         *string
	PasswordHash *string
	Role         string `gorm:"not null;default:admin"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DisabledAt   *time.Time `gorm:"index"`
}

type Session struct {
	ID         string `gorm:"primaryKey"`
	UserID     string `gorm:"index;not null"`
	TokenHash  string `gorm:"uniqueIndex;not null"`
	UserAgent  string
	IPAddress  string
	ExpiresAt  time.Time `gorm:"index;not null"`
	CreatedAt  time.Time
	LastSeenAt *time.Time
	RevokedAt  *time.Time `gorm:"index"`
	User       User
}

type Project struct {
	ID        string `gorm:"primaryKey"`
	Name      string `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Deployment struct {
	ID                 string `gorm:"primaryKey"`
	ProjectID          string `gorm:"index;not null"`
	Name               string `gorm:"not null"`
	Kind               string `gorm:"not null"`
	ConvexURL          *string
	CredentialRef      *string
	IncludeFileStorage bool `gorm:"not null;default:false"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
	Project            Project
}

type Secret struct {
	ID         string `gorm:"primaryKey"`
	Name       string `gorm:"not null"`
	Kind       string `gorm:"not null"`
	Ciphertext []byte `gorm:"not null"`
	Nonce      []byte `gorm:"not null"`
	KeyVersion int    `gorm:"not null;default:1"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type BackupPolicy struct {
	ID             string `gorm:"primaryKey"`
	DeploymentID   string `gorm:"index;not null"`
	Enabled        bool   `gorm:"index;not null;default:true"`
	CronExpr       string `gorm:"not null"`
	Timezone       string `gorm:"not null;default:UTC"`
	RetentionCount int    `gorm:"not null;default:7"`
	RetentionDays  *int
	MaxConcurrent  int       `gorm:"not null;default:1"`
	NextRunAt      time.Time `gorm:"index;not null"`
	LastRunAt      *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Deployment     Deployment
}

type BackupJob struct {
	ID                string  `gorm:"primaryKey"`
	DeploymentID      string  `gorm:"index;not null"`
	PolicyID          *string `gorm:"index"`
	Source            string  `gorm:"not null;default:manual"`
	Status            string  `gorm:"index;not null"`
	Attempt           int     `gorm:"not null;default:1"`
	MaxAttempts       int     `gorm:"not null;default:3"`
	DockerContainerID *string
	ErrorMessage      *string
	StartedAt         *time.Time
	FinishedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Deployment        Deployment
}

type RunnerToken struct {
	ID        string    `gorm:"primaryKey"`
	JobID     string    `gorm:"uniqueIndex;not null"`
	TokenHash string    `gorm:"uniqueIndex;not null"`
	ExpiresAt time.Time `gorm:"index;not null"`
	UsedAt    *time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

type BackupArtifact struct {
	ID           string `gorm:"primaryKey"`
	JobID        string `gorm:"index;not null"`
	ArtifactType string `gorm:"not null"`
	Provider     string `gorm:"not null"`
	Endpoint     *string
	Bucket       string `gorm:"not null"`
	ObjectKey    string `gorm:"not null"`
	SizeBytes    int64  `gorm:"not null"`
	SHA256       string `gorm:"not null"`
	ContentType  string `gorm:"not null;default:application/zip"`
	CreatedAt    time.Time
}

type JobLog struct {
	ID        string    `gorm:"primaryKey"`
	JobID     string    `gorm:"index;not null"`
	Level     string    `gorm:"not null;default:info"`
	Message   string    `gorm:"not null"`
	CreatedAt time.Time `gorm:"index;not null"`
}

type NotificationEvent struct {
	ID            string    `gorm:"primaryKey"`
	Type          string    `gorm:"not null"`
	Status        string    `gorm:"index;not null;default:pending"`
	Recipient     string    `gorm:"not null"`
	Subject       string    `gorm:"not null"`
	Body          string    `gorm:"not null"`
	Attempt       int       `gorm:"not null;default:0"`
	MaxAttempts   int       `gorm:"not null;default:5"`
	NextAttemptAt time.Time `gorm:"index;not null"`
	LastError     *string
	CreatedAt     time.Time
	SentAt        *time.Time
}

type AuditLog struct {
	ID           string `gorm:"primaryKey"`
	ActorType    string
	ActorUserID  *string
	Action       string `gorm:"not null"`
	TargetType   string `gorm:"not null"`
	TargetID     *string
	MetadataJSON *string
	CreatedAt    time.Time
}
