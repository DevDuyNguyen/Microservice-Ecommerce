"use client";

import Link from "next/link";
import { usePathname, useRouter, useSearchParams } from "next/navigation";

import type { SubCategory } from "@/config/categories";
import { bookSortOptions, type BookSort } from "../types";

/** Build a /books URL from the current params with some keys changed (null = remove). Resets page. */
function useHrefWith() {
  const pathname = usePathname();
  const params = useSearchParams();
  return (changes: Record<string, string | null>) => {
    const next = new URLSearchParams(params);
    next.delete("page");
    for (const [k, v] of Object.entries(changes)) {
      if (v === null) next.delete(k);
      else next.set(k, v);
    }
    const qs = next.toString();
    return qs ? `${pathname}?${qs}` : pathname;
  };
}

export function SortSelect({ value }: { value: BookSort }) {
  const router = useRouter();
  const hrefWith = useHrefWith();

  return (
    <label className="flex items-center gap-2 text-xs text-muted">
      Sắp xếp
      <select
        value={value}
        onChange={(e) => router.push(hrefWith({ sort: e.target.value === "bestseller" ? null : e.target.value }))}
        className="rounded-md border border-line bg-white px-3 py-2 text-sm text-ink outline-none focus:border-brand"
      >
        {bookSortOptions.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
    </label>
  );
}

export function SubCategoryChips({ items, active }: { items: SubCategory[]; active?: string }) {
  const hrefWith = useHrefWith();
  const chip = (isActive: boolean) =>
    `rounded-full border px-3.5 py-1.5 text-xs transition-colors ${
      isActive ? "border-brand bg-brand font-medium text-white" : "border-line bg-white text-ink hover:border-brand hover:text-brand"
    }`;

  return (
    <div className="flex flex-wrap gap-2">
      <Link href={hrefWith({ sub: null })} className={chip(!active)} scroll={false}>
        Tất cả
      </Link>
      {items.map((s) => (
        <Link key={s.slug} href={hrefWith({ sub: s.slug })} className={chip(active === s.slug)} scroll={false}>
          {s.label}
        </Link>
      ))}
    </div>
  );
}
