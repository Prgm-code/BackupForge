import { errorMessage, isApiError } from "../api/errors";

export function queryErrorMessage(error: unknown): string {
	if (!error) {
		return "";
	}
	if (isApiError(error)) {
		return error.message || "Request failed";
	}
	return errorMessage(error);
}

export function isUnauthenticatedQueryError(error: unknown): boolean {
	return isApiError(error) && error.isUnauthenticated;
}
