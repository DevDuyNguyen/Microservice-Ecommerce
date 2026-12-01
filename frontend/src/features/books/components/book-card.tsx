import Link from "next/link";

import { StarIcon } from "@/components/ui/icons";
import { formatCompact } from "@/lib/format";
import type { Book } from "../types";
import { BookCover } from "./book-cover";
import { BookPrice } from "./book-price";

type Props = {
  book: Book;
  /** row: fixed width for horizontal scroll rows; grid: fills its grid cell */
  variant?: "row" | "grid";
};

export function BookCard({ book, variant = "row" }: Props) {
  const width = variant === "row" ? "w-36 shrink-0 snap-start sm:w-40" : "w-full";

  return (
    <Link href={`/books/${book.id}`} className={`group flex flex-col ${width}`}>
      <BookCover book={book} />
      <h3 className="mt-3 line-clamp-2 text-sm font-medium text-ink group-hover:text-brand">{book.title}</h3>
      <p className="mt-0.5 truncate text-xs text-muted">{book.author}</p>
      <p className="mt-1 flex items-center gap-1 text-[11px] text-muted">
        <StarIcon size={11} className="text-amber-500" />
        {book.rating.toFixed(1)} · Đã bán {formatCompact(book.soldCount)}
      </p>
      <div className="mt-1">
        <BookPrice price={book.price} originalPrice={book.originalPrice} />
      </div>
    </Link>
  );
}
