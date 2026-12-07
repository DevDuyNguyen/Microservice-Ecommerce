import "server-only";

import { apiFetch } from "@/lib/api-client";
import type { Paginated } from "@/types/api";
import type { User } from "../types";

/** Calls auth-service via the gateway: GET /api/users (ADMIN only → send the JWT). */
export function getUsers(page = 1) {
  return apiFetch<Paginated<User>>(`/api/users?page=${page}`, { auth: true });
}
