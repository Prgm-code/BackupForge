import { createFileRoute } from "@tanstack/react-router";
import { Edit, Plus, Trash } from "lucide-react";
import { useState } from "react";
import { AppShell } from "../components/AppShell";
import { ProjectForm } from "../components/ProjectForm";
import { Button } from "../components/ui/Button";
import { ConfirmDialog } from "../components/ui/ConfirmDialog";
import { EmptyState } from "../components/ui/EmptyState";
import { ErrorNotice } from "../components/ui/ErrorNotice";
import { IconButton } from "../components/ui/IconButton";
import { Skeleton } from "../components/ui/Skeleton";
import { Table } from "../components/ui/Table";
import type { Project } from "../lib/api/types";
import { formatDate } from "../lib/format";
import { canWriteResources } from "../lib/permissions";
import { queryErrorMessage } from "../lib/query/errors";
import {
	useDeploymentsQuery,
	useMeQuery,
	useProjectsQuery,
} from "../lib/query/hooks";
import {
	useCreateProjectMutation,
	useDeleteProjectMutation,
	useUpdateProjectMutation,
} from "../lib/query/mutations";

export const Route = createFileRoute("/projects")({ component: ProjectsRoute });

function ProjectsRoute() {
	const projectsQuery = useProjectsQuery();
	const meQuery = useMeQuery();
	const deploymentsQuery = useDeploymentsQuery();
	const createProject = useCreateProjectMutation();
	const updateProject = useUpdateProjectMutation();
	const deleteProject = useDeleteProjectMutation();
	const [editing, setEditing] = useState<Project | null>(null);
	const [deleting, setDeleting] = useState<Project | null>(null);
	const [showForm, setShowForm] = useState(false);
	const [mutationError, setMutationError] = useState("");
	const projects = projectsQuery.data ?? [];
	const deployments = deploymentsQuery.data ?? [];
	const canWrite = canWriteResources(meQuery.data);
	const loading = projectsQuery.isLoading || deploymentsQuery.isLoading;
	const error =
		mutationError ||
		queryErrorMessage(projectsQuery.error || deploymentsQuery.error);

	async function save(payload: { Name: string }) {
		try {
			setMutationError("");
			if (editing) {
				await updateProject.mutateAsync({ id: editing.ID, payload });
			} else {
				await createProject.mutateAsync(payload);
			}
			setEditing(null);
			setShowForm(false);
		} catch (nextError) {
			setMutationError(
				queryErrorMessage(nextError) || "Could not save project",
			);
		}
	}

	return (
		<AppShell>
			<div className="page-head">
				<div>
					<p className="eyebrow">Inventory</p>
					<h2>Projects</h2>
				</div>
				{canWrite ? (
					<Button
						icon={<Plus size={16} />}
						variant="primary"
						onClick={() => setShowForm(true)}
					>
						New project
					</Button>
				) : null}
			</div>
			<ErrorNotice message={error} />
			{canWrite && (showForm || editing) ? (
				<section className="panel">
					<ProjectForm
						project={editing}
						onSubmit={save}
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
				) : projects.length === 0 ? (
					<EmptyState title="No projects" />
				) : (
					<Table>
						<thead>
							<tr>
								<th>Name</th>
								<th>Deployments</th>
								<th>Created</th>
								<th>Updated</th>
								{canWrite ? <th>Actions</th> : null}
							</tr>
						</thead>
						<tbody>
							{projects.map((project) => (
								<tr key={project.ID}>
									<td>{project.Name}</td>
									<td>
										{
											deployments.filter(
												(deployment) => deployment.project_id === project.ID,
											).length
										}
									</td>
									<td>{formatDate(project.CreatedAt)}</td>
									<td>{formatDate(project.UpdatedAt)}</td>
									{canWrite ? (
										<td>
											<div className="row-actions">
												<IconButton
													label="Edit project"
													icon={<Edit size={15} />}
													onClick={() => setEditing(project)}
												/>
												<IconButton
													label="Delete project"
													icon={<Trash size={15} />}
													variant="danger"
													onClick={() => setDeleting(project)}
												/>
											</div>
										</td>
									) : null}
								</tr>
							))}
						</tbody>
					</Table>
				)}
			</section>
			<ConfirmDialog
				open={Boolean(deleting)}
				title="Delete project"
				message="This will delete the project and related deployments."
				onCancel={() => setDeleting(null)}
				onConfirm={async () => {
					if (deleting) {
						await deleteProject.mutateAsync(deleting.ID);
						setDeleting(null);
					}
				}}
			/>
		</AppShell>
	);
}
