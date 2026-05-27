import { createFileRoute } from "@tanstack/react-router";
import { Plus } from "lucide-react";
import { useState } from "react";
import { AppShell } from "../components/AppShell";
import { DeploymentForm } from "../components/DeploymentForm";
import { DeploymentsTable } from "../components/DeploymentsTable";
import { Button } from "../components/ui/Button";
import { ConfirmDialog } from "../components/ui/ConfirmDialog";
import { ErrorNotice } from "../components/ui/ErrorNotice";
import { Skeleton } from "../components/ui/Skeleton";
import { api } from "../lib/api/endpoints";
import type { Deployment } from "../lib/api/types";
import { canRunBackups, canWriteResources } from "../lib/permissions";
import { queryErrorMessage } from "../lib/query/errors";
import {
	useDeploymentsQuery,
	useMeQuery,
	useProjectsQuery,
} from "../lib/query/hooks";
import {
	useCreateBackupMutation,
	useCreateDeploymentMutation,
	useDeleteDeploymentMutation,
	useUpdateDeploymentMutation,
} from "../lib/query/mutations";

export const Route = createFileRoute("/deployments")({
	component: DeploymentsRoute,
});

function DeploymentsRoute() {
	const projectsQuery = useProjectsQuery();
	const meQuery = useMeQuery();
	const deploymentsQuery = useDeploymentsQuery();
	const createDeployment = useCreateDeploymentMutation();
	const updateDeployment = useUpdateDeploymentMutation();
	const deleteDeployment = useDeleteDeploymentMutation();
	const createBackup = useCreateBackupMutation();
	const [editing, setEditing] = useState<Deployment | null>(null);
	const [deleting, setDeleting] = useState<Deployment | null>(null);
	const [showForm, setShowForm] = useState(false);
	const [mutationError, setMutationError] = useState("");
	const projects = projectsQuery.data ?? [];
	const deployments = deploymentsQuery.data ?? [];
	const canWrite = canWriteResources(meQuery.data);
	const canRun = canRunBackups(meQuery.data);
	const loading = projectsQuery.isLoading || deploymentsQuery.isLoading;
	const error =
		mutationError ||
		queryErrorMessage(projectsQuery.error || deploymentsQuery.error);

	async function save(payload: Parameters<typeof api.createDeployment>[0]) {
		try {
			setMutationError("");
			if (editing) {
				await updateDeployment.mutateAsync({
					id: editing.id,
					payload: {
						project_id: payload.project_id,
						name: payload.name,
						kind: payload.kind,
						convex_url: payload.convex_url ?? "",
						convex_admin_key: payload.convex_admin_key,
						include_file_storage: payload.include_file_storage,
					},
				});
			} else {
				await createDeployment.mutateAsync(payload);
			}
			setEditing(null);
			setShowForm(false);
		} catch (nextError) {
			setMutationError(
				queryErrorMessage(nextError) || "Could not save deployment",
			);
		}
	}

	async function createProject(
		payload: Parameters<typeof api.createProject>[0],
	) {
		try {
			const project = await api.createProject(payload);
			await Promise.all([projectsQuery.refetch(), deploymentsQuery.refetch()]);
			return project;
		} catch (nextError) {
			setMutationError(
				queryErrorMessage(nextError) || "Could not create project",
			);
			throw nextError;
		}
	}

	return (
		<AppShell>
			<div className="page-head">
				<div>
					<p className="eyebrow">Inventory</p>
					<h2>Deployments</h2>
				</div>
				{canWrite ? (
					<Button
						icon={<Plus size={16} />}
						variant="primary"
						onClick={() => setShowForm(true)}
					>
						New deployment
					</Button>
				) : null}
			</div>
			<ErrorNotice message={error} />
			{canWrite && (showForm || editing) ? (
				<section className="panel">
					<DeploymentForm
						projects={projects}
						deployment={editing}
						onSubmit={save}
						onCreateProject={createProject}
						onCancel={() => {
							setEditing(null);
							setShowForm(false);
						}}
					/>
				</section>
			) : null}
			<section className="panel">
				{loading ? (
					<Skeleton />
				) : (
					<DeploymentsTable
						deployments={deployments}
						projects={projects}
						onEdit={setEditing}
						onDelete={setDeleting}
						onRun={async (deployment) => {
							if (canRun) {
								await createBackup.mutateAsync(deployment.id);
							}
						}}
						canWrite={canWrite}
						canRun={canRun}
					/>
				)}
			</section>
			<ConfirmDialog
				open={Boolean(deleting)}
				title="Delete deployment"
				message="This will delete the deployment, policies, and backup jobs."
				onCancel={() => setDeleting(null)}
				onConfirm={async () => {
					if (deleting) {
						await deleteDeployment.mutateAsync(deleting.id);
						setDeleting(null);
					}
				}}
			/>
		</AppShell>
	);
}
