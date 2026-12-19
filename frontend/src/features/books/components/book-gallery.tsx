"use client";

import { useState } from "react";

import type { BookDetail } from "../types";
import { BookCover } from "./book-cover";

type View = "front" | "back" | "page";

const views: { id: View; label: string }[] = [
  { id: "front", label: "Bìa trước" },
  { id: "back", label: "Bìa sau" },
  { id: "page", label: "Trang mẫu" },
];

/** Big preview + 3 thumbnails. Placeholder visuals until real images (coverUrl, gallery[]) exist. */
export function BookGallery({ book }: { book: BookDetail }) {
  const [view, setView] = useState<View>("front");

  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-center justify-center rounded-xl bg-cream px-10 py-10 sm:px-16">
        <div className="w-full max-w-xs">
          <Preview book={book} view={view} size="lg" />
        </div>
      </div>

      <div className="flex justify-center gap-3" role="tablist" aria-label="Ảnh sách">
        {views.map((v) => (
          <button
            key={v.id}
            type="button"
            role="tab"
            aria-selected={view === v.id}
            aria-label={v.label}
            onClick={() => setView(v.id)}
            className={`w-14 rounded-sm p-0.5 ring-2 transition ${
              view === v.id ? "ring-brand" : "ring-transparent opacity-70 hover:opacity-100"
            }`}
          >
            <Preview book={book} view={v.id} size="xs" />
          </button>
        ))}
      </div>
    </div>
  );
}

function Preview({ book, view, size }: { book: BookDetail; view: View; size: "xs" | "lg" }) {
  if (view === "front") return <BookCover book={book} size={size} static />;

  const lg = size === "lg";
  const lines = (n: number, className: string) =>
    Array.from({ length: n }, (_, i) => (
      <span key={i} className={`block rounded-full ${className}`} style={{ width: `${70 + ((i * 37) % 30)}%` }} />
    ));

  if (view === "back") {
    return (
      <div className="relative flex aspect-[3/4] w-full flex-col overflow-hidden rounded-sm bg-[#e9dcc4] shadow-[0_6px_14px_-6px_rgba(43,33,28,0.45)]">
        <div className={`flex flex-col ${lg ? "gap-2.5 p-8" : "gap-1 p-1.5"}`}>
          {lg && <p className="mb-2 font-serif text-lg font-semibold text-ink">{book.title}</p>}
          {lines(lg ? 9 : 6, lg ? "h-1.5 bg-ink/15" : "h-0.5 bg-ink/20")}
        </div>
        <div className={`absolute bg-white ${lg ? "right-6 bottom-6 h-12 w-24 p-1.5" : "right-1 bottom-1 h-2.5 w-5 p-0.5"}`}>
          <div className="h-full w-full bg-[repeating-linear-gradient(90deg,#2b211c_0_1px,transparent_1px_3px)]" />
        </div>
      </div>
    );
  }

  return (
    <div className="aspect-[3/4] w-full overflow-hidden rounded-sm bg-white shadow-[0_6px_14px_-6px_rgba(43,33,28,0.45)]">
      <div className={`flex flex-col ${lg ? "gap-2.5 p-8" : "gap-1 p-1.5"}`}>
        {lg && <p className="mb-3 text-center font-serif text-sm text-muted italic">Chương 1</p>}
        {lines(lg ? 14 : 8, lg ? "h-1 bg-ink/12" : "h-0.5 bg-ink/15")}
      </div>
    </div>
  );
}
