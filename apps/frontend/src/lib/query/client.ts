import { QueryClient } from "@tanstack/react-query";
import { isApiError } from "../api/errors";

let browserQueryClient: QueryClient | undefined;

export function createQueryClient() {
	return new QueryClient({
		defaultOptions: {
			queries: {
				staleTime: 30_000,
				gcTime: 5 * 60_000,
				retry: (failureCount, error) => {
					if (isApiError(error) && error.status >= 400 && error.status < 500) {
						return false;
					}
					return failureCount < 2;
				},
				refetchOnWindowFocus: false,
			},
			mutations: {
				retry: false,
			},
		},
	});
}

export function getQueryClient() {
	if (typeof window === "undefined") {
		return createQueryClient();
	}
	browserQueryClient ??= createQueryClient();
	return browserQueryClient;
}
