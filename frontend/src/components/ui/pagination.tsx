import Link from "next/link";

import { ChevronLeftIcon, ChevronRightIcon } from "@/components/ui/icons";

type Props = {
  page: number;
  totalPages: number;
  /** Builds the link for a page number (keeps other query params) */
  hrefFor: (page: number) => string;
};

/** 1 2 3 … 10  Tiếp → — shows first, last, and 1 page around the current one. */
export function Pagination({ page, totalPages, hrefFor }: Props) {
  if (totalPages <= 1) return null;

  const pages: (number | "…")[] = [];
  for (let p = 1; p <= totalPages; p++) {
    if (p === 1 || p === totalPages || Math.abs(p - page) <= 1) pages.push(p);
    else if (pages.at(-1) !== "…") pages.push("…");
  }

  const base = "flex h-9 min-w-9 items-center justify-center rounded-md px-3 text-sm transition-colors";

  return (
    <nav aria-label="Phân trang" className="flex items-center justify-center gap-1.5">
      {page > 1 && (
        <Link href={hrefFor(page - 1)} className={`${base} gap-1 border border-line bg-white hover:border-brand`}>
          <ChevronLeftIcon size={14} /> Trước
        </Link>
      )}
      {pages.map((p, i) =>
        p === "…" ? (
          <span key={`gap-${i}`} className="px-1 text-muted">
            …
          </span>
        ) : (
          <Link
            key={p}
            href={hrefFor(p)}
            aria-current={p === page ? "page" : undefined}
            className={`${base} ${p === page ? "bg-brand font-semibold text-white" : "border border-line bg-white hover:border-brand"}`}
          >
            {p}
          </Link>
        ),
      )}
      {page < totalPages && (
        <Link href={hrefFor(page + 1)} className={`${base} gap-1 border border-line bg-white hover:border-brand`}>
          Tiếp <ChevronRightIcon size={14} />
        </Link>
      )}
    </nav>
  );
}
