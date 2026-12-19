import Link from "next/link";
import { Suspense } from "react";

import { Breadcrumb } from "@/components/ui/breadcrumb";
import { RefreshIcon, ShieldIcon, TruckIcon } from "@/components/ui/icons";
import { RatingStars } from "@/components/ui/rating-stars";
import { categoryHref, findCategory } from "@/config/categories";
import { formatNumber } from "@/lib/format";
import { getBook, getRelatedBooks } from "../api/get-book";
import { BookGallery } from "./book-gallery";
import { BookPrice } from "./book-price";
import { BookRow, BookRowList, BookRowSkeleton } from "./book-row";
import { PurchasePanel } from "./purchase-panel";

/** Full /books/[id] content. */
export async function BookDetailView({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  const book = await getBook(id);
  const cat = findCategory(book.category);

  const specs: [string, string][] = [
    ["Mã sản phẩm", book.sku],
    ["Nhà xuất bản", book.publisher],
    ["Năm xuất bản", String(book.publishYear)],
    ["Số trang", String(book.pages)],
    ["Kích thước", book.size],
    ["Hình thức", book.format],
    ["Ngôn ngữ", book.language],
    ["ISBN", book.isbn],
  ];

  const initials = book.author
    .split(" ")
    .filter(Boolean)
    .map((w) => w[0])
    .slice(0, 2)
    .join("")
    .toUpperCase();

  return (
    <div className="flex flex-col gap-12">
      <div className="flex flex-col gap-6">
        <Breadcrumb
          items={[
            { label: "Trang chủ", href: "/" },
            ...(cat ? [{ label: cat.label, href: categoryHref(cat.slug) }] : []),
            { label: book.title },
          ]}
        />

        <div className="grid gap-10 md:grid-cols-[minmax(0,5fr)_minmax(0,6fr)]">
          <BookGallery book={book} />

          <div className="flex flex-col gap-5">
            <div>
              <h1 className="font-serif text-4xl leading-tight font-semibold text-ink">{book.title}</h1>
              <p className="mt-2 text-sm text-muted">
                Tác giả:{" "}
                <Link href={`/books?q=${encodeURIComponent(book.author)}`} className="font-medium text-brand hover:underline">
                  {book.author}
                </Link>
              </p>
              <p className="mt-2 flex items-center gap-2 text-xs text-muted">
                <RatingStars rating={book.rating} />
                <span className="font-medium text-ink">{book.rating.toFixed(1)}</span>·
                <span>{formatNumber(book.reviewCount)} đánh giá</span>·
                <span>Đã bán {formatNumber(book.soldCount)}</span>
              </p>
            </div>

            <BookPrice price={book.price} originalPrice={book.originalPrice} size="lg" />

            <PurchasePanel book={book} />

            <ul className="flex flex-wrap gap-x-5 gap-y-2 border-t border-line pt-4 text-xs text-muted">
              <li className="flex items-center gap-1.5">
                <TruckIcon size={15} className="text-brand" /> Miễn phí giao hàng từ 250.000đ
              </li>
              <li className="flex items-center gap-1.5">
                <RefreshIcon size={15} className="text-brand" /> Đổi trả trong 30 ngày
              </li>
              <li className="flex items-center gap-1.5">
                <ShieldIcon size={15} className="text-brand" /> Sách chính hãng
              </li>
            </ul>
          </div>
        </div>
      </div>

      <div className="grid gap-8 md:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
        <section>
          <h2 className="font-serif text-2xl font-semibold text-ink">Giới thiệu sách</h2>
          <div className="mt-4 flex flex-col gap-3 text-sm leading-relaxed text-ink/85">
            {book.description.split("\n\n").map((p, i) => (
              <p key={i}>{p}</p>
            ))}
          </div>
        </section>

        <aside className="h-fit rounded-xl border border-line bg-cream/60 p-5">
          <h2 className="text-sm font-semibold text-ink">Thông tin chi tiết</h2>
          <dl className="mt-3 divide-y divide-line text-xs">
            {specs.map(([k, v]) => (
              <div key={k} className="flex justify-between gap-4 py-2">
                <dt className="text-muted">{k}</dt>
                <dd className="text-right font-medium text-ink">{v}</dd>
              </div>
            ))}
          </dl>
        </aside>
      </div>

      <section className="flex gap-5 rounded-xl bg-cream p-6">
        <span className="flex size-14 shrink-0 items-center justify-center rounded-full bg-brand font-serif text-lg font-semibold text-white">
          {initials}
        </span>
        <div>
          <h2 className="font-serif text-lg font-semibold text-ink">Về tác giả {book.author}</h2>
          <p className="mt-1.5 text-sm leading-relaxed text-ink/80">{book.authorBio}</p>
        </div>
      </section>

      <BookRow title="Độc giả cũng mua">
        <Suspense fallback={<BookRowSkeleton />}>
          <RelatedBooks id={book.id} />
        </Suspense>
      </BookRow>
    </div>
  );
}

async function RelatedBooks({ id }: { id: string }) {
  const books = await getRelatedBooks(id).catch(() => []);
  return <BookRowList books={books} />;
}

export function BookDetailSkeleton() {
  return (
    <div className="grid gap-10 md:grid-cols-[5fr_6fr]" aria-label="Đang tải">
      <div className="aspect-square animate-pulse rounded-xl bg-cream" />
      <div className="flex flex-col gap-4">
        <div className="h-10 w-3/4 animate-pulse rounded bg-cream-dark" />
        <div className="h-4 w-1/3 animate-pulse rounded bg-cream" />
        <div className="h-8 w-1/4 animate-pulse rounded bg-cream-dark" />
        <div className="h-10 w-2/3 animate-pulse rounded bg-cream" />
      </div>
    </div>
  );
}
