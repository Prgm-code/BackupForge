import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "../api/endpoints";
import type {
	BackupPolicy,
	CreateDeploymentRequest,
	CreatePolicyRequest,
	ProjectPayload,
	UpdateDeploymentRequest,
	UpdatePolicyRequest,
} from "../api/types";
import { upsertJob } from "./cache";
import { queryKeys } from "./keys";

export function useCreateProjectMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.createProject,
		onSuccess: () => {
			void queryClient.invalidateQueries({ queryKey: queryKeys.projects.all });
		},
	});
}

export function useUpdateProjectMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: ({ id, payload }: { id: string; payload: ProjectPayload }) =>
			api.updateProject(id, payload),
		onSuccess: () => {
			void queryClient.invalidateQueries({ queryKey: queryKeys.projects.all });
		},
	});
}

export function useDeleteProjectMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.deleteProject,
		onSuccess: () => {
			void queryClient.invalidateQueries({ queryKey: queryKeys.projects.all });
			void queryClient.invalidateQueries({
				queryKey: queryKeys.deployments.all,
			});
		},
	});
}

export function useCreateDeploymentMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.createDeployment,
		onSuccess: () => {
			void queryClient.invalidateQueries({
				queryKey: queryKeys.deployments.all,
			});
		},
	});
}

export function useUpdateDeploymentMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: ({
			id,
			payload,
		}: {
			id: string;
			payload: UpdateDeploymentRequest;
		}) => api.updateDeployment(id, payload),
		onSuccess: (deployment) => {
			queryClient.setQueryData(
				queryKeys.deployments.detail(deployment.id),
				deployment,
			);
			void queryClient.invalidateQueries({
				queryKey: queryKeys.deployments.all,
			});
		},
	});
}

export function useDeleteDeploymentMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.deleteDeployment,
		onSuccess: () => {
			void queryClient.invalidateQueries({
				queryKey: queryKeys.deployments.all,
			});
		},
	});
}

export function useCreatePolicyMutation(deploymentId: string) {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: (payload: CreatePolicyRequest) =>
			api.createPolicy(deploymentId, payload),
		onSuccess: () => {
			void queryClient.invalidateQueries({
				queryKey: queryKeys.deployments.policies(deploymentId),
			});
			void queryClient.invalidateQueries({
				queryKey: queryKeys.deployments.backups(deploymentId),
			});
		},
	});
}

export function useUpdatePolicyMutation(deploymentId: string) {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: ({
			id,
			payload,
		}: {
			id: string;
			payload: UpdatePolicyRequest;
		}) => api.updatePolicy(id, payload),
		onSuccess: (policy) => {
			queryClient.setQueryData(
				queryKeys.deployments.policies(deploymentId),
				(current: BackupPolicy[] | undefined) =>
					(current ?? []).map((item) =>
						item.ID === policy.ID ? policy : item,
					),
			);
		},
	});
}

export function useDeletePolicyMutation(deploymentId: string) {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.deletePolicy,
		onSuccess: () => {
			void queryClient.invalidateQueries({
				queryKey: queryKeys.deployments.policies(deploymentId),
			});
			void queryClient.invalidateQueries({
				queryKey: queryKeys.deployments.backups(deploymentId),
			});
		},
	});
}

export function useEnablePolicyMutation(deploymentId: string) {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.enablePolicy,
		onSuccess: (policy) => {
			queryClient.setQueryData(
				queryKeys.deployments.policies(deploymentId),
				(current: BackupPolicy[] | undefined) =>
					(current ?? []).map((item) =>
						item.ID === policy.ID ? policy : item,
					),
			);
		},
	});
}

export function useDisablePolicyMutation(deploymentId: string) {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.disablePolicy,
		onSuccess: (policy) => {
			queryClient.setQueryData(
				queryKeys.deployments.policies(deploymentId),
				(current: BackupPolicy[] | undefined) =>
					(current ?? []).map((item) =>
						item.ID === policy.ID ? policy : item,
					),
			);
		},
	});
}

export function useCreateBackupMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.createBackup,
		onSuccess: (job) => {
			queryClient.setQueryData(queryKeys.backups.detail(job.ID), job);
			queryClient.setQueryData(
				queryKeys.deployments.backups(job.DeploymentID),
				(current) => upsertJob(current, job),
			);
			if (job.PolicyID) {
				queryClient.setQueryData(
					queryKeys.policies.runs(job.PolicyID),
					(current) => upsertJob(current, job),
				);
			}
		},
	});
}

export function useCancelBackupMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.cancelBackup,
		onSuccess: (job) => {
			queryClient.setQueryData(queryKeys.backups.detail(job.ID), job);
			queryClient.setQueryData(
				queryKeys.deployments.backups(job.DeploymentID),
				(current) => upsertJob(current, job),
			);
			if (job.PolicyID) {
				queryClient.setQueryData(
					queryKeys.policies.runs(job.PolicyID),
					(current) => upsertJob(current, job),
				);
			}
		},
	});
}

export function useRevokeSessionMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.revokeSession,
		onSuccess: () => {
			void queryClient.invalidateQueries({
				queryKey: queryKeys.session.sessions,
			});
		},
	});
}

export type CreateDeploymentMutationPayload = CreateDeploymentRequest;
