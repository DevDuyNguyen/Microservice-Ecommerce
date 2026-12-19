import Link from "next/link";

import { ChevronDownIcon } from "@/components/ui/icons";
import { categories, categoryHref } from "@/config/categories";

/**
 * Category bar with a dropdown of sub-categories under the hovered item.
 * Pure CSS (group-hover), no client JS:
 *  - mouse: opens on hover, the pt-1 bridge keeps it open while moving down into the panel
 *  - keyboard: opens while a link inside has :focus-visible (Tab through items)
 * On small screens the bar scrolls horizontally and items are plain links (no hover on touch).
 */
export function CategoryNav() {
  return (
    <nav aria-label="Danh mục sách" className="relative z-30 border-b border-line bg-cream">
      <ul className="scrollbar-thin mx-auto flex max-w-6xl gap-6 overflow-x-auto px-4 text-[13px] whitespace-nowrap sm:px-6 md:overflow-visible">
        {categories.map((c) => (
          <li key={c.slug} className="group relative">
            <Link
              href={categoryHref(c.slug)}
              className={`flex items-center gap-1 py-2.5 transition-colors group-hover:text-brand ${
                c.highlight ? "font-medium text-brand" : "text-ink"
              }`}
            >
              {c.label}
              {c.children && (
                <ChevronDownIcon
                  size={12}
                  className="hidden opacity-50 transition-transform group-hover:rotate-180 md:block"
                />
              )}
            </Link>

            {/* underline indicator for the hovered item */}
            <span className="absolute inset-x-0 bottom-0 h-0.5 scale-x-0 bg-brand transition-transform group-hover:scale-x-100" />

            {c.children && (
              <div className="invisible absolute top-full left-0 hidden pt-1 opacity-0 transition duration-150 group-hover:visible group-hover:opacity-100 group-has-[:focus-visible]:visible group-has-[:focus-visible]:opacity-100 md:block">
                <ul className="w-56 rounded-md border border-line bg-white py-2 shadow-lg">
                  {c.children.map((sub) => (
                    <li key={sub.slug}>
                      <Link
                        href={categoryHref(c.slug, sub.slug)}
                        className="block px-4 py-1.5 text-[13px] text-ink hover:bg-cream hover:text-brand"
                      >
                        {sub.label}
                      </Link>
                    </li>
                  ))}
                  <li className="mt-1 border-t border-line pt-1">
                    <Link
                      href={categoryHref(c.slug)}
                      className="block px-4 py-1.5 text-xs font-medium text-brand hover:underline"
                    >
                      Xem tất cả {c.label} →
                    </Link>
                  </li>
                </ul>
              </div>
            )}
          </li>
        ))}
      </ul>
    </nav>
  );
}
