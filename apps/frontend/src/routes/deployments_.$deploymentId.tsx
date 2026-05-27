import { createFileRoute } from "@tanstack/react-router";
import { Play } from "lucide-react";
import { useMemo, useState } from "react";
import { AppShell } from "../components/AppShell";
import { BackupJobsTable } from "../components/BackupJobsTable";
import { Button } from "../components/ui/Button";
import { ErrorNotice } from "../components/ui/ErrorNotice";
import { Skeleton } from "../components/ui/Skeleton";
import { StatusBadge } from "../components/ui/StatusBadge";
import type { BackupJob } from "../lib/api/types";
import { compactId, formatDate } from "../lib/format";
import { canDownloadArtifacts, canRunBackups } from "../lib/permissions";
import { queryErrorMessage } from "../lib/query/errors";
import {
	useBackupsQuery,
	useDeploymentQuery,
	useMeQuery,
} from "../lib/query/hooks";
import { useCreateBackupMutation } from "../lib/query/mutations";
import { activeStatuses } from "../lib/status";
import { useBackupForgeUiStore } from "../lib/store/uiStore";

export const Route = createFileRoute("/deployments_/$deploymentId")({
	component: DeploymentDetailRoute,
});

function DeploymentDetailRoute() {
	const { deploymentId } = Route.useParams();
	const realtimeConnected = useBackupForgeUiStore(
		(state) => state.realtime.connected,
	);
	const [runError, setRunError] = useState("");
	const [startingBackup, setStartingBackup] = useState(false);
	const deploymentQuery = useDeploymentQuery(deploymentId);
	const meQuery = useMeQuery();
	const backupsQuery = useBackupsQuery(deploymentId, {
		refetchInterval: realtimeConnected ? false : 5000,
	});
	const createBackup = useCreateBackupMutation();
	const deployment = deploymentQuery.data;
	const canRun = canRunBackups(meQuery.data);
	const canDownload = canDownloadArtifacts(meQuery.data);
	const jobs = backupsQuery.data ?? [];
	const latestJob = jobs[0] ?? null;
	const activeJob = useMemo(
		() => jobs.find((job) => activeStatuses.includes(job.Status)) ?? null,
		[jobs],
	);
	const runnerJob = activeJob ?? latestJob;
	const runnerMessage = runError || runnerFeedbackMessage(runnerJob);
	const runnerTone = runError
		? "error"
		: runnerJob?.Status === "completed"
			? "success"
			: runnerJob?.Status === "failed"
				? "error"
				: "info";
	const loading = deploymentQuery.isLoading || backupsQuery.isLoading;
	const error = queryErrorMessage(deploymentQuery.error || backupsQuery.error);

	async function runBackup() {
		if (!canRun) {
			return;
		}
		setStartingBackup(true);
		setRunError("");
		try {
			await createBackup.mutateAsync(deploymentId);
		} catch (nextError) {
			setRunError(
				queryErrorMessage(nextError) || "Could not start backup runner",
			);
		} finally {
			setStartingBackup(false);
		}
	}

	return (
		<AppShell>
			<ErrorNotice message={error} />
			{loading || !deployment ? (
				<Skeleton lines={5} />
			) : (
				<>
					<div className="page-head">
						<div>
							<p className="eyebrow">Deployment</p>
							<h2>{deployment.name}</h2>
							<p className="subtle">
								{deployment.convex_url ?? "Convex URL not set"} · Created{" "}
								{formatDate(deployment.created_at)}
							</p>
						</div>
						<Button
							variant="primary"
							icon={<Play size={16} />}
							onClick={runBackup}
							disabled={startingBackup || !canRun}
							title={canRun ? "Run backup" : "Your role cannot run backups"}
						>
							{startingBackup ? "Starting..." : "Run backup"}
						</Button>
					</div>
					<section className="panel">
						<div className="panel-head">
							<div>
								<h3>Runner feedback</h3>
								<p className="subtle">
									Manual backups create a job, start the Docker runner, then
									update status through REST and live events.
								</p>
							</div>
						</div>
						{runnerMessage ? (
							<div className={`notice notice-${runnerTone}`}>
								{runnerMessage}
							</div>
						) : null}
						{activeJob ? (
							<BackupJobSummary job={activeJob} label="Active backup" />
						) : latestJob ? (
							<BackupJobSummary job={latestJob} label="Latest backup" />
						) : (
							<p className="subtle">
								No backup has been started for this deployment yet.
							</p>
						)}
					</section>
					<section className="panel">
						<div className="panel-head">
							<div>
								<h3>Backup history</h3>
								<p className="subtle">
									All backups for this deployment, including manual runs and
									scheduled jobs.
								</p>
							</div>
						</div>
						<BackupJobsTable
							jobs={jobs}
							deployments={[deployment]}
							canDownload={canDownload}
						/>
					</section>
				</>
			)}
		</AppShell>
	);
}

function BackupJobSummary({ job, label }: { job: BackupJob; label: string }) {
	return (
		<div className="job-summary">
			<div>
				<p className="eyebrow">{label}</p>
				<strong>{compactId(job.ID)}</strong>
			</div>
			<StatusBadge status={job.Status} />
			<span>
				Attempt {job.Attempt}/{job.MaxAttempts}
			</span>
			<span>Updated {formatDate(job.UpdatedAt)}</span>
			<span>Container {compactId(job.DockerContainerID)}</span>
			<a href={`/backups/${job.ID}`}>View details</a>
			{job.ErrorMessage ? (
				<div className="notice notice-error">{job.ErrorMessage}</div>
			) : null}
		</div>
	);
}

function runnerFeedbackMessage(job: BackupJob | null) {
	if (!job) {
		return "";
	}
	const id = compactId(job.ID);
	switch (job.Status) {
		case "queued":
		case "claimed":
		case "preparing":
		case "exporting":
		case "uploading":
		case "verifying":
			return `Backup ${id} is ${job.Status}.`;
		case "completed":
			return `Backup ${id} completed successfully.`;
		case "failed":
			return job.ErrorMessage
				? `Backup ${id} failed: ${job.ErrorMessage}`
				: `Backup ${id} failed.`;
		case "cancelled":
			return `Backup ${id} was cancelled.`;
		case "expired":
			return `Backup ${id} expired.`;
		default:
			return `Backup ${id} is ${job.Status}.`;
	}
}
