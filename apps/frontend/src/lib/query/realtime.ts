import type { QueryClient } from "@tanstack/react-query";
import type {
	BackupArtifact,
	BackupJobStatus,
	BackupWithArtifacts,
	JobLog,
} from "../api/types";
import type { BackupForgeEvent } from "../events";
import {
	insertLog,
	patchJob,
	patchJobInList,
	upsertArtifactInJob,
	upsertArtifactInJobList,
	upsertJob,
} from "./cache";
import { queryKeys } from "./keys";

const jobEventTypes = new Set([
	"backup_job.created",
	"backup_job.updated",
	"backup_job.started",
	"backup_job.uploading",
	"backup_job.verifying",
	"backup_job.completed",
	"backup_job.failed",
	"backup_job.cancelled",
	"backup_job.expired",
]);

export function applyRealtimeEventToQueryCache(
	queryClient: QueryClient,
	event: BackupForgeEvent,
) {
	if (jobEventTypes.has(event.type)) {
		const job = asBackupJob(event.payload);
		if (!job) {
			return;
		}
		queryClient.setQueryData(queryKeys.backups.detail(job.ID), job);
		queryClient.setQueryData(
			queryKeys.deployments.backups(job.DeploymentID),
			(current) => upsertJob(current, job),
		);
		if (job.PolicyID) {
			queryClient.setQueryData(
				queryKeys.policies.runs(job.PolicyID),
				(current) => upsertJob(current, job),
			);
		}
		if (event.type === "backup_job.completed") {
			void queryClient.invalidateQueries({
				queryKey: queryKeys.deployments.backups(job.DeploymentID),
			});
			if (job.PolicyID) {
				void queryClient.invalidateQueries({
					queryKey: queryKeys.policies.runs(job.PolicyID),
				});
			}
			void queryClient.invalidateQueries({
				queryKey: queryKeys.backups.detail(job.ID),
			});
		}
		return;
	}

	if (event.type === "backup_job.progress") {
		const progress = asProgressPayload(event.payload);
		if (!progress) {
			return;
		}
		const patch: Partial<BackupWithArtifacts> = {};
		if (progress.status) {
			patch.Status = progress.status;
		}
		if (progress.updatedAt) {
			patch.UpdatedAt = progress.updatedAt;
		}
		if (Object.keys(patch).length === 0) {
			return;
		}
		const cached = queryClient.getQueryData<BackupWithArtifacts>(
			queryKeys.backups.detail(progress.jobId),
		);
		queryClient.setQueryData(
			queryKeys.backups.detail(progress.jobId),
			(current) => patchJob(current, patch),
		);
		if (cached?.DeploymentID) {
			queryClient.setQueryData(
				queryKeys.deployments.backups(cached.DeploymentID),
				(current) => patchJobInList(current, progress.jobId, patch),
			);
		}
		return;
	}

	if (event.type === "backup_job.log") {
		const log = asJobLog(event.payload);
		if (!log) {
			return;
		}
		queryClient.setQueryData(queryKeys.backups.logs(log.JobID), (current) =>
			insertLog(current, log),
		);
		return;
	}

	if (event.type === "artifact.created") {
		const artifact = asBackupArtifact(event.payload);
		if (!artifact) {
			return;
		}
		queryClient.setQueryData(
			queryKeys.backups.detail(artifact.JobID),
			(current) => upsertArtifactInJob(current, artifact),
		);
		for (const query of queryClient.getQueryCache().findAll({
			predicate: (query) => isDeploymentBackupsQueryKey(query.queryKey),
		})) {
			queryClient.setQueryData(query.queryKey, (current) =>
				upsertArtifactInJobList(current, artifact),
			);
		}
	}
}

function asBackupJob(payload: unknown): BackupWithArtifacts | null {
	if (!isRecord(payload)) {
		return null;
	}
	return typeof payload.ID === "string" &&
		typeof payload.DeploymentID === "string" &&
		typeof payload.Status === "string"
		? (payload as BackupJob)
		: null;
}

function asBackupArtifact(payload: unknown): BackupArtifact | null {
	if (!isRecord(payload)) {
		return null;
	}
	return typeof payload.ID === "string" &&
		typeof payload.JobID === "string" &&
		typeof payload.ArtifactType === "string"
		? (payload as BackupArtifact)
		: null;
}

function asJobLog(payload: unknown): JobLog | null {
	if (!isRecord(payload)) {
		return null;
	}
	return typeof payload.ID === "string" &&
		typeof payload.JobID === "string" &&
		typeof payload.Message === "string"
		? (payload as JobLog)
		: null;
}

function asProgressPayload(payload: unknown) {
	if (!isRecord(payload)) {
		return null;
	}
	const jobId = readString(payload, "job_id", "JobID", "jobId");
	if (!jobId) {
		return null;
	}
	const status = readString(payload, "status", "Status") as
		| BackupJobStatus
		| undefined;
	const updatedAt = readString(payload, "updated_at", "UpdatedAt");
	return { jobId, status, updatedAt };
}

function readString(record: Record<string, unknown>, ...keys: string[]) {
	for (const key of keys) {
		const value = record[key];
		if (typeof value === "string" && value.trim()) {
			return value;
		}
	}
	return undefined;
}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === "object" && value !== null;
}

function isDeploymentBackupsQueryKey(
	queryKey: readonly unknown[],
): queryKey is readonly ["deployments", string, "backups"] {
	return (
		queryKey.length === 3 &&
		queryKey[0] === "deployments" &&
		typeof queryKey[1] === "string" &&
		queryKey[2] === "backups"
	);
}
