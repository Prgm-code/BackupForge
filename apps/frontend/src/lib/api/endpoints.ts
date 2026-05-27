import { apiFetch } from "./client";
import type {
	ArtifactType,
	BackupJob,
	BackupPolicy,
	BackupWithArtifacts,
	CreateDeploymentRequest,
	CreatePolicyRequest,
	Deployment,
	DownloadUrlResponse,
	JobLog,
	LoginRequest,
	Project,
	ProjectPayload,
	Session,
	SetupAdminRequest,
	SetupStatus,
	StatusResponse,
	UpdateDeploymentRequest,
	UpdatePolicyRequest,
	User,
} from "./types";

const enc = encodeURIComponent;

type DeploymentResponse =
	| Deployment
	| {
			ID: string;
			ProjectID: string;
			Name: string;
			Kind: Deployment["kind"];
			ConvexURL: string | null;
			IncludeFileStorage: boolean;
			CreatedAt: string;
			UpdatedAt: string;
	  };

export const api = {
	setupStatus: () => apiFetch<SetupStatus>("/api/setup/status"),
	setupAdmin: (body: SetupAdminRequest) =>
		apiFetch<User>("/api/setup/admin", { method: "POST", body }),
	login: (body: LoginRequest) =>
		apiFetch<User>("/api/auth/login", { method: "POST", body }),
	logout: () =>
		apiFetch<StatusResponse>("/api/auth/logout", { method: "POST" }),
	me: () => apiFetch<User>("/api/auth/me"),
	sessions: () => apiFetch<Session[]>("/api/auth/sessions"),
	revokeSession: (id: string) =>
		apiFetch<StatusResponse>(`/api/auth/sessions/${enc(id)}`, {
			method: "DELETE",
		}),
	projects: () => apiFetch<Project[]>("/api/projects"),
	createProject: (body: ProjectPayload) =>
		apiFetch<Project>("/api/projects", { method: "POST", body }),
	updateProject: (id: string, body: ProjectPayload) =>
		apiFetch<Project>(`/api/projects/${enc(id)}`, { method: "PATCH", body }),
	deleteProject: (id: string) =>
		apiFetch<StatusResponse>(`/api/projects/${enc(id)}`, { method: "DELETE" }),
	deployments: async () =>
		(await apiFetch<DeploymentResponse[]>("/api/deployments")).map(
			normalizeDeployment,
		),
	createDeployment: (body: CreateDeploymentRequest) =>
		apiFetch<Deployment>("/api/deployments", { method: "POST", body }),
	deployment: (id: string) =>
		apiFetch<Deployment>(`/api/deployments/${enc(id)}`),
	updateDeployment: (id: string, body: UpdateDeploymentRequest) =>
		apiFetch<Deployment>(`/api/deployments/${enc(id)}`, {
			method: "PATCH",
			body,
		}),
	deleteDeployment: (id: string) =>
		apiFetch<StatusResponse>(`/api/deployments/${enc(id)}`, {
			method: "DELETE",
		}),
	policies: (deploymentId: string) =>
		apiFetch<BackupPolicy[]>(`/api/deployments/${enc(deploymentId)}/policies`),
	createPolicy: (deploymentId: string, body: CreatePolicyRequest) =>
		apiFetch<BackupPolicy>(`/api/deployments/${enc(deploymentId)}/policies`, {
			method: "POST",
			body,
		}),
	updatePolicy: (id: string, body: UpdatePolicyRequest) =>
		apiFetch<BackupPolicy>(`/api/policies/${enc(id)}`, {
			method: "PATCH",
			body,
		}),
	deletePolicy: (id: string) =>
		apiFetch<StatusResponse>(`/api/policies/${enc(id)}`, { method: "DELETE" }),
	enablePolicy: (id: string) =>
		apiFetch<BackupPolicy>(`/api/policies/${enc(id)}/enable`, {
			method: "POST",
		}),
	disablePolicy: (id: string) =>
		apiFetch<BackupPolicy>(`/api/policies/${enc(id)}/disable`, {
			method: "POST",
		}),
	policyRuns: (id: string) =>
		apiFetch<BackupWithArtifacts[]>(`/api/policies/${enc(id)}/runs`),
	backups: (deploymentId: string) =>
		apiFetch<BackupWithArtifacts[]>(
			`/api/deployments/${enc(deploymentId)}/backups`,
		),
	createBackup: (deploymentId: string) =>
		apiFetch<BackupJob>(`/api/deployments/${enc(deploymentId)}/backups`, {
			method: "POST",
		}),
	backup: (id: string) =>
		apiFetch<BackupWithArtifacts>(`/api/backups/${enc(id)}`),
	backupLogs: (id: string) =>
		apiFetch<JobLog[]>(`/api/backups/${enc(id)}/logs`),
	cancelBackup: (id: string) =>
		apiFetch<BackupJob>(`/api/backups/${enc(id)}/cancel`, { method: "POST" }),
	downloadUrl: (id: string, artifactType: ArtifactType) =>
		apiFetch<DownloadUrlResponse>(
			`/api/backups/${enc(id)}/download-url?artifact_type=${enc(artifactType)}`,
		),
};

function normalizeDeployment(item: DeploymentResponse): Deployment {
	if ("id" in item) {
		return item;
	}
	return {
		id: item.ID,
		project_id: item.ProjectID,
		name: item.Name,
		kind: item.Kind,
		convex_url: item.ConvexURL,
		include_file_storage: item.IncludeFileStorage,
		created_at: item.CreatedAt,
		updated_at: item.UpdatedAt,
	};
}
