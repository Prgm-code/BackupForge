import type { Role, User } from "./api/types";

export function canManageUsers(user: User | null | undefined) {
	return user?.role === "admin";
}

export function canViewGlobalSessions(user: User | null | undefined) {
	return user?.role === "admin";
}

export function canWriteResources(user: User | null | undefined) {
	return hasRole(user, ["admin", "operator"]);
}

export function canRunBackups(user: User | null | undefined) {
	return canWriteResources(user);
}

export function canDownloadArtifacts(user: User | null | undefined) {
	return canWriteResources(user);
}

export function roleLabel(role: Role) {
	return role
		.replaceAll("_", " ")
		.replace(/\b\w/g, (letter) => letter.toUpperCase());
}

function hasRole(user: User | null | undefined, roles: Role[]) {
	return Boolean(user && roles.includes(user.role));
}
