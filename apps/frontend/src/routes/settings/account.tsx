import { createFileRoute } from "@tanstack/react-router";
import { KeyRound } from "lucide-react";
import { useState } from "react";
import { AppShell } from "../../components/AppShell";
import { Button } from "../../components/ui/Button";
import { ErrorNotice } from "../../components/ui/ErrorNotice";
import { FormField } from "../../components/ui/FormField";
import { PasswordInput } from "../../components/ui/PasswordInput";
import { queryErrorMessage } from "../../lib/query/errors";
import { useChangePasswordMutation } from "../../lib/query/mutations";

export const Route = createFileRoute("/settings/account")({
	component: AccountRoute,
});

function AccountRoute() {
	const changePassword = useChangePasswordMutation();
	const [currentPassword, setCurrentPassword] = useState("");
	const [newPassword, setNewPassword] = useState("");
	const [confirmPassword, setConfirmPassword] = useState("");
	const [message, setMessage] = useState("");
	const [error, setError] = useState("");

	async function submit(event: React.FormEvent) {
		event.preventDefault();
		setMessage("");
		setError("");
		if (newPassword.length < 8) {
			setError("Password must be at least 8 characters");
			return;
		}
		if (newPassword !== confirmPassword) {
			setError("Passwords do not match");
			return;
		}
		try {
			await changePassword.mutateAsync({
				current_password: currentPassword,
				new_password: newPassword,
			});
			setCurrentPassword("");
			setNewPassword("");
			setConfirmPassword("");
			setMessage("Password updated. Other sessions were revoked.");
		} catch (nextError) {
			setError(queryErrorMessage(nextError) || "Could not update password");
		}
	}

	return (
		<AppShell>
			<div className="page-head">
				<div>
					<p className="eyebrow">Settings</p>
					<h2>Account</h2>
				</div>
			</div>
			<ErrorNotice message={error} />
			{message ? <div className="notice notice-success">{message}</div> : null}
			<section className="panel settings-form-panel">
				<form className="form-grid" onSubmit={submit}>
					<FormField label="Current password">
						<PasswordInput
							value={currentPassword}
							onChange={(event) => setCurrentPassword(event.target.value)}
							autoComplete="current-password"
							required
						/>
					</FormField>
					<FormField label="New password">
						<PasswordInput
							value={newPassword}
							onChange={(event) => setNewPassword(event.target.value)}
							autoComplete="new-password"
							required
						/>
					</FormField>
					<FormField label="Confirm password">
						<PasswordInput
							value={confirmPassword}
							onChange={(event) => setConfirmPassword(event.target.value)}
							autoComplete="new-password"
							required
						/>
					</FormField>
					<div className="actions">
						<Button
							type="submit"
							variant="primary"
							icon={<KeyRound size={16} />}
							disabled={changePassword.isPending}
						>
							{changePassword.isPending ? "Updating..." : "Update password"}
						</Button>
					</div>
				</form>
			</section>
		</AppShell>
	);
}
