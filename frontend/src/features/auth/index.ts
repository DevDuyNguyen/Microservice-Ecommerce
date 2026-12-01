// Public API of the auth feature. Import from "@/features/auth" in SERVER code only:
// this file re-exports server-only modules, so Client Components must import
// "@/providers/auth-provider" (useAuth) or "./actions" instead.
export { getCurrentUser, requireUser } from "./api/get-current-user";
export { login, logout } from "./actions";
export { LoginForm } from "./components/login-form";
export { AccountMenu } from "./components/account-menu";
export type { AuthUser, Role } from "./types";
