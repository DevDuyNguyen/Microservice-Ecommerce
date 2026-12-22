import { Breadcrumb, type Crumb } from "@/components/ui/breadcrumb";
import { Pagination } from "@/components/ui/pagination";
import { ALL_BOOKS_SLUG, categoryHref, findCategory } from "@/config/categories";
import { formatNumber } from "@/lib/format";
import { getBooks } from "../api/get-books";
import { bookSortOptions, type BookSort } from "../types";
import { BookCard } from "./book-card";
import { SortSelect, SubCategoryChips } from "./book-filters";

const PAGE_SIZE = 12;

type RawParams = Record<string, string | string[] | undefined>;

const first = (v: string | string[] | undefined) => (Array.isArray(v) ? v[0] : v) || undefined;

/** Turn untrusted URL params into safe, typed filters. */
function parseParams(raw: RawParams) {
  const sortRaw = first(raw.sort);
  const sort: BookSort = bookSortOptions.some((o) => o.value === sortRaw) ? (sortRaw as BookSort) : "bestseller";
  return {
    category: first(raw.category),
    sub: first(raw.sub),
    q: first(raw.q)?.trim().slice(0, 100),
    sort,
    page: Math.max(1, Math.floor(Number(first(raw.page))) || 1),
  };
}

/** /books content: breadcrumb, title, sort, sub-category chips, grid, pagination. */
export async function BookCatalog({ searchParams }: { searchParams: Promise<RawParams> }) {
  const { category, sub, q, sort, page } = parseParams(await searchParams);
  const cat = findCategory(category);
  const subLabel = cat?.children?.find((c) => c.slug === sub)?.label;

  const { items, total } = await getBooks({ category, sub, q, sort, page, pageSize: PAGE_SIZE });
  const totalPages = Math.ceil(total / PAGE_SIZE);

  const title = q ? `Kết quả cho “${q}”` : (subLabel ?? cat?.label ?? "Tất cả sách");
  const crumbs: Crumb[] = [{ label: "Trang chủ", href: "/" }, { label: "Sách", href: "/books" }];
  if (cat && cat.slug !== ALL_BOOKS_SLUG) crumbs.push({ label: cat.label, href: categoryHref(cat.slug) });
  if (subLabel) crumbs.push({ label: subLabel });
  crumbs.at(-1)!.href = undefined; // current page is not a link

  const hrefFor = (p: number) => {
    const params = new URLSearchParams();
    if (category) params.set("category", category);
    if (sub) params.set("sub", sub);
    if (q) params.set("q", q);
    if (sort !== "bestseller") params.set("sort", sort);
    if (p > 1) params.set("page", String(p));
    const qs = params.toString();
    return qs ? `/books?${qs}` : "/books";
  };

  const from = total === 0 ? 0 : (page - 1) * PAGE_SIZE + 1;
  const to = Math.min(page * PAGE_SIZE, total);

  return (
    <div className="flex flex-col gap-6">
      <Breadcrumb items={crumbs} />

      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="font-serif text-3xl font-semibold text-ink">{title}</h1>
          <p className="mt-1 text-xs text-muted">
            Hiển thị {from}–{to} trên {formatNumber(total)} đầu sách
          </p>
        </div>
        <SortSelect value={sort} />
      </div>

      {cat?.children && <SubCategoryChips items={cat.children} active={sub} />}

      {items.length === 0 ? (
        <p className="rounded-lg border border-dashed border-line py-16 text-center text-sm text-muted">
          Không tìm thấy sách phù hợp. Thử bỏ bớt bộ lọc hoặc tìm từ khóa khác.
        </p>
      ) : (
        <div className="grid grid-cols-2 gap-x-5 gap-y-8 sm:grid-cols-3 lg:grid-cols-4">
          {items.map((book) => (
            <BookCard key={book.id} book={book} variant="grid" />
          ))}
        </div>
      )}

      <div className="pt-4">
        <Pagination page={page} totalPages={totalPages} hrefFor={hrefFor} />
      </div>
    </div>
  );
}

export function BookCatalogSkeleton() {
  return (
    <div className="flex flex-col gap-6" aria-label="Đang tải">
      <div className="h-3 w-40 animate-pulse rounded bg-cream-dark" />
      <div className="h-8 w-56 animate-pulse rounded bg-cream-dark" />
      <div className="grid grid-cols-2 gap-x-5 gap-y-8 sm:grid-cols-3 lg:grid-cols-4">
        {Array.from({ length: 8 }, (_, i) => (
          <div key={i}>
            <div className="aspect-[3/4] animate-pulse rounded-sm bg-cream-dark" />
            <div className="mt-3 h-3.5 w-4/5 animate-pulse rounded bg-cream-dark" />
            <div className="mt-2 h-3 w-1/2 animate-pulse rounded bg-cream" />
          </div>
        ))}
      </div>
    </div>
  );
}
