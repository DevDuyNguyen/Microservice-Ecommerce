"use server";

import { redirect } from "next/navigation";

import { env } from "@/config/env";
import { gatewayFetch } from "@/lib/api-client";
import { clearAuthToken, DEFAULT_MAX_AGE, getAuthToken, setAuthToken } from "@/lib/session";
import type { LoginState } from "./types";

/** Only allow redirects back into this site ("/orders"), never "//evil.com" or "https://...". */
function safeRedirectPath(value: FormDataEntryValue | null): string {
  const path = typeof value === "string" ? value : "";
  return path.startsWith("/") && !path.startsWith("//") ? path : "/";
}

/**
 * Pull the JWT out of the backend's Set-Cookie header (preferred),
 * or from a JSON body `{ accessToken }` / `{ token }` as a fallback.
 */
async function extractToken(res: Response): Promise<{ token: string; maxAge?: number } | null> {
  for (const header of res.headers.getSetCookie()) {
    const [pair, ...attrs] = header.split(";");
    const eq = pair.indexOf("=");
    if (pair.slice(0, eq).trim() !== env.authCookieName) continue;

    const maxAgeAttr = attrs.find((a) => a.trim().toLowerCase().startsWith("max-age="));
    const maxAge = maxAgeAttr ? Number(maxAgeAttr.split("=")[1]) : undefined;
    return { token: pair.slice(eq + 1).trim(), maxAge: Number.isFinite(maxAge) ? maxAge : undefined };
  }

  const data = (await res.json().catch(() => null)) as { accessToken?: string; token?: string } | null;
  const token = data?.accessToken ?? data?.token;
  return token ? { token } : null;
}

/** Calls auth-service via the gateway: POST /api/auth/login */
export async function login(_prev: LoginState, formData: FormData): Promise<LoginState> {
  const email = String(formData.get("email") ?? "").trim();
  const password = String(formData.get("password") ?? "");

  if (!email || !password) {
    return { error: "Vui lòng nhập email và mật khẩu.", email };
  }

  let res: Response;
  try {
    res = await gatewayFetch("/api/auth/login", { method: "POST", body: { email, password } });
  } catch {
    return { error: "Không kết nối được máy chủ. Thử lại sau.", email };
  }

  if (res.status === 400 || res.status === 401) {
    return { error: "Email hoặc mật khẩu không đúng.", email };
  }
  if (!res.ok) {
    return { error: `Đăng nhập thất bại (${res.status}).`, email };
  }

  const result = await extractToken(res);
  if (!result) {
    return { error: "Máy chủ không trả về token.", email };
  }

  // "Nhớ mật khẩu" checked → persistent cookie; unchecked → session cookie (gone when browser closes).
  const remember = formData.get("remember") === "on";
  await setAuthToken(result.token, remember ? (result.maxAge ?? DEFAULT_MAX_AGE) : undefined);
  redirect(safeRedirectPath(formData.get("next")));
}

/** Calls auth-service via the gateway: POST /api/auth/logout (best effort), then clears our cookie. */
export async function logout() {
  if (await getAuthToken()) {
    await gatewayFetch("/api/auth/logout", { method: "POST", auth: true }).catch(() => undefined);
  }
  await clearAuthToken();
  redirect("/");
}
