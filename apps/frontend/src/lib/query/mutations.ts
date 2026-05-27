import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "../api/endpoints";
import type {
	BackupPolicy,
	ChangePasswordRequest,
	CreateDeploymentRequest,
	CreatePolicyRequest,
	CreateUserRequest,
	ProjectPayload,
	ResetUserPasswordRequest,
	UpdateDeploymentRequest,
	UpdatePolicyRequest,
	UpdateUserRequest,
	User,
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
				queryKey: ["session", "sessions"],
			});
		},
	});
}

export function useChangePasswordMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: (payload: ChangePasswordRequest) => api.changePassword(payload),
		onSuccess: () => {
			void queryClient.invalidateQueries({ queryKey: ["session"] });
		},
	});
}

export function useCreateUserMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: (payload: CreateUserRequest) => api.createUser(payload),
		onSuccess: () => {
			void queryClient.invalidateQueries({ queryKey: queryKeys.users.all });
		},
	});
}

export function useUpdateUserMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: ({ id, payload }: { id: string; payload: UpdateUserRequest }) =>
			api.updateUser(id, payload),
		onSuccess: (user) => {
			queryClient.setQueryData(
				queryKeys.users.all,
				(current: User[] | undefined) =>
					Array.isArray(current)
						? current.map((item) => (item.id === user.id ? user : item))
						: current,
			);
			void queryClient.invalidateQueries({ queryKey: queryKeys.session.me });
		},
	});
}

export function useResetUserPasswordMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: ({
			id,
			payload,
		}: {
			id: string;
			payload: ResetUserPasswordRequest;
		}) => api.resetUserPassword(id, payload),
		onSuccess: () => {
			void queryClient.invalidateQueries({ queryKey: ["session", "sessions"] });
		},
	});
}

export function useDisableUserMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.disableUser,
		onSuccess: (user) => {
			queryClient.setQueryData(
				queryKeys.users.all,
				(current: User[] | undefined) =>
					Array.isArray(current)
						? current.map((item) => (item.id === user.id ? user : item))
						: current,
			);
			void queryClient.invalidateQueries({ queryKey: ["session", "sessions"] });
		},
	});
}

export function useEnableUserMutation() {
	const queryClient = useQueryClient();
	return useMutation({
		mutationFn: api.enableUser,
		onSuccess: (user) => {
			queryClient.setQueryData(
				queryKeys.users.all,
				(current: User[] | undefined) =>
					Array.isArray(current)
						? current.map((item) => (item.id === user.id ? user : item))
						: current,
			);
		},
	});
}

export type CreateDeploymentMutationPayload = CreateDeploymentRequest;
