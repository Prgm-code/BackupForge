import { createFileRoute } from "@tanstack/react-router";
import { Edit, KeyRound, Plus, Power, RotateCcw } from "lucide-react";
import { useState } from "react";
import { AppShell } from "../../components/AppShell";
import { RoleGate } from "../../components/RoleGate";
import { Button } from "../../components/ui/Button";
import { ConfirmDialog } from "../../components/ui/ConfirmDialog";
import { EmptyState } from "../../components/ui/EmptyState";
import { ErrorNotice } from "../../components/ui/ErrorNotice";
import { FormField } from "../../components/ui/FormField";
import { IconButton } from "../../components/ui/IconButton";
import { PasswordInput } from "../../components/ui/PasswordInput";
import { SelectInput } from "../../components/ui/SelectInput";
import { Skeleton } from "../../components/ui/Skeleton";
import { Table } from "../../components/ui/Table";
import { TextInput } from "../../components/ui/TextInput";
import type { Role, User } from "../../lib/api/types";
import { formatDate } from "../../lib/format";
import { canManageUsers, roleLabel } from "../../lib/permissions";
import { queryErrorMessage } from "../../lib/query/errors";
import { useMeQuery, useUsersQuery } from "../../lib/query/hooks";
import {
	useCreateUserMutation,
	useDisableUserMutation,
	useEnableUserMutation,
	useResetUserPasswordMutation,
	useUpdateUserMutation,
} from "../../lib/query/mutations";

export const Route = createFileRoute("/settings/users")({
	component: UsersRoute,
});

const roles: Role[] = ["admin", "operator", "viewer"];

function UsersRoute() {
	const meQuery = useMeQuery();
	const currentUser = meQuery.data ?? null;
	const canManage = canManageUsers(currentUser);
	const usersQuery = useUsersQuery(canManage);
	const createUser = useCreateUserMutation();
	const updateUser = useUpdateUserMutation();
	const resetPassword = useResetUserPasswordMutation();
	const disableUser = useDisableUserMutation();
	const enableUser = useEnableUserMutation();
	const [showForm, setShowForm] = useState(false);
	const [editing, setEditing] = useState<User | null>(null);
	const [resetting, setResetting] = useState<User | null>(null);
	const [toggling, setToggling] = useState<User | null>(null);
	const [mutationError, setMutationError] = useState("");
	const users = usersQuery.data ?? [];
	const error = mutationError || queryErrorMessage(usersQuery.error);

	async function save(payload: UserFormPayload) {
		try {
			setMutationError("");
			if (editing) {
				await updateUser.mutateAsync({
					id: editing.id,
					payload: {
						email: payload.email,
						name: payload.name,
						role: payload.role,
					},
				});
			} else {
				await createUser.mutateAsync({
					email: payload.email,
					name: payload.name,
					password: payload.password,
					role: payload.role,
				});
			}
			setEditing(null);
			setShowForm(false);
		} catch (nextError) {
			setMutationError(queryErrorMessage(nextError) || "Could not save user");
		}
	}

	return (
		<AppShell>
			<RoleGate allowed={["admin"]} user={currentUser}>
				<div className="page-head">
					<div>
						<p className="eyebrow">Settings</p>
						<h2>Users</h2>
					</div>
					<Button
						icon={<Plus size={16} />}
						variant="primary"
						onClick={() => {
							setEditing(null);
							setShowForm(true);
						}}
					>
						New user
					</Button>
				</div>
				<ErrorNotice message={error} />
				{showForm || editing ? (
					<section className="panel">
						<UserForm
							user={editing}
							onSubmit={save}
							onCancel={() => {
								setEditing(null);
								setShowForm(false);
							}}
						/>
					</section>
				) : null}
				<section className="panel">
					{usersQuery.isLoading ? (
						<Skeleton />
					) : users.length === 0 ? (
						<EmptyState title="No users" />
					) : (
						<Table>
							<thead>
								<tr>
									<th>Email</th>
									<th>Name</th>
									<th>Role</th>
									<th>Status</th>
									<th>Created</th>
									<th>Actions</th>
								</tr>
							</thead>
							<tbody>
								{users.map((user) => {
									const isSelf = user.id === currentUser?.id;
									return (
										<tr key={user.id}>
											<td>{user.email}</td>
											<td>{user.name || "Not set"}</td>
											<td>{roleLabel(user.role)}</td>
											<td>{user.disabled_at ? "Disabled" : "Active"}</td>
											<td>{formatDate(user.created_at)}</td>
											<td>
												<div className="row-actions">
													<IconButton
														label="Edit user"
														icon={<Edit size={15} />}
														onClick={() => {
															setEditing(user);
															setShowForm(false);
														}}
													/>
													<IconButton
														label={
															isSelf
																? "Use Account to change your password"
																: "Reset password"
														}
														icon={<KeyRound size={15} />}
														disabled={isSelf}
														onClick={() => {
															if (!isSelf) {
																setResetting(user);
															}
														}}
													/>
													<IconButton
														label={
															user.disabled_at
																? "Enable user"
																: isSelf
																	? "You cannot disable yourself"
																	: "Disable user"
														}
														icon={
															user.disabled_at ? (
																<RotateCcw size={15} />
															) : (
																<Power size={15} />
															)
														}
														variant={user.disabled_at ? "secondary" : "danger"}
														disabled={isSelf}
														onClick={() => {
															if (!isSelf) {
																setToggling(user);
															}
														}}
													/>
												</div>
											</td>
										</tr>
									);
								})}
							</tbody>
						</Table>
					)}
				</section>
				<ResetPasswordDialog
					user={resetting}
					onCancel={() => setResetting(null)}
					onConfirm={async (password) => {
						if (!resetting) {
							return;
						}
						try {
							setMutationError("");
							await resetPassword.mutateAsync({
								id: resetting.id,
								payload: { password },
							});
							setResetting(null);
						} catch (nextError) {
							setMutationError(
								queryErrorMessage(nextError) || "Could not reset password",
							);
						}
					}}
				/>
				<ConfirmDialog
					open={Boolean(toggling)}
					title={toggling?.disabled_at ? "Enable user" : "Disable user"}
					message={
						toggling?.disabled_at
							? "This user will be able to log in again."
							: "This user will be signed out and blocked from logging in."
					}
					onCancel={() => setToggling(null)}
					onConfirm={async () => {
						if (!toggling) {
							return;
						}
						try {
							setMutationError("");
							if (toggling.disabled_at) {
								await enableUser.mutateAsync(toggling.id);
							} else {
								await disableUser.mutateAsync(toggling.id);
							}
							setToggling(null);
						} catch (nextError) {
							setMutationError(
								queryErrorMessage(nextError) || "Could not update user status",
							);
						}
					}}
				/>
			</RoleGate>
		</AppShell>
	);
}

