import type { Metadata } from "next";
import { Suspense } from "react";

import { BookCatalog, BookCatalogSkeleton } from "@/features/books";

export const metadata: Metadata = {
  title: "Sách",
};

export default function BooksPage({ searchParams }: PageProps<"/books">) {
  return (
    <div className="mx-auto w-full max-w-6xl px-4 py-8 sm:px-6">
      {/* Filters come from the URL (request-time data) → stream the catalogue in */}
      <Suspense fallback={<BookCatalogSkeleton />}>
        <BookCatalog searchParams={searchParams} />
      </Suspense>
    </div>
  );
}
