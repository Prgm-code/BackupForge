import { createFileRoute, Link } from "@tanstack/react-router";
import { ArrowLeft, Plus } from "lucide-react";
import { useMemo, useState } from "react";
import { AppShell } from "../components/AppShell";
import { BackupJobsTable } from "../components/BackupJobsTable";
import { PoliciesTable } from "../components/PoliciesTable";
import { PolicyForm } from "../components/PolicyForm";
import { Button } from "../components/ui/Button";
import { ConfirmDialog } from "../components/ui/ConfirmDialog";
import { ErrorNotice } from "../components/ui/ErrorNotice";
import { Skeleton } from "../components/ui/Skeleton";
import type { api } from "../lib/api/endpoints";
import type { BackupJob, BackupPolicy } from "../lib/api/types";
import { formatDate } from "../lib/format";
import { canDownloadArtifacts, canWriteResources } from "../lib/permissions";
import { queryErrorMessage } from "../lib/query/errors";
import {
	useBackupsQuery,
	useDeploymentQuery,
	useMeQuery,
	usePoliciesQuery,
	usePolicyRunsQuery,
} from "../lib/query/hooks";
import {
	useCreatePolicyMutation,
	useDeletePolicyMutation,
	useDisablePolicyMutation,
	useEnablePolicyMutation,
	useUpdatePolicyMutation,
} from "../lib/query/mutations";
import { useBackupForgeUiStore } from "../lib/store/uiStore";

export const Route = createFileRoute("/deployments_/$deploymentId_/crons")({
	component: DeploymentCronsRoute,
});

