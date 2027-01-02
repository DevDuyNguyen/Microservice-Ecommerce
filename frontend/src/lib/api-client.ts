import "server-only";

import { env } from "@/config/env";
import { getAuthToken } from "@/lib/session";
import { ApiError } from "@/types/api";

type RequestOptions = Omit<RequestInit, "body"> & {
  body?: unknown;
  /**
   * Forward the user's JWT cookie to the gateway.
   * Leave false for public data (e.g. book catalogue) so it can still be cached.
   */
  auth?: boolean;
};

/** REAL_API_PATHS entries match exactly, or by prefix when they end with "/*" ("/customer/*" → "/customer/5"). */
function usesRealApi(path: string): boolean {
  return env.realApiPaths.some((p) => (p.endsWith("/*") ? path.startsWith(p.slice(0, -1)) : path === p));
}

/**
 * Low-level call to the API Gateway. Returns the raw Response.
 * Use only when you need headers/status (e.g. reading Set-Cookie on login);
 * otherwise use apiFetch.
 */
export async function gatewayFetch(
  path: string,
  { body, headers, auth = false, ...init }: RequestOptions = {},
): Promise<Response> {
  const url = `${env.apiGatewayUrl}${path}`;

  const finalHeaders = new Headers(headers);
  if (!finalHeaders.has("Content-Type")) finalHeaders.set("Content-Type", "application/json");

  if (auth) {
    const token = await getAuthToken();
    if (token) finalHeaders.set("Cookie", `${env.authCookieName}=${token}`);
  }

  const requestInit = {
    ...init,
    headers: finalHeaders,
    body: body === undefined ? undefined : JSON.stringify(body),
  };

  if (env.useMockApi && !usesRealApi(path)) {
    // Loaded only when mocking is on, so mock code never runs against the real backend.
    const { mockFetch } = await import("@/mocks/handler");
    return mockFetch(path, requestInit);
  }

  try {
    return await fetch(url, requestInit);
  } catch {
    throw new ApiError(`Cannot reach API Gateway at ${env.apiGatewayUrl}`, 0, path);
  }
}

/**
 * Single entry point for calling microservices through the API Gateway.
 * Features call this instead of using fetch directly.
 */
export async function apiFetch<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const res = await gatewayFetch(path, options);

  if (!res.ok) {
    throw new ApiError(`Request failed: ${res.status} ${res.statusText}`, res.status, path);
  }

  if (res.status === 204) return undefined as T;
  return (await res.json()) as T;
}
