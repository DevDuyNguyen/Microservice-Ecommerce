import type { Metadata } from "next";
import { Suspense } from "react";

import { BookDetailSkeleton, BookDetailView, getBook } from "@/features/books";

export async function generateMetadata({ params }: PageProps<"/books/[id]">): Promise<Metadata> {
  const book = await getBook((await params).id);
  return { title: book.title, description: `${book.title} — ${book.author}. Mua sách tại Mộc Thư.` };
}

export default function BookPage({ params }: PageProps<"/books/[id]">) {
  return (
    <div className="mx-auto w-full max-w-6xl px-4 py-8 sm:px-6">
      <Suspense fallback={<BookDetailSkeleton />}>
        <BookDetailView params={params} />
      </Suspense>
    </div>
  );
}
