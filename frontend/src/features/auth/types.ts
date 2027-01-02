export type Role = "CUSTOMER" | "ADMIN";

/** The logged-in user, as returned by GET /api/auth/me. Keep it narrow: no tokens, no passwords. */
export type AuthUser = {
  id: string;
  name: string;
  email: string;
  phone: string;
  address: string;
  role: Role;
};

/** State returned by the login Server Action to the form (useActionState). */
export type LoginState = {
  error?: string;
  email?: string;
};
