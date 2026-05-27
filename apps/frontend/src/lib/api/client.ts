import { ApiError } from "./errors";
import type { ApiErrorResponse } from "./types";

type ApiFetchOptions = Omit<RequestInit, "body"> & {
	body?: unknown;
};

const jsonContentType = "application/json";

export function apiBaseUrl() {
	const override = import.meta.env.VITE_BACKUPFORGE_API_BASE_URL as
		| string
		| undefined;
	if (override) {
		return override.replace(/\/$/, "");
	}
	if (import.meta.env.DEV) {
		return "http://localhost:18080";
	}
	return "";
}

export async function apiFetch<T>(
	path: string,
	options: ApiFetchOptions = {},
): Promise<T> {
	const headers = new Headers(options.headers);
	headers.set("Accept", jsonContentType);

	let body: BodyInit | undefined;
	if (options.body !== undefined) {
		headers.set("Content-Type", jsonContentType);
		body = JSON.stringify(options.body);
	}

	const response = await fetch(`${apiBaseUrl()}${path}`, {
		...options,
		body,
		credentials: "include",
		headers,
	});

	const text = await response.text();
	const data = text ? parseJson(text) : undefined;

	if (!response.ok) {
		const apiError = isErrorResponse(data)
			? data
			: {
					error: {
						code: `http_${response.status}`,
						message: response.statusText || "Request failed",
					},
				};
		throw new ApiError(
			response.status,
			apiError.error.code,
			apiError.error.message,
			apiError,
		);
	}

	return data === undefined ? ({ status: "ok" } as T) : (data as T);
}

function parseJson(text: string) {
	try {
		return JSON.parse(text) as unknown;
	} catch {
		return undefined;
	}
}

function isErrorResponse(value: unknown): value is ApiErrorResponse {
	return (
		typeof value === "object" &&
		value !== null &&
		"error" in value &&
		typeof (value as ApiErrorResponse).error?.code === "string" &&
		typeof (value as ApiErrorResponse).error?.message === "string"
	);
}
