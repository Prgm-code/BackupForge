// @vitest-environment jsdom
import { QueryClient } from "@tanstack/query-core";
import { describe, expect, it } from "vitest";
import type {
	BackupArtifact,
	BackupWithArtifacts,
	JobLog,
} from "../lib/api/types";
import { queryKeys } from "../lib/query/keys";
import { applyRealtimeEventToQueryCache } from "../lib/query/realtime";

const job: BackupWithArtifacts = {
	ID: "job-1",
	DeploymentID: "deployment-1",
	PolicyID: null,
	Source: "manual",
	Status: "queued",
	Attempt: 1,
	MaxAttempts: 3,
	DockerContainerID: null,
	ErrorMessage: null,
	StartedAt: null,
	FinishedAt: null,
	CreatedAt: "2026-01-01T00:00:00Z",
	UpdatedAt: "2026-01-01T00:00:00Z",
};

const artifact: BackupArtifact = {
	ID: "artifact-1",
	JobID: job.ID,
	ArtifactType: "backup_zip",
	Provider: "s3",
	Endpoint: null,
	Bucket: "convex-backups",
	ObjectKey: "deployments/deployment-1/job-1/backup.zip",
	SizeBytes: 2048,
	SHA256: "a".repeat(64),
	ContentType: "application/zip",
	CreatedAt: "2026-01-01T00:00:03Z",
};

describe("applyRealtimeEventToQueryCache", () => {
	it("upserts backup jobs into detail and deployment caches", () => {
		const queryClient = new QueryClient();
		applyRealtimeEventToQueryCache(queryClient, {
			type: "backup_job.created",
			payload: job,
		});
		expect(queryClient.getQueryData(queryKeys.backups.detail(job.ID))).toEqual(
			job,
		);
		expect(
			queryClient.getQueryData(queryKeys.deployments.backups(job.DeploymentID)),
		).toEqual([job]);

		const updated = { ...job, Status: "completed" as const };
		applyRealtimeEventToQueryCache(queryClient, {
			type: "backup_job.updated",
			payload: updated,
		});
		expect(
			queryClient.getQueryData(queryKeys.deployments.backups(job.DeploymentID)),
		).toEqual([updated]);
	});

	it("adds logs without duplicating them", () => {
		const queryClient = new QueryClient();
		const log: JobLog = {
			ID: "log-1",
			JobID: job.ID,
			Level: "info",
			Message: "started",
			CreatedAt: "2026-01-01T00:00:01Z",
		};
		applyRealtimeEventToQueryCache(queryClient, {
			type: "backup_job.log",
			payload: log,
		});
		applyRealtimeEventToQueryCache(queryClient, {
			type: "backup_job.log",
			payload: log,
		});
		expect(queryClient.getQueryData(queryKeys.backups.logs(job.ID))).toEqual([
			log,
		]);
	});

	it("patches progress only when a job is already cached", () => {
		const queryClient = new QueryClient();
		queryClient.setQueryData(queryKeys.backups.detail(job.ID), job);
		queryClient.setQueryData(queryKeys.deployments.backups(job.DeploymentID), [
			job,
		]);
		applyRealtimeEventToQueryCache(queryClient, {
			type: "backup_job.progress",
			payload: { job_id: job.ID, status: "uploading" },
		});
		expect(
			queryClient.getQueryData<BackupWithArtifacts>(
				queryKeys.backups.detail(job.ID),
			)?.Status,
		).toBe("uploading");
		expect(
			queryClient.getQueryData<BackupWithArtifacts[]>(
				queryKeys.deployments.backups(job.DeploymentID),
			)?.[0]?.Status,
		).toBe("uploading");
	});

	it("applies artifact events to backup detail and deployment backup caches", () => {
		const queryClient = new QueryClient();
		queryClient.setQueryData(queryKeys.backups.detail(job.ID), job);
		queryClient.setQueryData(queryKeys.deployments.backups(job.DeploymentID), [
			job,
		]);
		applyRealtimeEventToQueryCache(queryClient, {
			type: "artifact.created",
			payload: artifact,
		});
		expect(
			queryClient.getQueryData<BackupWithArtifacts>(
				queryKeys.backups.detail(job.ID),
			)?.Artifacts,
		).toEqual([artifact]);
		expect(
			queryClient.getQueryData<BackupWithArtifacts[]>(
				queryKeys.deployments.backups(job.DeploymentID),
			)?.[0]?.Artifacts,
		).toEqual([artifact]);
	});

	it("preserves cached artifacts when a later completed job event omits them", () => {
		const queryClient = new QueryClient();
		queryClient.setQueryData(queryKeys.deployments.backups(job.DeploymentID), [
			{ ...job, Artifacts: [artifact] },
		]);
		applyRealtimeEventToQueryCache(queryClient, {
			type: "backup_job.completed",
			payload: { ...job, Status: "completed" },
		});
		expect(
			queryClient.getQueryData<BackupWithArtifacts[]>(
				queryKeys.deployments.backups(job.DeploymentID),
			)?.[0]?.Artifacts,
		).toEqual([artifact]);
	});
});
