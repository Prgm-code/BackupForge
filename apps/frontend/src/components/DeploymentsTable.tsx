import { Link } from "@tanstack/react-router";
import { CalendarClock, Edit, Play, Trash } from "lucide-react";
import type { Deployment, Project } from "../lib/api/types";
import { formatDate, projectId, titleCase } from "../lib/format";
import { EmptyState } from "./ui/EmptyState";
import { IconButton } from "./ui/IconButton";
import { Table } from "./ui/Table";

export function DeploymentsTable({
	deployments,
	projects,
	onEdit,
	onDelete,
	onRun,
	canWrite = true,
	canRun = true,
}: {
	deployments: Deployment[];
	projects: Project[];
	onEdit: (deployment: Deployment) => void;
	onDelete: (deployment: Deployment) => void;
	onRun: (deployment: Deployment) => void;
	canWrite?: boolean;
	canRun?: boolean;
}) {
	if (deployments.length === 0) {
		return (
			<EmptyState
				title="No deployments"
				message="Register a Convex deployment to run backups."
			/>
		);
	}
	return (
		<Table>
			<thead>
				<tr>
					<th>Name</th>
					<th>Project</th>
					<th>Kind</th>
					<th>Convex URL</th>
					<th>Files</th>
					<th>Created</th>
					<th>Actions</th>
				</tr>
			</thead>
			<tbody>
				{deployments.map((deployment) => (
					<tr key={deployment.id}>
						<td>
							<Link
								to="/deployments/$deploymentId"
								params={{ deploymentId: deployment.id }}
								className="deployment-name-link"
							>
								{deployment.name}
							</Link>
						</td>
						<td>
							{projects.find(
								(project) => projectId(project) === deployment.project_id,
							)?.Name ?? deployment.project_id}
						</td>
						<td>{titleCase(deployment.kind)}</td>
						<td className="wrap-anywhere">
							{deployment.convex_url ?? "Not set"}
						</td>
						<td>{deployment.include_file_storage ? "Yes" : "No"}</td>
						<td>{formatDate(deployment.created_at)}</td>
						<td>
							<div className="row-actions">
								<IconButton
									label={canRun ? "Run backup" : "Your role cannot run backups"}
									icon={<Play size={15} />}
									disabled={!canRun}
									onClick={() => onRun(deployment)}
								/>
								{canWrite ? (
									<>
										<Link
											to="/deployments/$deploymentId/crons"
											params={{ deploymentId: deployment.id }}
											className="icon-btn btn-ghost"
											aria-label="Configure cron schedules"
											title="Configure cron schedules"
										>
											<CalendarClock size={15} />
										</Link>
										<IconButton
											label="Edit deployment"
											icon={<Edit size={15} />}
											onClick={() => onEdit(deployment)}
										/>
										<IconButton
											label="Delete deployment"
											icon={<Trash size={15} />}
											variant="danger"
											onClick={() => onDelete(deployment)}
										/>
									</>
								) : null}
							</div>
						</td>
					</tr>
				))}
			</tbody>
		</Table>
	);
}
