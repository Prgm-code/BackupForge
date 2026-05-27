import { createFileRoute } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import { Button } from "../components/ui/Button";
import { ErrorNotice } from "../components/ui/ErrorNotice";
import { FormField } from "../components/ui/FormField";
import { PasswordInput } from "../components/ui/PasswordInput";
import { TextInput } from "../components/ui/TextInput";
import { api } from "../lib/api/endpoints";
import { errorMessage } from "../lib/api/errors";

export const Route = createFileRoute("/setup")({ component: SetupRoute });

function SetupRoute() {
	const [name, setName] = useState("");
	const [email, setEmail] = useState("");
	const [password, setPassword] = useState("");
	const [confirmPassword, setConfirmPassword] = useState("");
	const [error, setError] = useState("");

	useEffect(() => {
		api
			.setupStatus()
			.then((status) => {
				if (!status.needs_setup) {
					window.location.replace("/login");
				}
			})
			.catch(() => undefined);
	}, []);

	async function submit(event: React.FormEvent) {
		event.preventDefault();
		if (!email.includes("@") || !password) {
			setError("Valid email and password are required");
			return;
		}
		if (password !== confirmPassword) {
			setError("Passwords do not match");
			return;
		}
		try {
			await api.setupAdmin({ name, email, password });
			window.location.href = "/dashboard";
		} catch (nextError) {
			setError(errorMessage(nextError));
		}
	}

	return (
		<main className="auth-page">
			<form className="auth-panel" onSubmit={submit}>
				<img src="/brand/logo.png" alt="BackupForge" className="auth-logo" />
				<h1>Create first admin</h1>
				<ErrorNotice message={error} />
				<FormField label="Name">
					<TextInput
						value={name}
						onChange={(event) => setName(event.target.value)}
						autoComplete="name"
					/>
				</FormField>
				<FormField label="Email">
					<TextInput
						value={email}
						onChange={(event) => setEmail(event.target.value)}
						type="email"
						autoComplete="email"
						required
					/>
				</FormField>
				<FormField label="Password">
					<PasswordInput
						value={password}
						onChange={(event) => setPassword(event.target.value)}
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
				<Button variant="primary" type="submit">
					Create admin
				</Button>
			</form>
		</main>
	);
}
