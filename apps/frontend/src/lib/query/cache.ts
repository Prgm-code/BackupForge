import type { BackupArtifact, BackupWithArtifacts, JobLog } from "../api/types";

export function upsertJob(
	current: BackupWithArtifacts[] | undefined,
	job: BackupWithArtifacts,
) {
	const next = [...(current ?? [])];
	const index = next.findIndex((item) => item.ID === job.ID);
	if (index >= 0) {
		next[index] = mergeJob(next[index], job);
	} else {
		next.unshift(job);
	}
	return sortJobs(next);
}

export function patchJob(
	current: BackupWithArtifacts | undefined,
	patch: Partial<BackupWithArtifacts>,
) {
	if (!current) {
		return current;
	}
	return { ...current, ...patch };
}

export function patchJobInList(
	current: BackupWithArtifacts[] | undefined,
	jobId: string,
	patch: Partial<BackupWithArtifacts>,
) {
	if (!current) {
		return current;
	}
	let changed = false;
	const next = current.map((job) => {
		if (job.ID !== jobId) {
			return job;
		}
		changed = true;
		return { ...job, ...patch };
	});
	return changed ? sortJobs(next) : current;
}

export function upsertArtifactInJob(
	current: BackupWithArtifacts | undefined,
	artifact: BackupArtifact,
) {
	if (!current || current.ID !== artifact.JobID) {
		return current;
	}
	return {
		...current,
		Artifacts: upsertArtifact(current.Artifacts, artifact),
	};
}

export function upsertArtifactInJobList(
	current: BackupWithArtifacts[] | undefined,
	artifact: BackupArtifact,
) {
	if (!current) {
		return current;
	}
	let changed = false;
	const next = current.map((job) => {
		if (job.ID !== artifact.JobID) {
			return job;
		}
		changed = true;
		return {
			...job,
			Artifacts: upsertArtifact(job.Artifacts, artifact),
		};
	});
	return changed ? sortJobs(next) : current;
}

export function insertLog(current: JobLog[] | undefined, log: JobLog) {
	const next = [...(current ?? [])];
	if (next.some((item) => item.ID === log.ID)) {
		return next;
	}
	next.push(log);
	next.sort((a, b) => a.CreatedAt.localeCompare(b.CreatedAt));
	return next;
}

function mergeJob(
	current: BackupWithArtifacts | undefined,
	next: BackupWithArtifacts,
) {
	if (!current) {
		return next;
	}
	const nextArtifacts = next.Artifacts;
	if (nextArtifacts && nextArtifacts.length > 0) {
		return next;
	}
	return {
		...next,
		Artifacts: current.Artifacts,
	};
}

function upsertArtifact(
	current: BackupArtifact[] | undefined,
	artifact: BackupArtifact,
) {
	const next = [...(current ?? [])];
	const index = next.findIndex((item) => item.ID === artifact.ID);
	if (index >= 0) {
		next[index] = artifact;
	} else {
		next.push(artifact);
	}
	next.sort((a, b) => a.CreatedAt.localeCompare(b.CreatedAt));
	return next;
}

function sortJobs(jobs: BackupWithArtifacts[]) {
	return jobs.toSorted((a, b) => b.CreatedAt.localeCompare(a.CreatedAt));
}
