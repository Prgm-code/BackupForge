import { createFileRoute } from "@tanstack/react-router";
import { LogOut, Trash } from "lucide-react";
import { AppShell } from "../../components/AppShell";
import { Button } from "../../components/ui/Button";
import { EmptyState } from "../../components/ui/EmptyState";
import { ErrorNotice } from "../../components/ui/ErrorNotice";
import { IconButton } from "../../components/ui/IconButton";
import { Skeleton } from "../../components/ui/Skeleton";
import { Table } from "../../components/ui/Table";
import { api } from "../../lib/api/endpoints";
import { formatDate } from "../../lib/format";
import { queryErrorMessage } from "../../lib/query/errors";
import { useSessionsQuery } from "../../lib/query/hooks";
import { useRevokeSessionMutation } from "../../lib/query/mutations";

export const Route = createFileRoute("/settings/sessions")({
	component: SessionsRoute,
});

function SessionsRoute() {
	const sessionsQuery = useSessionsQuery();
	const revokeSession = useRevokeSessionMutation();
	const data = sessionsQuery.data ?? [];
	const loading = sessionsQuery.isLoading;
	const error = queryErrorMessage(sessionsQuery.error);
	return (
		<AppShell>
			<div className="page-head">
				<div>
					<p className="eyebrow">Settings</p>
					<h2>Sessions</h2>
				</div>
				<Button
					variant="danger"
					icon={<LogOut size={16} />}
					onClick={async () => {
						await api.logout();
						window.location.href = "/login";
					}}
				>
					Log out
				</Button>
			</div>
			<ErrorNotice message={error} />
			<section className="panel">
				{loading || !data ? (
					<Skeleton />
				) : data.length === 0 ? (
					<EmptyState title="No active sessions" />
				) : (
					<Table>
						<thead>
							<tr>
								<th>User agent</th>
								<th>IP</th>
								<th>Created</th>
								<th>Last seen</th>
								<th>Expires</th>
								<th>Actions</th>
							</tr>
						</thead>
						<tbody>
							{data.map((session) => (
								<tr key={session.id}>
									<td>{session.user_agent || "Unknown"}</td>
									<td>{session.ip_address || "Unknown"}</td>
									<td>{formatDate(session.created_at)}</td>
									<td>{formatDate(session.last_seen_at)}</td>
									<td>{formatDate(session.expires_at)}</td>
									<td>
										<IconButton
											label="Revoke session"
											icon={<Trash size={15} />}
											variant="danger"
											onClick={async () => {
												await revokeSession.mutateAsync(session.id);
											}}
										/>
									</td>
								</tr>
							))}
						</tbody>
					</Table>
				)}
			</section>
		</AppShell>
	);
}