function DeploymentCronsRoute() {
	const { deploymentId } = Route.useParams();
	const realtimeConnected = useBackupForgeUiStore(
		(state) => state.realtime.connected,
	);
	const [showPolicyForm, setShowPolicyForm] = useState(false);
	const [editingPolicy, setEditingPolicy] = useState<BackupPolicy | null>(null);
	const [deletingPolicy, setDeletingPolicy] = useState<BackupPolicy | null>(
		null,
	);
	const [selectedPolicyID, setSelectedPolicyID] = useState("");
	const [mutationError, setMutationError] = useState("");
	const deploymentQuery = useDeploymentQuery(deploymentId);
	const meQuery = useMeQuery();
	const policiesQuery = usePoliciesQuery(deploymentId);
	const backupsQuery = useBackupsQuery(deploymentId, {
		refetchInterval: realtimeConnected ? false : 5000,
	});
	const createPolicy = useCreatePolicyMutation(deploymentId);
	const updatePolicy = useUpdatePolicyMutation(deploymentId);
	const deletePolicy = useDeletePolicyMutation(deploymentId);
	const enablePolicy = useEnablePolicyMutation(deploymentId);
	const disablePolicy = useDisablePolicyMutation(deploymentId);
	const deployment = deploymentQuery.data;
	const canWrite = canWriteResources(meQuery.data);
	const canDownload = canDownloadArtifacts(meQuery.data);
	const policies = policiesQuery.data ?? [];
	const jobs = backupsQuery.data ?? [];
	const activePolicyID = selectedPolicyID || policies[0]?.ID || "";
	const selectedPolicy =
		policies.find((policy) => policy.ID === activePolicyID) ?? policies[0];
	const policyRunsQuery = usePolicyRunsQuery(activePolicyID);
	const policyRuns = policyRunsQuery.data ?? [];
	const runStats = useMemo(
		() =>
			policies.reduce<
				Record<
					string,
					{
						count: number;
						lastStatus?: BackupJob["Status"];
						lastRunAt?: string | null;
					}
				>
			>((acc, policy) => {
				const runs = jobs.filter((job) => job.PolicyID === policy.ID);
				acc[policy.ID] = {
					count: runs.length,
					lastStatus: runs[0]?.Status,
					lastRunAt: runs[0]?.CreatedAt ?? policy.LastRunAt,
				};
				return acc;
			}, {}),
		[policies, jobs],
	);
	const loading =
		deploymentQuery.isLoading ||
		policiesQuery.isLoading ||
		backupsQuery.isLoading;
	const error =
		mutationError ||
		queryErrorMessage(
			deploymentQuery.error || policiesQuery.error || backupsQuery.error,
		);

	async function savePolicy(payload: Parameters<typeof api.createPolicy>[1]) {
		try {
			setMutationError("");
			const policy = editingPolicy
				? await updatePolicy.mutateAsync({ id: editingPolicy.ID, payload })
				: await createPolicy.mutateAsync(payload);
			setSelectedPolicyID(policy.ID);
			setEditingPolicy(null);
			setShowPolicyForm(false);
		} catch (nextError) {
			setMutationError(
				queryErrorMessage(nextError) || "Could not save schedule",
			);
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
							<p className="eyebrow">Cron control</p>
							<h2>{deployment.name} schedules</h2>
							<p className="subtle">
								{deployment.convex_url ?? "Convex URL not set"} · Created{" "}
								{formatDate(deployment.created_at)}
							</p>
						</div>
						<div className="actions">
							<Link
								to="/deployments/$deploymentId"
								params={{ deploymentId }}
								className="btn btn-secondary"
							>
								<ArrowLeft size={16} />
								Backups
							</Link>
							{canWrite ? (
								<Button
									icon={<Plus size={16} />}
									variant="primary"
									onClick={() => {
										setEditingPolicy(null);
										setShowPolicyForm(true);
									}}
								>
									New schedule
								</Button>
							) : null}
						</div>
					</div>
					<section className="panel">
						<div className="panel-head">
							<div>
								<h3>Schedules</h3>
								<p className="subtle">
									Create one or more cron policies for this deployment.
								</p>
							</div>
						</div>
						{canWrite && (showPolicyForm || editingPolicy) ? (
							<PolicyForm
								policy={editingPolicy}
								onSubmit={savePolicy}
								onCancel={() => {
									setEditingPolicy(null);
									setShowPolicyForm(false);
								}}
							/>
						) : null}
						<PoliciesTable
							policies={policies}
							runStats={runStats}
							onEdit={(policy) => {
								setSelectedPolicyID(policy.ID);
								setEditingPolicy(policy);
								setShowPolicyForm(false);
							}}
							onDelete={setDeletingPolicy}
							onViewRuns={(policy) => setSelectedPolicyID(policy.ID)}
							onEnable={async (policy) => {
								await enablePolicy.mutateAsync(policy.ID);
							}}
							onDisable={async (policy) => {
								await disablePolicy.mutateAsync(policy.ID);
							}}
							canWrite={canWrite}
						/>
					</section>
					{activePolicyID && selectedPolicy ? (
						<section className="panel">
							<div className="panel-head">
								<div>
									<h3>Run history</h3>
									<p className="subtle">
										<span className="mono">{selectedPolicy.CronExpr}</span> in{" "}
										{selectedPolicy.Timezone}.
									</p>
								</div>
							</div>
							{policyRunsQuery.isLoading ? (
								<Skeleton />
							) : (
								<BackupJobsTable
									jobs={policyRuns}
									deployments={[deployment]}
									pageSize={5}
									canDownload={canDownload}
								/>
							)}
						</section>
					) : null}
				</>
			)}
			<ConfirmDialog
				open={Boolean(deletingPolicy)}
				title="Delete schedule"
				message="This scheduled backup policy will be removed."
				onCancel={() => setDeletingPolicy(null)}
				onConfirm={async () => {
					if (deletingPolicy) {
						await deletePolicy.mutateAsync(deletingPolicy.ID);
						if (selectedPolicyID === deletingPolicy.ID) {
							setSelectedPolicyID("");
						}
						setDeletingPolicy(null);
					}
				}}
			/>
		</AppShell>
	);
}
