import "server-only";

import { cookies } from "next/headers";

import { env } from "@/config/env";

/** Default lifetime when the backend does not send Max-Age: 1 day. */
export const DEFAULT_MAX_AGE = 60 * 60 * 24;

/** Read the JWT from the httpOnly cookie. Works in Server Components, Server Actions and Route Handlers. */
export async function getAuthToken(): Promise<string | undefined> {
  return (await cookies()).get(env.authCookieName)?.value;
}

/**
 * Store the JWT. Only callable from a Server Action or Route Handler.
 * maxAge undefined → session cookie (deleted when the browser closes).
 */
export async function setAuthToken(token: string, maxAge?: number) {
  (await cookies()).set(env.authCookieName, token, {
    httpOnly: true, // JS in the browser can never read the token
    secure: env.isProduction,
    sameSite: "lax",
    path: "/",
    maxAge,
  });
}

/** Remove the JWT. Only callable from a Server Action or Route Handler. */
export async function clearAuthToken() {
  (await cookies()).delete(env.authCookieName);
}
