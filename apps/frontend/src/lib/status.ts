import type { BackupJobStatus } from "./api/types";

export const activeStatuses: BackupJobStatus[] = [
	"queued",
	"claimed",
	"preparing",
	"exporting",
	"uploading",
	"verifying",
];
export const terminalStatuses: BackupJobStatus[] = [
	"completed",
	"failed",
	"cancelled",
	"expired",
];

export function isTerminalStatus(status: BackupJobStatus) {
	return terminalStatuses.includes(status);
}

export function statusTone(status: BackupJobStatus | string) {
	if (status === "completed") {
		return "success";
	}
	if (status === "failed" || status === "expired") {
		return "danger";
	}
	if (status === "cancelled") {
		return "muted";
	}
	return "progress";
}
