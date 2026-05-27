import { createFileRoute } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import { Button } from "../components/ui/Button";
import { ErrorNotice } from "../components/ui/ErrorNotice";
import { FormField } from "../components/ui/FormField";
import { PasswordInput } from "../components/ui/PasswordInput";
import { TextInput } from "../components/ui/TextInput";
import { api } from "../lib/api/endpoints";
import { errorMessage } from "../lib/api/errors";

export const Route = createFileRoute("/login")({ component: LoginRoute });

function LoginRoute() {
	const [email, setEmail] = useState("");
	const [password, setPassword] = useState("");
	const [error, setError] = useState("");

	useEffect(() => {
		let active = true;
		api
			.setupStatus()
			.then((status) => {
				if (active && status.needs_setup) {
					window.location.replace("/setup");
				}
			})
			.catch(() => undefined);
		return () => {
			active = false;
		};
	}, []);

	async function submit(event: React.FormEvent) {
		event.preventDefault();
		if (!email.includes("@") || !password) {
			setError("Valid email and password are required");
			return;
		}
		try {
			await api.login({ email, password });
			window.location.href = "/dashboard";
		} catch (nextError) {
			setError(errorMessage(nextError));
		}
	}

	return (
		<main className="auth-page">
			<form className="auth-panel" onSubmit={submit}>
				<img src="/brand/logo.png" alt="BackupForge" className="auth-logo" />
				<h1>Log in</h1>
				<ErrorNotice message={error} />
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
						autoComplete="current-password"
						required
					/>
				</FormField>
				<Button variant="primary" type="submit">
					Log in
				</Button>
			</form>
		</main>
	);
}
