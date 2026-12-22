"use client";

import { createContext, use } from "react";
import type { ReactNode } from "react";

import type { AuthUser } from "@/features/auth/types";

const AuthContext = createContext<Promise<AuthUser | null> | null>(null);

/**
 * Receives the current-user Promise started on the server (NOT awaited),
 * so the page shell renders immediately and only consumers wait for it.
 */
export function AuthProvider({
  userPromise,
  children,
}: {
  userPromise: Promise<AuthUser | null>;
  children: ReactNode;
}) {
  return <AuthContext value={userPromise}>{children}</AuthContext>;
}

/**
 * Current user, or null if not logged in.
 * Suspends: the calling component must sit inside <Suspense>.
 * For UI only (show/hide buttons) — real authorization happens on the server/backend.
 */
export function useAuth(): AuthUser | null {
  const userPromise = use(AuthContext);
  if (!userPromise) throw new Error("useAuth must be used within <AuthProvider>");
  return use(userPromise);
}
