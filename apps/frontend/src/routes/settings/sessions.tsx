import { createFileRoute, useNavigate } from "@tanstack/react-router";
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
import { canViewGlobalSessions } from "../../lib/permissions";
import { queryErrorMessage } from "../../lib/query/errors";
import { useMeQuery, useSessionsQuery } from "../../lib/query/hooks";
import { useRevokeSessionMutation } from "../../lib/query/mutations";

export const Route = createFileRoute("/settings/sessions")({
	validateSearch: (search: Record<string, unknown>) => ({
		scope: search.scope === "all" ? "all" : "mine",
	}),
	component: SessionsRoute,
});

function SessionsRoute() {
	const navigate = useNavigate({ from: "/settings/sessions" });
	const { scope } = Route.useSearch();
	const meQuery = useMeQuery();
	const user = meQuery.data ?? null;
	const canViewAll = canViewGlobalSessions(user);
	const effectiveScope = canViewAll ? scope : "mine";
	const sessionsQuery = useSessionsQuery(effectiveScope);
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
				<div className="actions">
					{canViewAll ? (
						<fieldset className="segmented-control" aria-label="Session scope">
							<button
								type="button"
								className={effectiveScope === "mine" ? "active" : ""}
								onClick={() => navigate({ search: { scope: "mine" } })}
							>
								Mine
							</button>
							<button
								type="button"
								className={effectiveScope === "all" ? "active" : ""}
								onClick={() => navigate({ search: { scope: "all" } })}
							>
								All
							</button>
						</fieldset>
					) : null}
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
								{effectiveScope === "all" ? <th>User</th> : null}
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
									{effectiveScope === "all" ? (
										<td>{session.user?.email ?? session.user_id}</td>
									) : null}
									<td>{session.ip_address || "Unknown"}</td>
									<td>{formatDate(session.created_at)}</td>
									<td>{formatDate(session.last_seen_at)}</td>
									<td>{formatDate(session.expires_at)}</td>
									<td>
										<IconButton
											label="Revoke session"
											icon={<Trash size={15} />}
											variant="danger"
											disabled={revokeSession.isPending}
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
