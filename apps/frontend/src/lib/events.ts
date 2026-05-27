import { apiBaseUrl } from "./api/client";

const backupEvents = [
	"backup_job.created",
	"backup_job.updated",
	"backup_job.started",
	"backup_job.progress",
	"backup_job.uploading",
	"backup_job.verifying",
	"backup_job.completed",
	"backup_job.failed",
	"backup_job.cancelled",
	"backup_job.expired",
	"backup_job.skipped_concurrency",
	"backup_job.log",
	"artifact.created",
	"notification.created",
] as const;

export type BackupForgeEventName = (typeof backupEvents)[number];
export type BackupForgeEvent = {
	type: BackupForgeEventName | "open" | "error";
	payload?: unknown;
};

export function connectBackupForgeEvents(
	onEvent: (event: BackupForgeEvent) => void,
) {
	const source = new EventSource(`${apiBaseUrl()}/api/events`, {
		withCredentials: true,
	});
	source.onopen = () => onEvent({ type: "open" });
	source.onerror = () => onEvent({ type: "error" });
	for (const type of backupEvents) {
		source.addEventListener(type, (event) => {
			onEvent({ type, payload: safeJson((event as MessageEvent).data) });
		});
	}
	return () => source.close();
}

function safeJson(data: string) {
	try {
		return JSON.parse(data) as unknown;
	} catch {
		return data;
	}
}
