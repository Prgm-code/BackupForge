import { createFileRoute } from "@tanstack/react-router";
import { useEffect } from "react";
import { api } from "../lib/api/endpoints";

export const Route = createFileRoute("/")({ component: IndexRoute });

function IndexRoute() {
	useEffect(() => {
		let active = true;
		async function route() {
			try {
				const setup = await api.setupStatus();
				if (!active) {
					return;
				}
				if (setup.needs_setup) {
					window.location.replace("/setup");
					return;
				}
				await api.me();
				if (active) {
					window.location.replace("/dashboard");
				}
			} catch {
				if (active) {
					window.location.replace("/login");
				}
			}
		}
		void route();
		return () => {
			active = false;
		};
	}, []);
	return (
		<main className="auth-page">
			<section className="auth-panel">
				<p className="eyebrow">BackupForge</p>
				<h1>Checking workspace</h1>
				<p>Routing to the right entry point.</p>
			</section>
		</main>
	);
}
