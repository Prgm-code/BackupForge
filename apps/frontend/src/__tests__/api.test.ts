import { afterEach, describe, expect, it, vi } from "vitest";
import { apiFetch } from "../lib/api/client";
import { api } from "../lib/api/endpoints";

afterEach(() => {
	vi.restoreAllMocks();
});

describe("apiFetch", () => {
	it("sends credentials and parses JSON success responses", async () => {
		const fetchMock = vi
			.spyOn(globalThis, "fetch")
			.mockResolvedValue(new Response(JSON.stringify({ status: "ok" })));
		await expect(apiFetch<{ status: string }>("/api/test")).resolves.toEqual({
			status: "ok",
		});
		expect(fetchMock).toHaveBeenCalledWith(
			"http://localhost:18080/api/test",
			expect.objectContaining({ credentials: "include" }),
		);
	});

	it("normalizes backend errors", async () => {
		vi.spyOn(globalThis, "fetch").mockResolvedValue(
			new Response(
				JSON.stringify({
					error: { code: "validation_failed", message: "Nope" },
				}),
				{ status: 400 },
			),
		);
		await expect(apiFetch("/api/test")).rejects.toMatchObject(
			expect.objectContaining({
				code: "validation_failed",
				message: "Nope",
				status: 400,
			}),
		);
	});

	it("handles empty OK responses", async () => {
		vi.spyOn(globalThis, "fetch").mockResolvedValue(
			new Response(null, { status: 204 }),
		);
		await expect(apiFetch("/api/test")).resolves.toEqual({ status: "ok" });
	});

	it("builds artifact_type download URL", async () => {
		const fetchMock = vi.spyOn(globalThis, "fetch").mockResolvedValue(
			new Response(
				JSON.stringify({
					url: "https://example.com/file",
					expires_at: "2026-01-01T00:00:00Z",
				}),
			),
		);
		await api.downloadUrl("job-1", "logs_txt");
		expect(fetchMock).toHaveBeenCalledWith(
			"http://localhost:18080/api/backups/job-1/download-url?artifact_type=logs_txt",
			expect.any(Object),
		);
	});
});
