import type { ReactNode } from "react";

import type { Book } from "../types";
import { BookCard } from "./book-card";

/** Section title + horizontally scrollable row of books. */
export function BookRow({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-4">
      <div className="flex items-baseline justify-between gap-4">
        <h2 className="font-serif text-2xl font-semibold text-ink">{title}</h2>
        <span className="hidden text-xs text-muted sm:inline">Kéo ngang để xem thêm →</span>
      </div>
      {children}
    </section>
  );
}

export function BookRowList({ books }: { books: Book[] }) {
  if (books.length === 0) {
    return <p className="text-sm text-muted">Chưa có sách nào.</p>;
  }

  return (
    <div className="scrollbar-thin -mx-4 flex snap-x gap-5 overflow-x-auto px-4 pb-4 sm:mx-0 sm:px-0">
      {books.map((book) => (
        <BookCard key={book.id} book={book} />
      ))}
    </div>
  );
}

export function BookRowSkeleton() {
  return (
    <div className="flex gap-5 overflow-hidden pb-4" aria-label="Đang tải sách">
      {Array.from({ length: 6 }, (_, i) => (
        <div key={i} className="w-36 shrink-0 sm:w-40">
          <div className="aspect-[3/4] animate-pulse rounded-sm bg-cream-dark" />
          <div className="mt-3 h-3.5 w-4/5 animate-pulse rounded bg-cream-dark" />
          <div className="mt-2 h-3 w-1/2 animate-pulse rounded bg-cream" />
        </div>
      ))}
    </div>
  );
}
