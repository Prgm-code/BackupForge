export type ApiErrorResponse = {
	error: {
		code: string;
		message: string;
	};
};

export type StatusResponse = {
	status: string;
};

export type SetupStatus = {
	needs_setup: boolean;
};

export type User = {
	id: string;
	email: string;
	name: string | null;
	role: Role;
	created_at?: string;
	updated_at?: string;
	disabled_at?: string | null;
};

export type Role = "admin" | "operator" | "viewer";

export type Session = {
	id: string;
	user_id: string;
	user?: User;
	user_agent: string;
	ip_address: string;
	expires_at: string;
	created_at: string;
	last_seen_at: string | null;
	revoked_at: string | null;
	current: boolean;
};

export type Project = {
	ID: string;
	Name: string;
	CreatedAt: string;
	UpdatedAt: string;
};

export type DeploymentKind = "self_hosted" | "convex_cloud";

export type Deployment = {
	id: string;
	project_id: string;
	name: string;
	kind: DeploymentKind;
	convex_url: string | null;
	include_file_storage: boolean;
	created_at: string;
	updated_at: string;
};

export type BackupPolicy = {
	ID: string;
	DeploymentID: string;
	Enabled: boolean;
	CronExpr: string;
	Timezone: string;
	RetentionCount: number;
	RetentionDays: number | null;
	MaxConcurrent: number;
	NextRunAt: string;
	LastRunAt: string | null;
	CreatedAt: string;
	UpdatedAt: string;
};

export type BackupJobStatus =
	| "queued"
	| "claimed"
	| "preparing"
	| "exporting"
	| "uploading"
	| "verifying"
	| "completed"
	| "failed"
	| "cancelled"
	| "expired";

export type BackupJob = {
	ID: string;
	DeploymentID: string;
	PolicyID: string | null;
	Source: "manual" | "scheduled" | string;
	Status: BackupJobStatus;
	Attempt: number;
	MaxAttempts: number;
	DockerContainerID: string | null;
	ErrorMessage: string | null;
	StartedAt: string | null;
	FinishedAt: string | null;
	CreatedAt: string;
	UpdatedAt: string;
};

export type BackupArtifact = {
	ID: string;
	JobID: string;
	ArtifactType: ArtifactType;
	Provider: string;
	Endpoint: string | null;
	Bucket: string;
	ObjectKey: string;
	SizeBytes: number;
	SHA256: string;
	ContentType: string;
	CreatedAt: string;
};

export type BackupWithArtifacts = BackupJob & {
	Artifacts?: BackupArtifact[];
};

export type JobLog = {
	ID: string;
	JobID: string;
	Level: "debug" | "info" | "warn" | "error" | string;
	Message: string;
	CreatedAt: string;
};

export type ArtifactType = "backup_zip" | "manifest_json" | "logs_txt";

export type DownloadUrlResponse = {
	url: string;
	expires_at: string;
};

export type SetupAdminRequest = {
	name?: string;
	email: string;
	password: string;
};

export type LoginRequest = {
	email: string;
	password: string;
};

export type ChangePasswordRequest = {
	current_password: string;
	new_password: string;
};

export type CreateUserRequest = {
	email: string;
	name?: string;
	password: string;
	role: Role;
};

export type UpdateUserRequest = {
	email?: string;
	name?: string;
	role?: Role;
};

export type ResetUserPasswordRequest = {
	password: string;
};

export type ProjectRequest = {
	Name: string;
};

export type ProjectPayload = {
	Name: string;
};

export type CreateDeploymentRequest = {
	project_id: string;
	name: string;
	kind?: DeploymentKind;
	convex_url?: string;
	convex_admin_key?: string;
	include_file_storage?: boolean;
};

export type UpdateDeploymentRequest = {
	project_id?: string;
	name?: string;
	kind?: DeploymentKind;
	convex_url?: string;
	convex_admin_key?: string;
	include_file_storage?: boolean;
};

export type CreatePolicyRequest = {
	cron_expr: string;
	timezone?: string;
	retention_count?: number;
	retention_days?: number | null;
	max_concurrent?: number;
	enabled?: boolean;
};

export type UpdatePolicyRequest = Partial<CreatePolicyRequest>;
