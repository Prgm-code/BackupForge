import { Edit, History, Play, Square, Trash } from "lucide-react";
import type { BackupJobStatus, BackupPolicy } from "../lib/api/types";
import { formatDate } from "../lib/format";
import { EmptyState } from "./ui/EmptyState";
import { IconButton } from "./ui/IconButton";
import { StatusBadge } from "./ui/StatusBadge";
import { Table } from "./ui/Table";

export function PoliciesTable({
	policies,
	onEdit,
	onDelete,
	onEnable,
	onDisable,
	onViewRuns,
	runStats = {},
	canWrite = true,
}: {
	policies: BackupPolicy[];
	onEdit: (policy: BackupPolicy) => void;
	onDelete: (policy: BackupPolicy) => void;
	onEnable: (policy: BackupPolicy) => void;
	onDisable: (policy: BackupPolicy) => void;
	onViewRuns?: (policy: BackupPolicy) => void;
	runStats?: Record<
		string,
		{ count: number; lastStatus?: BackupJobStatus; lastRunAt?: string | null }
	>;
	canWrite?: boolean;
}) {
	if (policies.length === 0) {
		return (
			<EmptyState
				title="No policies"
				message="Create a schedule for recurring backups."
			/>
		);
	}
	return (
		<Table>
			<thead>
				<tr>
					<th>Status</th>
					<th>Cron</th>
					<th>Timezone</th>
					<th>Retention</th>
					<th>Executed</th>
					<th>Next run</th>
					<th>Actions</th>
				</tr>
			</thead>
			<tbody>
				{policies.map((policy) => (
					<tr key={policy.ID}>
						<td>
							<StatusBadge status={policy.Enabled ? "enabled" : "disabled"} />
						</td>
						<td className="mono">{policy.CronExpr}</td>
						<td>{policy.Timezone}</td>
						<td>{policy.RetentionCount}</td>
						<td>
							<div className="table-cell-stack">
								<strong>{runStats[policy.ID]?.count ?? 0}</strong>
								{runStats[policy.ID]?.lastStatus ? (
									<span className="table-subtle">
										Last {runStats[policy.ID]?.lastStatus}
									</span>
								) : (
									<span className="table-subtle">No runs yet</span>
								)}
							</div>
						</td>
						<td>{formatDate(policy.NextRunAt)}</td>
						<td>
							<div className="row-actions">
								{onViewRuns ? (
									<IconButton
										label="View cron runs"
										icon={<History size={15} />}
										onClick={() => onViewRuns(policy)}
									/>
								) : null}
								{canWrite ? (
									<>
										{policy.Enabled ? (
											<IconButton
												label="Disable policy"
												icon={<Square size={15} />}
												onClick={() => onDisable(policy)}
											/>
										) : (
											<IconButton
												label="Enable policy"
												icon={<Play size={15} />}
												onClick={() => onEnable(policy)}
											/>
										)}
										<IconButton
											label="Edit policy"
											icon={<Edit size={15} />}
											onClick={() => onEdit(policy)}
										/>
										<IconButton
											label="Delete policy"
											icon={<Trash size={15} />}
											variant="danger"
											onClick={() => onDelete(policy)}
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
