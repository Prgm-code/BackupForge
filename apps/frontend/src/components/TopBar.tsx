import { useQueryClient } from "@tanstack/react-query";
import { LogOut, RefreshCw } from "lucide-react";
import { api } from "../lib/api/endpoints";
import type { User } from "../lib/api/types";
import { roleLabel } from "../lib/permissions";
import { useBackupForgeUiStore } from "../lib/store/uiStore";
import { ConnectionIndicator } from "./ConnectionIndicator";
import { Button } from "./ui/Button";
import { IconButton } from "./ui/IconButton";

export function TopBar({ user }: { user: User | null }) {
	const queryClient = useQueryClient();
	const realtime = useBackupForgeUiStore((state) => state.realtime);

	async function logout() {
		await api.logout().catch(() => undefined);
		window.location.href = "/login";
	}

	return (
		<header className="topbar">
			<div>
				<p className="eyebrow">BackupForge</p>
				<h1>Backup control</h1>
			</div>
			<div className="topbar-actions">
				<ConnectionIndicator realtime={realtime} />
				{user ? (
					<span className="user-chip">
						{user.email} · {roleLabel(user.role)}
					</span>
				) : null}
				<IconButton
					label="Refresh"
					icon={<RefreshCw size={16} />}
					onClick={() => {
						void queryClient.invalidateQueries();
					}}
				/>
				<Button variant="ghost" icon={<LogOut size={16} />} onClick={logout}>
					Log out
				</Button>
			</div>
		</header>
	);
}
