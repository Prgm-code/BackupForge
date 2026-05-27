import { useQueries, useQuery } from "@tanstack/react-query";
import { api } from "../api/endpoints";
import { queryKeys } from "./keys";

export function useMeQuery() {
	return useQuery({
		queryKey: queryKeys.session.me,
		queryFn: api.me,
	});
}

export function useSessionsQuery(scope: "mine" | "all" = "mine") {
	return useQuery({
		queryKey: queryKeys.session.sessions(scope),
		queryFn: () => api.sessions(scope),
	});
}

export function useUsersQuery(enabled = true) {
	return useQuery({
		queryKey: queryKeys.users.all,
		queryFn: api.users,
		enabled,
	});
}

export function useProjectsQuery() {
	return useQuery({
		queryKey: queryKeys.projects.all,
		queryFn: api.projects,
	});
}

export function useDeploymentsQuery() {
	return useQuery({
		queryKey: queryKeys.deployments.all,
		queryFn: api.deployments,
	});
}

export function useDeploymentQuery(id: string) {
	return useQuery({
		queryKey: queryKeys.deployments.detail(id),
		queryFn: () => api.deployment(id),
		enabled: Boolean(id),
	});
}

export function usePoliciesQuery(deploymentId: string) {
	return useQuery({
		queryKey: queryKeys.deployments.policies(deploymentId),
		queryFn: () => api.policies(deploymentId),
		enabled: Boolean(deploymentId),
	});
}

export function usePolicyRunsQuery(policyId: string) {
	return useQuery({
		queryKey: queryKeys.policies.runs(policyId),
		queryFn: () => api.policyRuns(policyId),
		enabled: Boolean(policyId),
	});
}

export function useBackupsQuery(
	deploymentId: string,
	options: { refetchInterval?: number | false } = {},
) {
	return useQuery({
		queryKey: queryKeys.deployments.backups(deploymentId),
		queryFn: () => api.backups(deploymentId),
		enabled: Boolean(deploymentId),
		refetchInterval: options.refetchInterval,
	});
}

export function useBackupQuery(id: string) {
	return useQuery({
		queryKey: queryKeys.backups.detail(id),
		queryFn: () => api.backup(id),
		enabled: Boolean(id),
	});
}

export function useBackupLogsQuery(id: string) {
	return useQuery({
		queryKey: queryKeys.backups.logs(id),
		queryFn: () => api.backupLogs(id),
		enabled: Boolean(id),
	});
}

export function useBackupsByDeploymentQueries(deploymentIds: string[]) {
	return useQueries({
		queries: deploymentIds.map((deploymentId) => ({
			queryKey: queryKeys.deployments.backups(deploymentId),
			queryFn: () => api.backups(deploymentId),
			enabled: Boolean(deploymentId),
		})),
	});
}