type UserFormPayload = {
	email: string;
	name?: string;
	password: string;
	role: Role;
};

function UserForm({
	user,
	onSubmit,
	onCancel,
}: {
	user: User | null;
	onSubmit: (payload: UserFormPayload) => Promise<void>;
	onCancel: () => void;
}) {
	const [email, setEmail] = useState(user?.email ?? "");
	const [name, setName] = useState(user?.name ?? "");
	const [password, setPassword] = useState("");
	const [role, setRole] = useState<Role>(user?.role ?? "viewer");
	const [error, setError] = useState("");
	const editing = Boolean(user);

	async function submit(event: React.FormEvent) {
		event.preventDefault();
		setError("");
		if (!email.includes("@")) {
			setError("Valid email is required");
			return;
		}
		if (!editing && password.length < 8) {
			setError("Password must be at least 8 characters");
			return;
		}
		await onSubmit({ email, name, password, role });
		setPassword("");
	}

	return (
		<form className="form-grid" onSubmit={submit}>
			<ErrorNotice message={error} />
			<div className="grid-3">
				<FormField label="Email">
					<TextInput
						value={email}
						onChange={(event) => setEmail(event.target.value)}
						type="email"
						autoComplete="email"
						required
					/>
				</FormField>
				<FormField label="Name">
					<TextInput
						value={name}
						onChange={(event) => setName(event.target.value)}
						autoComplete="name"
					/>
				</FormField>
				<FormField label="Role">
					<SelectInput
						value={role}
						onChange={(event) => setRole(event.target.value as Role)}
					>
						{roles.map((item) => (
							<option key={item} value={item}>
								{roleLabel(item)}
							</option>
						))}
					</SelectInput>
				</FormField>
			</div>
			{editing ? null : (
				<FormField label="Initial password">
					<PasswordInput
						value={password}
						onChange={(event) => setPassword(event.target.value)}
						autoComplete="new-password"
						required
					/>
				</FormField>
			)}
			<div className="actions">
				<Button type="submit" variant="primary">
					{editing ? "Update user" : "Create user"}
				</Button>
				<Button type="button" onClick={onCancel}>
					Cancel
				</Button>
			</div>
		</form>
	);
}

function ResetPasswordDialog({
	user,
	onCancel,
	onConfirm,
}: {
	user: User | null;
	onCancel: () => void;
	onConfirm: (password: string) => Promise<void>;
}) {
	const [password, setPassword] = useState("");
	const [error, setError] = useState("");

	if (!user) {
		return null;
	}

	async function submit(event: React.FormEvent) {
		event.preventDefault();
		if (password.length < 8) {
			setError("Password must be at least 8 characters");
			return;
		}
		await onConfirm(password);
		setPassword("");
		setError("");
	}

	return (
		<div className="modal-backdrop">
			<form
				className="modal"
				role="dialog"
				aria-modal="true"
				aria-labelledby="reset-password-title"
				onSubmit={submit}
			>
				<div className="modal-title">
					<KeyRound size={18} />
					<h2 id="reset-password-title">Reset password</h2>
				</div>
				<p>Set a new password for {user.email}.</p>
				<ErrorNotice message={error} />
				<FormField label="New password">
					<PasswordInput
						value={password}
						onChange={(event) => setPassword(event.target.value)}
						autoComplete="new-password"
						required
					/>
				</FormField>
				<div className="actions">
					<Button type="button" onClick={onCancel}>
						Cancel
					</Button>
					<Button type="submit" variant="primary">
						Reset password
					</Button>
				</div>
			</form>
		</div>
	);
}
