import type { BackupJob, BackupPolicy, Deployment, Project } from "./api/types";

export function formatDate(value?: string | null) {
	if (!value) {
		return "Not set";
	}
	const date = new Date(value);
	if (Number.isNaN(date.getTime())) {
		return value;
	}
	return new Intl.DateTimeFormat(undefined, {
		dateStyle: "medium",
		timeStyle: "short",
	}).format(date);
}

export function projectId(project: Project) {
	return project.ID;
}

export function projectName(project: Project) {
	return project.Name;
}

export function createdAt(item: Project | BackupPolicy | BackupJob) {
	return item.CreatedAt;
}

export function deploymentName(deployment: Deployment) {
	return deployment.name;
}

export function titleCase(value?: string | null) {
	if (!value) {
		return "Unknown";
	}
	return value
		.replaceAll("_", " ")
		.replace(/\b\w/g, (letter) => letter.toUpperCase());
}

export function compactId(value?: string | null) {
	if (!value) {
		return "Not set";
	}
	return value.length > 14
		? `${value.slice(0, 8)}...${value.slice(-6)}`
		: value;
}

export function fileName(value?: string | null) {
	if (!value) {
		return "Not available";
	}
	const normalized = value.replaceAll("\\", "/");
	return normalized.split("/").filter(Boolean).at(-1) ?? value;
}

export function formatBytes(value?: number | null) {
	if (value === null || value === undefined) {
		return "Not available";
	}
	if (value < 1024) {
		return `${value} B`;
	}
	const units = ["KB", "MB", "GB", "TB"];
	let size = value / 1024;
	let unitIndex = 0;
	while (size >= 1024 && unitIndex < units.length - 1) {
		size /= 1024;
		unitIndex += 1;
	}
	return `${size.toFixed(size >= 10 ? 1 : 2)} ${units[unitIndex]}`;
}
