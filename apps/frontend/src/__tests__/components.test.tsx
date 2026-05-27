// @vitest-environment jsdom
import {
	cleanup,
	fireEvent,
	render,
	screen,
	waitFor,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { DeploymentForm } from "../components/DeploymentForm";
import { PolicyForm } from "../components/PolicyForm";
import { RoleGate } from "../components/RoleGate";
import { StatusBadge } from "../components/ui/StatusBadge";
import type { BackupJob, Deployment, Project, User } from "../lib/api/types";
import {
	canDownloadArtifacts,
	canManageUsers,
	canRunBackups,
	canWriteResources,
} from "../lib/permissions";
import { isTerminalStatus } from "../lib/status";

const projects: Project[] = [
	{
		ID: "project-1",
		Name: "Project",
		CreatedAt: "2026-01-01T00:00:00Z",
		UpdatedAt: "2026-01-01T00:00:00Z",
	},
	{
		ID: "project-2",
		Name: "Other project",
		CreatedAt: "2026-01-01T00:00:00Z",
		UpdatedAt: "2026-01-01T00:00:00Z",
	},
];

describe("forms and status", () => {
	afterEach(() => cleanup());

	it("covers backup states", () => {
		for (const status of [
			"queued",
			"claimed",
			"preparing",
			"exporting",
			"uploading",
			"verifying",
			"completed",
			"failed",
			"cancelled",
			"expired",
		] as const) {
			render(<StatusBadge status={status} />);
			expect(
				screen.getByText(
					status
						.replaceAll("_", " ")
						.replace(/\b\w/g, (letter) => letter.toUpperCase()),
				),
			).toBeTruthy();
		}
	});

	it("deployment form does not retain a submitted admin key", async () => {
		const onSubmit = vi.fn();
		render(<DeploymentForm projects={projects} onSubmit={onSubmit} />);
		fireEvent.change(screen.getByLabelText("Name"), {
			target: { value: "Deployment" },
		});
		fireEvent.change(screen.getByLabelText("Convex admin key"), {
			target: { value: "secret" },
		});
		fireEvent.click(screen.getByText("Create deployment"));
		await waitFor(() =>
			expect(onSubmit).toHaveBeenCalledWith(
				expect.objectContaining({ convex_admin_key: "secret" }),
			),
		);
		expect(
			(screen.getByLabelText("Convex admin key") as HTMLInputElement).value,
		).toBe("");
	});

	it("deployment secret fields opt out of browser autofill", () => {
		render(<DeploymentForm projects={projects} onSubmit={vi.fn()} />);

		const convexUrl = screen.getByLabelText("Convex URL") as HTMLInputElement;
		const adminKey = screen.getByLabelText(
			"Convex admin key",
		) as HTMLInputElement;

		expect(convexUrl.value).toBe("");
		expect(convexUrl.type).toBe("url");
		expect(convexUrl.name).toBe("backupforge-convex-url");
		expect(convexUrl.autocomplete).toBe("off");
		expect(adminKey.value).toBe("");
		expect(adminKey.name).toBe("backupforge-convex-admin-key");
		expect(adminKey.autocomplete).toBe("new-password");
	});

	it("deployment form allows editing every deployment field", async () => {
		const onSubmit = vi.fn();
		const deployment: Deployment = {
			id: "deployment-1",
			project_id: "project-1",
			name: "Deployment",
			kind: "self_hosted",
			convex_url: "https://old.example.com",
			include_file_storage: false,
			created_at: "2026-01-01T00:00:00Z",
			updated_at: "2026-01-01T00:00:00Z",
		};

		render(
			<DeploymentForm
				projects={projects}
				deployment={deployment}
				onSubmit={onSubmit}
			/>,
		);

		const project = screen.getByLabelText("Project") as HTMLSelectElement;
		const kind = screen.getByLabelText("Kind") as HTMLSelectElement;
		expect(project.disabled).toBe(false);
		expect(kind.disabled).toBe(false);

		fireEvent.change(project, { target: { value: "project-2" } });
		fireEvent.change(screen.getByLabelText("Name"), {
			target: { value: "Renamed deployment" },
		});
		fireEvent.change(kind, { target: { value: "convex_cloud" } });
		fireEvent.change(screen.getByLabelText("Convex URL"), {
			target: { value: "https://new.example.com" },
		});
		fireEvent.change(screen.getByLabelText("Convex admin key"), {
			target: { value: "replacement-secret" },
		});
		fireEvent.click(screen.getByLabelText("Include file storage"));
		fireEvent.click(screen.getByText("Save deployment"));

		await waitFor(() =>
			expect(onSubmit).toHaveBeenCalledWith({
				project_id: "project-2",
				name: "Renamed deployment",
				kind: "convex_cloud",
				convex_url: "https://new.example.com",
				convex_admin_key: "replacement-secret",
				include_file_storage: true,
			}),
		);
	});

	it("policy form default values are correct", () => {
		render(<PolicyForm onSubmit={vi.fn()} />);
		expect(
			(screen.getByLabelText("Schedule type") as HTMLSelectElement).value,
		).toBe("daily");
		expect(
			(screen.getByLabelText("Cron expression") as HTMLInputElement).value,
		).toBe("0 2 * * *");
		expect((screen.getByLabelText("Timezone") as HTMLInputElement).value).toBe(
			"UTC",
		);
		expect(
			(screen.getByLabelText("Retention count") as HTMLInputElement).value,
		).toBe("7");
		expect(
			(screen.getByLabelText("Max concurrent") as HTMLInputElement).value,
		).toBe("1");
		expect((screen.getByLabelText("Enabled") as HTMLInputElement).checked).toBe(
			true,
		);
	});

	it("policy form visual schedule controls write cron expressions", () => {
		render(<PolicyForm onSubmit={vi.fn()} />);
		fireEvent.change(screen.getByLabelText("Schedule type"), {
			target: { value: "weekly" },
		});
		fireEvent.change(screen.getByLabelText("Day"), {
			target: { value: "5" },
		});
		fireEvent.change(screen.getByLabelText("Hour"), {
			target: { value: "23" },
		});
		fireEvent.change(screen.getByLabelText("Minute"), {
			target: { value: "30" },
		});
		expect(
			(screen.getByLabelText("Cron expression") as HTMLInputElement).value,
		).toBe("30 23 * * 5");

		fireEvent.change(screen.getByLabelText("Schedule type"), {
			target: { value: "interval" },
		});
		fireEvent.change(screen.getByLabelText("Every"), {
			target: { value: "6" },
		});
		expect(
			(screen.getByLabelText("Cron expression") as HTMLInputElement).value,
		).toBe("30 */6 * * *");
	});

	it("identifies terminal jobs for hiding cancel actions", () => {
		const job = { Status: "completed" } as BackupJob;
		expect(isTerminalStatus(job.Status)).toBe(true);
		expect(isTerminalStatus("failed")).toBe(true);
		expect(isTerminalStatus("queued")).toBe(false);
	});

	it("maps role permissions for admin, operator, and viewer", () => {
		const admin = { role: "admin" } as User;
		const operator = { role: "operator" } as User;
		const viewer = { role: "viewer" } as User;

		expect(canManageUsers(admin)).toBe(true);
		expect(canManageUsers(operator)).toBe(false);
		expect(canWriteResources(operator)).toBe(true);
		expect(canRunBackups(operator)).toBe(true);
		expect(canDownloadArtifacts(operator)).toBe(true);
		expect(canWriteResources(viewer)).toBe(false);
		expect(canRunBackups(viewer)).toBe(false);
		expect(canDownloadArtifacts(viewer)).toBe(false);
	});

	it("blocks admin-only UI for non-admin roles", () => {
		render(
			<RoleGate allowed={["admin"]} user={{ role: "viewer" } as User}>
				<span>Secret controls</span>
			</RoleGate>,
		);

		expect(screen.queryByText("Secret controls")).toBeNull();
		expect(screen.getByText("Access denied")).toBeTruthy();
	});
});
