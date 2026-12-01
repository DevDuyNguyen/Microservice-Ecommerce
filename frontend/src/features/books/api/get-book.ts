import "server-only";

import { notFound } from "next/navigation";
import { cache } from "react";

import { apiFetch } from "@/lib/api-client";
import { ApiError } from "@/types/api";
import type { Book, BookDetail } from "../types";

/**
 * GET /api/books/:id — 404 from the API becomes Next's notFound() page.
 * Wrapped in React `cache` so generateMetadata and the page share one request.
 */
export const getBook = cache(async (id: string): Promise<BookDetail> => {
  try {
    return await apiFetch<BookDetail>(`/api/books/${encodeURIComponent(id)}`);
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) notFound();
    throw error;
  }
});

/** GET /api/books/:id/related — "Độc giả cũng mua" */
export function getRelatedBooks(id: string, limit = 8) {
  return apiFetch<Book[]>(`/api/books/${encodeURIComponent(id)}/related?limit=${limit}`);
}
