import { connection } from "next/server";
import { Suspense } from "react";

import { getBooks } from "../api/get-books";
import type { BookSort } from "../types";
import { BookRow, BookRowList, BookRowSkeleton } from "./book-row";

type Props = { title: string; sort: BookSort; pageSize?: number };

/** A titled book row that loads its own data and streams in (skeleton while loading). */
export function BookSection({ title, sort, pageSize = 12 }: Props) {
  return (
    <BookRow title={title}>
      <Suspense fallback={<BookRowSkeleton />}>
        <BookSectionData sort={sort} pageSize={pageSize} />
      </Suspense>
    </BookRow>
  );
}

async function BookSectionData({ sort, pageSize }: { sort: BookSort; pageSize: number }) {
  await connection(); // fetch at request time, never at build time
  const books = await getBooks({ sort, pageSize }).then(
    (res) => res.items,
    (error) => {
      console.error(`[books] load "${sort}" failed:`, error);
      return null;
    },
  );

  if (!books) {
    return <p className="text-sm text-muted">Không tải được danh sách sách. Vui lòng thử lại sau.</p>;
  }
  return <BookRowList books={books} />;
}
