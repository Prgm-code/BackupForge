import { createFileRoute, Link } from "@tanstack/react-router";
import { Play, Plus, Server } from "lucide-react";
import { useMemo } from "react";
import dashboardLogoUrl from "../assets/logo.png";
import { AppShell } from "../components/AppShell";
import { BackupJobsTable } from "../components/BackupJobsTable";
import { Button } from "../components/ui/Button";
import { ErrorNotice } from "../components/ui/ErrorNotice";
import { Skeleton } from "../components/ui/Skeleton";
import type { BackupJob } from "../lib/api/types";
import { formatDate } from "../lib/format";
import {
	canDownloadArtifacts,
	canRunBackups,
	canWriteResources,
} from "../lib/permissions";
import { queryErrorMessage } from "../lib/query/errors";
import {
	useBackupsByDeploymentQueries,
	useDeploymentsQuery,
	useMeQuery,
	useProjectsQuery,
} from "../lib/query/hooks";
import { useCreateBackupMutation } from "../lib/query/mutations";
import { activeStatuses } from "../lib/status";

export const Route = createFileRoute("/dashboard")({
	component: DashboardRoute,
});

function DashboardRoute() {
	const projectsQuery = useProjectsQuery();
	const meQuery = useMeQuery();
	const deploymentsQuery = useDeploymentsQuery();
	const backupQueries = useBackupsByDeploymentQueries(
		deploymentsQuery.data?.map((deployment) => deployment.id) ?? [],
	);
	const createBackup = useCreateBackupMutation();
	const projects = projectsQuery.data ?? [];
	const deployments = deploymentsQuery.data ?? [];
	const canWrite = canWriteResources(meQuery.data);
	const canRun = canRunBackups(meQuery.data);
	const canDownload = canDownloadArtifacts(meQuery.data);
	const jobs = useMemo(
		() =>
			backupQueries
				.flatMap((query) => query.data ?? ([] as BackupJob[]))
				.toSorted((a, b) => b.CreatedAt.localeCompare(a.CreatedAt)),
		[backupQueries],
	);
	const loading =
		projectsQuery.isLoading ||
		deploymentsQuery.isLoading ||
		backupQueries.some((query) => query.isLoading);
	const error = firstError(
		projectsQuery.error,
		deploymentsQuery.error,
		...backupQueries.map((query) => query.error),
	);
	const activeJobs =
		jobs.filter((job) => activeStatuses.includes(job.Status)).length ?? 0;
	const failedJobs = jobs.filter((job) => job.Status === "failed").length ?? 0;

	async function runFirstBackup() {
		if (!canRun) {
			return;
		}
		const id = deployments[0]?.id;
		if (id) {
			await createBackup.mutateAsync(id);
		}
	}

	return (
		<AppShell>
			<div className="page-head">
				<div className="dashboard-heading">
					<img
						src={dashboardLogoUrl}
						alt=""
						className="dashboard-icon"
						aria-hidden="true"
					/>
					<div>
						<p className="eyebrow">Overview</p>
						<h2>Dashboard</h2>
					</div>
				</div>
				<div className="actions">
					{canWrite ? (
						<>
							<Link to="/projects" className="btn btn-secondary">
								<Plus size={16} />
								Create project
							</Link>
							<Link to="/deployments" className="btn btn-secondary">
								<Server size={16} />
								Create deployment
							</Link>
						</>
					) : null}
					<Button
						variant="primary"
						icon={<Play size={16} />}
						onClick={runFirstBackup}
						disabled={!deployments.length || createBackup.isPending || !canRun}
						title={canRun ? "Run backup" : "Your role cannot run backups"}
					>
						Run backup
					</Button>
				</div>
			</div>
			<ErrorNotice message={error} />
			{loading ? (
				<Skeleton lines={4} />
			) : (
				<>
					<section className="stats-grid">
						<Metric label="Projects" value={projects.length} />
						<Metric label="Deployments" value={deployments.length} />
						<Metric label="Active jobs" value={activeJobs} />
						<Metric label="Failed recent jobs" value={failedJobs} />
					</section>
					<section className="panel">
						<div className="panel-head">
							<h3>Latest backups</h3>
						</div>
						<div className="latest-grid">
							{deployments.map((deployment) => {
								const latest = jobs.find(
									(job) => job.DeploymentID === deployment.id,
								);
								return (
									<div className="compact-row" key={deployment.id}>
										<strong>{deployment.name}</strong>
										<span>
											{latest
												? `${latest.Status} at ${formatDate(latest.CreatedAt)}`
												: "No backups yet"}
										</span>
									</div>
								);
							})}
						</div>
					</section>
					<section className="panel">
						<div className="panel-head">
							<h3>Recent jobs</h3>
						</div>
						<BackupJobsTable
							jobs={jobs.slice(0, 12)}
							deployments={deployments}
							canDownload={canDownload}
						/>
					</section>
				</>
			)}
		</AppShell>
	);
}

function firstError(...errors: unknown[]) {
	const error = errors.find(Boolean);
	return error ? queryErrorMessage(error) : "";
}

function Metric({ label, value }: { label: string; value: number }) {
	return (
		<div className="metric">
			<span>{label}</span>
			<strong>{value}</strong>
		</div>
	);
}
