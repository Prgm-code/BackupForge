import type { ApiErrorResponse } from "./types";

export class ApiError extends Error {
	readonly status: number;
	readonly code: string;
	readonly response?: ApiErrorResponse;

	constructor(
		status: number,
		code: string,
		message: string,
		response?: ApiErrorResponse,
	) {
		super(message);
		this.name = "ApiError";
		this.status = status;
		this.code = code;
		this.response = response;
	}

	get isUnauthenticated() {
		return this.status === 401;
	}

	get isForbidden() {
		return this.status === 403;
	}
}

export function isApiError(error: unknown): error is ApiError {
	return error instanceof ApiError;
}

export function errorMessage(error: unknown) {
	return isApiError(error) ? error.message : "Unexpected error";
}
