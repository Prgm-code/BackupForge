export const queryKeys = {
	session: {
		me: ["session", "me"] as const,
		sessions: (scope: "mine" | "all" = "mine") =>
			["session", "sessions", scope] as const,
	},
	users: {
		all: ["users"] as const,
	},
	projects: {
		all: ["projects"] as const,
	},
	deployments: {
		all: ["deployments"] as const,
		detail: (id: string) => ["deployments", id] as const,
		policies: (id: string) => ["deployments", id, "policies"] as const,
		backups: (id: string) => ["deployments", id, "backups"] as const,
	},
	backups: {
		detail: (id: string) => ["backups", id] as const,
		logs: (id: string) => ["backups", id, "logs"] as const,
	},
	policies: {
		runs: (id: string) => ["policies", id, "runs"] as const,
	},
};
