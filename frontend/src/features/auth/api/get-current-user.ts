import "server-only";

import { redirect } from "next/navigation";
import { cache } from "react";

import { apiFetch } from "@/lib/api-client";
import { getAuthToken } from "@/lib/session";
import { ApiError } from "@/types/api";
import type { AuthUser, Role } from "../types";

/**
 * Data Access Layer: the ONLY place that turns the JWT cookie into a user.
 * Calls auth-service via the gateway: GET /api/auth/me
 * Returns null when not logged in, token expired, or gateway unreachable
 * (so the header never crashes the whole site).
 * Wrapped in React `cache` so many components in one request share a single call.
 */
export const getCurrentUser = cache(async (): Promise<AuthUser | null> => {
  const token = await getAuthToken();
  if (!token) return null;

  try {
    return await apiFetch<AuthUser>("/api/auth/me", { auth: true });
  } catch (error) {
    if (!(error instanceof ApiError && (error.status === 401 || error.status === 403))) {
      console.error("[auth] getCurrentUser failed:", error);
    }
    return null;
  }
});

/**
 * Use at the top of protected pages / Server Actions.
 * Not logged in → /login. Wrong role → home page.
 * This is a UX guard; the backend must still check the JWT and role on every request.
 */
export async function requireUser(role?: Role): Promise<AuthUser> {
  const user = await getCurrentUser();
  if (!user) redirect("/login");
  if (role && user.role !== role) redirect("/");
  return user;
}
