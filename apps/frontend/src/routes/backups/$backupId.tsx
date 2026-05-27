import { createFileRoute } from "@tanstack/react-router";
import { Download, Square } from "lucide-react";
import { useState } from "react";
import { AppShell } from "../../components/AppShell";
import { BackupStatusTimeline } from "../../components/BackupStatusTimeline";
import { Button } from "../../components/ui/Button";
import { ErrorNotice } from "../../components/ui/ErrorNotice";
import { Skeleton } from "../../components/ui/Skeleton";
import { StatusBadge } from "../../components/ui/StatusBadge";
import { api } from "../../lib/api/endpoints";
import { isApiError } from "../../lib/api/errors";
import type { ArtifactType } from "../../lib/api/types";
import { compactId, formatDate, titleCase } from "../../lib/format";
import { canDownloadArtifacts, canRunBackups } from "../../lib/permissions";
import { queryErrorMessage } from "../../lib/query/errors";
import {
	useBackupLogsQuery,
	useBackupQuery,
	useMeQuery,
} from "../../lib/query/hooks";
import { useCancelBackupMutation } from "../../lib/query/mutations";
import { isTerminalStatus } from "../../lib/status";

export const Route = createFileRoute("/backups/$backupId")({
	component: BackupDetailRoute,
});

const artifacts: Array<[ArtifactType, string]> = [
	["backup_zip", "Backup zip"],
	["manifest_json", "Manifest JSON"],
	["logs_txt", "Logs text"],
];

function BackupDetailRoute() {
	const { backupId } = Route.useParams();
	const backupQuery = useBackupQuery(backupId);
	const meQuery = useMeQuery();
	const logsQuery = useBackupLogsQuery(backupId);
	const cancelBackup = useCancelBackupMutation();
	const [artifactMessage, setArtifactMessage] = useState("");
	const job = backupQuery.data;
	const canCancel = canRunBackups(meQuery.data);
	const canDownload = canDownloadArtifacts(meQuery.data);
	const logs = logsQuery.data ?? [];
	const loading = backupQuery.isLoading || logsQuery.isLoading;
	const error = queryErrorMessage(backupQuery.error || logsQuery.error);

	async function download(artifactType: ArtifactType) {
		if (!canDownload) {
			return;
		}
		try {
			const response = await api.downloadUrl(backupId, artifactType);
			window.open(response.url, "_blank", "noopener,noreferrer");
			setArtifactMessage(
				`Download URL expires at ${formatDate(response.expires_at)}`,
			);
		} catch (nextError) {
			if (isApiError(nextError) && nextError.status === 404) {
				setArtifactMessage("Artifact not available yet");
				return;
			}
			setArtifactMessage(
				nextError instanceof Error
					? nextError.message
					: "Could not create download URL",
			);
		}
	}

	return (
		<AppShell>
			<ErrorNotice message={error} />
			{loading || !job ? (
				<Skeleton lines={6} />
			) : (
				<>
					<div className="page-head">
						<div>
							<p className="eyebrow">Backup job</p>
							<h2>{compactId(job.ID)}</h2>
							<StatusBadge status={job.Status} />
						</div>
						{!isTerminalStatus(job.Status) ? (
							<Button
								variant="danger"
								icon={<Square size={16} />}
								disabled={!canCancel}
								title={
									canCancel
										? "Cancel backup"
										: "Your role cannot cancel backups"
								}
								onClick={async () => {
									if (canCancel) {
										await cancelBackup.mutateAsync(job.ID);
									}
								}}
							>
								Cancel
							</Button>
						) : null}
					</div>
					<section className="panel">
						<BackupStatusTimeline job={job} />
					</section>
					<section className="panel">
						<div className="metadata-grid">
							<span>
								<strong>Source</strong>
								{titleCase(job.Source)}
							</span>
							<span>
								<strong>Attempts</strong>
								{job.Attempt}/{job.MaxAttempts}
							</span>
							<span>
								<strong>Deployment</strong>
								{compactId(job.DeploymentID)}
							</span>
							<span>
								<strong>Container</strong>
								{compactId(job.DockerContainerID)}
							</span>
							<span>
								<strong>Created</strong>
								{formatDate(job.CreatedAt)}
							</span>
							<span>
								<strong>Updated</strong>
								{formatDate(job.UpdatedAt)}
							</span>
						</div>
						{job.ErrorMessage ? (
							<div className="notice notice-error">{job.ErrorMessage}</div>
						) : null}
					</section>
					<section className="panel">
						<div className="panel-head">
							<h3>Execution log</h3>
						</div>
						{logs.length > 0 ? (
							<ol className="log-list">
								{logs.map((log) => (
									<li className="log-line" key={log.ID}>
										<time className="log-time" dateTime={log.CreatedAt}>
											{formatDate(log.CreatedAt)}
										</time>
										<span className={`log-level ${logLevelClass(log.Level)}`}>
											{log.Level}
										</span>
										<pre className="log-message">{log.Message}</pre>
									</li>
								))}
							</ol>
						) : (
							<p className="subtle">No execution logs yet.</p>
						)}
					</section>
					<section className="panel">
						<div className="panel-head">
							<h3>Artifacts</h3>
						</div>
						<div className="actions">
							{artifacts.map(([type, label]) => (
								<Button
									key={type}
									icon={<Download size={16} />}
									disabled={!canDownload}
									title={
										canDownload
											? `Download ${label}`
											: "Your role cannot download artifacts"
									}
									onClick={() => download(type)}
								>
									{label}
								</Button>
							))}
						</div>
						{artifactMessage ? (
							<p className="subtle">{artifactMessage}</p>
						) : null}
					</section>
				</>
			)}
		</AppShell>
	);
}

function logLevelClass(level: string) {
	const normalized = level.toLowerCase();
	if (
		normalized === "error" ||
		normalized === "warn" ||
		normalized === "debug"
	) {
		return `log-level-${normalized}`;
	}
	return "log-level-info";
}
