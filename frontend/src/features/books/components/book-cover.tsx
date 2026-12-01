import type { Book } from "../types";

type Props = {
  book: Pick<Book, "title" | "author" | "coverColor">;
  /** sm: cards / thumbnails, lg: detail page */
  size?: "xs" | "sm" | "lg";
  /** Disable the hover lift (e.g. on the detail page) */
  static?: boolean;
};

const titleSize = { xs: "text-[7px] px-1.5 pt-1.5", sm: "text-[15px] px-4 pt-3", lg: "text-4xl px-8 pt-8" };
const authorSize = { xs: "hidden", sm: "text-[10px] bottom-3 left-4", lg: "text-sm bottom-7 left-8" };

/** Typographic placeholder cover: colored board, serif title, author at the bottom, shaded spine. */
export function BookCover({ book, size = "sm", static: isStatic = false }: Props) {
  return (
    <div
      className={`relative aspect-[3/4] w-full overflow-hidden rounded-sm shadow-[0_6px_14px_-6px_rgba(43,33,28,0.45)] ${
        isStatic ? "" : "transition-transform duration-200 group-hover:-translate-y-1"
      }`}
      style={{ backgroundColor: book.coverColor }}
    >
      <span aria-hidden className="absolute inset-y-0 left-0 w-[4%] bg-gradient-to-r from-black/25 to-transparent" />
      <span aria-hidden className="absolute inset-y-0 left-[4%] w-px bg-white/15" />
      <p className={`line-clamp-4 font-serif leading-snug font-semibold text-white ${titleSize[size]}`}>{book.title}</p>
      <p className={`absolute right-3 truncate font-medium text-white/85 ${authorSize[size]}`}>{book.author}</p>
    </div>
  );
}
