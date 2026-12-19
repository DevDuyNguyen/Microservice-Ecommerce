import "server-only";

import { apiFetch } from "@/lib/api-client";
import type { Paginated } from "@/types/api";
import type { Book, BookSort } from "../types";

export type GetBooksParams = {
  category?: string;
  sub?: string;
  q?: string;
  sort?: BookSort;
  page?: number;
  pageSize?: number;
};

/** Calls book-service via the gateway: GET /api/books?category=&sub=&q=&sort=&page=&pageSize= (public) */
export function getBooks({ sort = "bestseller", page = 1, pageSize = 12, ...filters }: GetBooksParams = {}) {
  const query = new URLSearchParams({ sort, page: String(page), pageSize: String(pageSize) });
  for (const [key, value] of Object.entries(filters)) {
    if (value) query.set(key, value);
  }
  return apiFetch<Paginated<Book>>(`/api/books?${query}`);
}
