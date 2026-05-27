import { useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useEffect } from "react";
import sidebarLogoUrl from "../assets/solo_logo_transp.png";
import { type BackupForgeEvent, connectBackupForgeEvents } from "../lib/events";
import { isUnauthenticatedQueryError } from "../lib/query/errors";
import { useMeQuery } from "../lib/query/hooks";
import { applyRealtimeEventToQueryCache } from "../lib/query/realtime";
import { useBackupForgeUiStore } from "../lib/store/uiStore";
import { MobileNav, SidebarNav } from "./SidebarNav";
import { TopBar } from "./TopBar";
import { ToastHost } from "./ui/ToastHost";

export function AppShell({ children }: { children: ReactNode }) {
	const queryClient = useQueryClient();
	const meQuery = useMeQuery();
	const user = meQuery.data ?? null;
	const toasts = useBackupForgeUiStore((state) => state.toasts);
	const actions = useBackupForgeUiStore((state) => state.actions);

	useEffect(() => {
		if (isUnauthenticatedQueryError(meQuery.error)) {
			window.location.href = "/login";
		}
	}, [meQuery.error]);

	useEffect(() => {
		if (!user) {
			return;
		}
		return connectBackupForgeEvents((event) => {
			if (event.type === "open") {
				actions.setRealtimeConnected(true);
				return;
			}
			if (event.type === "error") {
				actions.setRealtimeConnected(false);
				actions.pushToast({
					message: "Realtime updates disconnected. Trying to reconnect...",
					tone: "error",
				});
				return;
			}
			actions.markRealtimeEvent();
			applyRealtimeEventToQueryCache(queryClient, event);
			const toast = toastForEvent(event);
			if (toast) {
				actions.pushToast(toast);
			}
		});
	}, [actions, queryClient, user]);

	return (
		<div className="app-shell">
			<aside className="sidebar">
				<div className="brand">
					<img
						src={sidebarLogoUrl}
						alt=""
						className="brand-logo"
						aria-hidden="true"
					/>
					<span>BackupForge</span>
				</div>
				<SidebarNav user={user} />
			</aside>
			<div className="app-main">
				<TopBar user={user} />
				<MobileNav user={user} />
				<main className="content">{children}</main>
			</div>
			<ToastHost toasts={toasts} />
		</div>
	);
}

function toastForEvent(event: BackupForgeEvent): Omit<Toast, "id"> | null {
	switch (event.type) {
		case "backup_job.created":
			return { message: "Backup job queued.", tone: "info" };
		case "backup_job.started":
			return { message: "Backup job started.", tone: "info" };
		case "backup_job.completed":
			return { message: "Backup completed successfully.", tone: "success" };
		case "backup_job.failed":
			return {
				message: payloadMessage(event.payload) ?? "Backup failed.",
				tone: "error",
			};
		case "backup_job.cancelled":
			return { message: "Backup job cancelled.", tone: "info" };
		case "backup_job.expired":
			return { message: "Backup job expired.", tone: "error" };
		case "artifact.created":
			return { message: "Backup artifact stored.", tone: "success" };
		case "notification.created":
			return {
				message: notificationMessage(event.payload),
				tone: "error",
			};
		default:
			return null;
	}
}

function notificationMessage(payload: unknown) {
	if (!isRecord(payload)) {
		return "Notification created.";
	}
	const subject = readString(payload, "Subject", "subject");
	const body = readString(payload, "Body", "body");
	if (subject && body) {
		return `${subject}: ${body}`;
	}
	return subject ?? body ?? "Notification created.";
}

function payloadMessage(payload: unknown) {
	if (!isRecord(payload)) {
		return null;
	}
	const message = readString(
		payload,
		"ErrorMessage",
		"error_message",
		"Message",
	);
	return message ? `Backup failed: ${message}` : null;
}

function readString(record: Record<string, unknown>, ...keys: string[]) {
	for (const key of keys) {
		const value = record[key];
		if (typeof value === "string" && value.trim()) {
			return value;
		}
	}
	return null;
}

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === "object" && value !== null;
}
