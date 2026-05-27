import { Link } from "@tanstack/react-router";
import { ChevronLeft, ChevronRight, Download } from "lucide-react";
import { useMemo, useState } from "react";
import { api } from "../lib/api/endpoints";
import type { BackupWithArtifacts, Deployment } from "../lib/api/types";
import {
	compactId,
	fileName,
	formatBytes,
	formatDate,
	titleCase,
} from "../lib/format";
import { EmptyState } from "./ui/EmptyState";
import { StatusBadge } from "./ui/StatusBadge";
import { Table } from "./ui/Table";

export function BackupJobsTable({
	jobs,
	deployments = [],
	pageSize = 10,
	canDownload = true,
}: {
	jobs: BackupWithArtifacts[];
	deployments?: Deployment[];
	pageSize?: number;
	canDownload?: boolean;
}) {
	const [page, setPage] = useState(1);
	const [downloadError, setDownloadError] = useState("");
	const totalPages = Math.max(1, Math.ceil(jobs.length / pageSize));
	const currentPage = Math.min(page, totalPages);
	const visibleJobs = useMemo(() => {
		const start = (currentPage - 1) * pageSize;
		return jobs.slice(start, start + pageSize);
	}, [currentPage, jobs, pageSize]);
	const startItem = jobs.length === 0 ? 0 : (currentPage - 1) * pageSize + 1;
	const endItem = Math.min(currentPage * pageSize, jobs.length);

	async function downloadBackup(jobId: string) {
		if (!canDownload) {
			return;
		}
		setDownloadError("");
		try {
			const response = await api.downloadUrl(jobId, "backup_zip");
			window.open(response.url, "_blank", "noopener,noreferrer");
		} catch (error) {
			setDownloadError(
				error instanceof Error
					? error.message
					: "Could not create download URL",
			);
		}
	}

	if (jobs.length === 0) {
		return (
			<EmptyState
				title="No backup jobs"
				message="Run a manual backup or enable a policy."
			/>
		);
	}
	return (
		<div className="table-stack">
			{downloadError ? (
				<div className="notice notice-error">{downloadError}</div>
			) : null}
			<Table>
				<thead>
					<tr>
						<th>Status</th>
						<th>Method</th>
						<th>File</th>
						<th>Size</th>
						<th>Deployment</th>
						<th>Created</th>
						<th>Finished</th>
						<th>Job</th>
					</tr>
				</thead>
				<tbody>
					{visibleJobs.map((job) => {
						const backupArtifact = job.Artifacts?.find(
							(artifact) => artifact.ArtifactType === "backup_zip",
						);
						const downloadableArtifact =
							job.Status === "completed" ? backupArtifact : undefined;
						return (
							<tr key={job.ID}>
								<td>
									<StatusBadge status={job.Status} />
								</td>
								<td>{executionMethod(job.Source)}</td>
								<td className="wrap-anywhere">
									{downloadableArtifact ? (
										<>
											<div className="file-cell-head">
												<strong>
													{fileName(downloadableArtifact.ObjectKey)}
												</strong>
												<button
													type="button"
													className="icon-btn btn-ghost"
													aria-label={`Download ${fileName(downloadableArtifact.ObjectKey)}`}
													title={
														canDownload
															? "Download backup zip"
															: "Your role cannot download artifacts"
													}
													disabled={!canDownload}
													onClick={() => downloadBackup(job.ID)}
												>
													<Download size={16} />
												</button>
											</div>
											<div className="table-subtle mono">
												{downloadableArtifact.Bucket}/
												{downloadableArtifact.ObjectKey}
											</div>
										</>
									) : (
										<span className="table-subtle">Pending artifact</span>
									)}
								</td>
								<td>{formatBytes(downloadableArtifact?.SizeBytes)}</td>
								<td>
									{deployments.find(
										(deployment) => deployment.id === job.DeploymentID,
									)?.name ?? (
										<span className="mono">{compactId(job.DeploymentID)}</span>
									)}
								</td>
								<td>{formatDate(job.CreatedAt)}</td>
								<td>{formatDate(job.FinishedAt)}</td>
								<td>
									<Link to="/backups/$backupId" params={{ backupId: job.ID }}>
										<span className="mono">{compactId(job.ID)}</span>
									</Link>
								</td>
							</tr>
						);
					})}
				</tbody>
			</Table>
			{jobs.length > pageSize ? (
				<div className="pagination-bar">
					<span>
						Showing {startItem}-{endItem} of {jobs.length}
					</span>
					<div className="pagination-actions">
						<button
							type="button"
							className="icon-btn btn-ghost"
							aria-label="Previous backup page"
							disabled={currentPage === 1}
							onClick={() => setPage((value) => Math.max(1, value - 1))}
						>
							<ChevronLeft size={16} />
						</button>
						<span className="pagination-page">
							Page {currentPage} / {totalPages}
						</span>
						<button
							type="button"
							className="icon-btn btn-ghost"
							aria-label="Next backup page"
							disabled={currentPage === totalPages}
							onClick={() =>
								setPage((value) => Math.min(totalPages, value + 1))
							}
						>
							<ChevronRight size={16} />
						</button>
					</div>
				</div>
			) : null}
		</div>
	);
}

function executionMethod(source: string) {
	if (source === "scheduled") {
		return "Cron";
	}
	if (source === "manual") {
		return "Manual";
	}
	return titleCase(source);
}
