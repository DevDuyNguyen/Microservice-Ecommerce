import "server-only";

import { apiFetch } from "@/lib/api-client";
import { ApiError } from "@/types/api";
import type { Order } from "../types";

/** GET /api/orders/:id — null when not found. */
export async function getOrder(id: string): Promise<Order | null> {
  try {
    return await apiFetch<Order>(`/api/orders/${encodeURIComponent(id)}`, { auth: true });
  } catch (error) {
    if (error instanceof ApiError && (error.status === 404 || error.status === 403)) return null;
    throw error;
  }
}
