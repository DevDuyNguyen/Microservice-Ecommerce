import Link from "next/link";
import { Suspense } from "react";

import { BookIcon, HeartIcon, SearchIcon, UserIcon } from "@/components/ui/icons";
import { AccountMenu } from "@/features/auth";
import { CartBadge } from "@/features/cart";
import { CategoryNav } from "./category-nav";
import { headerActionClass } from "./styles";

export function Header() {
  return (
    <header>
      <p className="bg-brand px-4 py-2 text-center text-xs font-medium text-white">
        Miễn phí giao hàng cho đơn từ 250.000đ · Thành viên Mộc Thư giảm thêm 10% · Đổi trả trong 30 ngày
      </p>

      <div className="border-b border-line bg-white">
        <div className="mx-auto flex max-w-6xl items-center gap-6 px-4 py-3 sm:px-6">
          <Link href="/" className="flex shrink-0 items-center gap-2 text-ink">
            <BookIcon size={22} />
            <span className="font-serif text-xl font-semibold">Mộc Thư</span>
          </Link>

          <form action="/books" className="relative hidden flex-1 md:block">
            <input
              name="q"
              type="search"
              placeholder="Tìm theo tên sách, tác giả hoặc ISBN..."
              aria-label="Tìm kiếm sách"
              className="w-full rounded-full border border-line bg-white py-2 pr-11 pl-4 text-sm outline-none placeholder:text-muted focus:border-brand"
            />
            <button
              type="submit"
              aria-label="Tìm kiếm"
              className="absolute top-1/2 right-1 flex size-8 -translate-y-1/2 items-center justify-center rounded-full bg-brand text-white hover:bg-brand-hover"
            >
              <SearchIcon size={16} />
            </button>
          </form>

          <div className="ml-auto flex items-center gap-5">
            {/* The user is read from the cookie at request time → streams in behind Suspense */}
            <Suspense
              fallback={
                <span className={headerActionClass}>
                  <UserIcon />
                  Tài khoản
                </span>
              }
            >
              <AccountMenu />
            </Suspense>
            <Link href="/wishlist" className={headerActionClass}>
              <HeartIcon />
              Yêu thích
            </Link>
            <CartBadge />
          </div>
        </div>
      </div>

      <CategoryNav />
    </header>
  );
}
