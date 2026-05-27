import { createFileRoute, Link, useNavigate } from "@tanstack/react-router";
import { Play, Plus, Server } from "lucide-react";
import { useMemo, useState } from "react";
import { AppShell } from "../components/AppShell";
import { BackupJobsTable } from "../components/BackupJobsTable";
import { Button } from "../components/ui/Button";
import { ErrorNotice } from "../components/ui/ErrorNotice";
import { SelectInput } from "../components/ui/SelectInput";
import { Skeleton } from "../components/ui/Skeleton";
import type { BackupJob } from "../lib/api/types";
import { formatDate, projectId, projectName } from "../lib/format";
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
	validateSearch: (search: Record<string, unknown>) => ({
		deploymentId:
			typeof search.deploymentId === "string" ? search.deploymentId : "",
	}),
	component: DashboardRoute,
});

function DashboardRoute() {
	const navigate = useNavigate({ from: "/dashboard" });
	const { deploymentId } = Route.useSearch();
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
	const [mutationError, setMutationError] = useState("");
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
		mutationError,
		projectsQuery.error,
		deploymentsQuery.error,
		...backupQueries.map((query) => query.error),
	);
	const activeJobs =
		jobs.filter((job) => activeStatuses.includes(job.Status)).length ?? 0;
	const failedJobs = jobs.filter((job) => job.Status === "failed").length ?? 0;
	const selectedDeployment =
		deployments.find((deployment) => deployment.id === deploymentId) ??
		deployments[0] ??
		null;
	const selectedDeploymentId = selectedDeployment?.id ?? "";

	function projectLabel(id: string) {
		const project = projects.find((item) => projectId(item) === id);
		return project ? projectName(project) : id;
	}

	async function runSelectedBackup() {
		if (!canRun || !selectedDeploymentId) {
			return;
		}
		try {
			setMutationError("");
			await createBackup.mutateAsync(selectedDeploymentId);
		} catch (nextError) {
			setMutationError(
				queryErrorMessage(nextError) || "Could not start backup runner",
			);
		}
	}

	return (
		<AppShell>
			<div className="page-head">
				<div className="dashboard-heading">
					<img
						src="/brand/logo.png"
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
					<label
						className="backup-run-control"
						htmlFor="dashboard-backup-deployment"
					>
						<span>Deployment</span>
						<SelectInput
							id="dashboard-backup-deployment"
							aria-label="Backup deployment"
							value={selectedDeploymentId}
							onChange={(event) =>
								navigate({
									search: { deploymentId: event.currentTarget.value },
								})
							}
							disabled={!deployments.length || !canRun}
						>
							{deployments.length === 0 ? (
								<option value="">No deployments</option>
							) : null}
							{deployments.map((deployment) => (
								<option key={deployment.id} value={deployment.id}>
									{deployment.name} / {projectLabel(deployment.project_id)}
								</option>
							))}
						</SelectInput>
					</label>
					<Button
						variant="primary"
						icon={<Play size={16} />}
						onClick={runSelectedBackup}
						disabled={
							!selectedDeploymentId || createBackup.isPending || !canRun
						}
						title={
							canRun && selectedDeployment
								? `Run backup for ${selectedDeployment.name}`
								: "Your role cannot run backups"
						}
					>
						{createBackup.isPending ? "Starting..." : "Run backup"}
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
