"use client";

import Link from "next/link";

import { ArrowLeftIcon, BagIcon, LockIcon, RefreshIcon, TrashIcon } from "@/components/ui/icons";
import { QuantityStepper } from "@/components/ui/quantity-stepper";
import { BookCover } from "@/features/books/client";
import { formatPrice } from "@/lib/format";
import { useCart } from "@/providers/cart-provider";
import { FREE_SHIPPING_THRESHOLD } from "../pricing";
import { CouponForm } from "./coupon-form";
import { TotalsRows } from "./totals-rows";

export function CartView() {
  const { items, coupon, totals, ready, updateQuantity, removeItem } = useCart();

  if (!ready) return <CartSkeleton />;

  if (items.length === 0) {
    return (
      <div className="flex flex-col items-center gap-4 rounded-xl border border-line bg-white px-6 py-16 text-center">
        <BagIcon size={40} className="text-muted" />
        <h1 className="font-serif text-2xl font-semibold text-ink">Giỏ hàng đang trống</h1>
        <p className="text-sm text-muted">Hãy chọn vài cuốn sách bạn yêu thích nhé.</p>
        <Link href="/books" className="mt-2 rounded-md bg-brand px-6 py-2.5 text-sm font-semibold text-white hover:bg-brand-hover">
          Khám phá sách
        </Link>
      </div>
    );
  }

  const progress = Math.min(100, (totals.subtotal / FREE_SHIPPING_THRESHOLD) * 100);

  return (
    <div className="flex flex-col gap-6">
      <h1 className="font-serif text-3xl font-semibold text-ink">
        Giỏ hàng <span className="font-sans text-base font-normal text-muted">({totals.itemCount} sản phẩm)</span>
      </h1>

      <div className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_340px]">
        <div className="flex flex-col gap-3">
          <div className="rounded-xl border border-line bg-white p-4">
            <p className="text-xs text-ink">
              {totals.remainingForFreeShipping > 0 ? (
                <>
                  Mua thêm <strong className="text-brand">{formatPrice(totals.remainingForFreeShipping)}</strong> để được
                  miễn phí giao hàng.
                </>
              ) : (
                <strong className="text-green-700">Đơn hàng của bạn được miễn phí giao hàng!</strong>
              )}
            </p>
            <div className="mt-2.5 h-1.5 overflow-hidden rounded-full bg-cream-dark">
              <div className="h-full rounded-full bg-brand transition-all" style={{ width: `${progress}%` }} />
            </div>
          </div>

          <ul className="flex flex-col gap-3">
            {items.map((item) => (
              <li key={item.bookId} className="flex items-center gap-4 rounded-xl border border-line bg-white p-4">
                <Link href={`/books/${item.bookId}`} className="w-14 shrink-0">
                  <BookCover book={item} size="xs" static />
                </Link>

                <div className="min-w-0 flex-1">
                  <Link href={`/books/${item.bookId}`} className="line-clamp-2 text-sm font-semibold text-ink hover:text-brand">
                    {item.title}
                  </Link>
                  <p className="mt-0.5 truncate text-xs text-muted">
                    {item.author} · {item.format}
                  </p>
                  <p className="mt-1 text-xs text-muted">Đơn giá: {formatPrice(item.price)}</p>
                </div>

                <QuantityStepper
                  size="sm"
                  value={item.quantity}
                  onChange={(q) => updateQuantity(item.bookId, q)}
                  label={`Số lượng ${item.title}`}
                />

                <p className="hidden w-24 text-right text-sm font-semibold text-ink sm:block">
                  {formatPrice(item.price * item.quantity)}
                </p>

                <button
                  type="button"
                  onClick={() => removeItem(item.bookId)}
                  aria-label={`Xóa ${item.title} khỏi giỏ`}
                  className="flex size-8 items-center justify-center rounded-md text-muted hover:bg-cream hover:text-brand"
                >
                  <TrashIcon size={16} />
                </button>
              </li>
            ))}
          </ul>

          <Link href="/books" className="mt-2 flex items-center gap-1.5 text-xs font-medium text-ink hover:text-brand">
            <ArrowLeftIcon size={14} /> Tiếp tục mua sắm
          </Link>
        </div>

        <aside className="flex flex-col gap-4 rounded-xl border border-line bg-white p-5 lg:sticky lg:top-4">
          <h2 className="font-semibold text-ink">Tóm tắt đơn hàng</h2>
          <TotalsRows totals={totals} coupon={coupon} />
          <CouponForm />
          <Link
            href="/checkout"
            className="rounded-md bg-brand py-3 text-center text-sm font-semibold text-white transition-colors hover:bg-brand-hover"
          >
            Tiến hành thanh toán
          </Link>
          <p className="flex justify-center gap-4 text-[11px] text-muted">
            <span className="flex items-center gap-1">
              <LockIcon size={12} /> Thanh toán bảo mật
            </span>
            <span className="flex items-center gap-1">
              <RefreshIcon size={12} /> Đổi trả 30 ngày
            </span>
          </p>
        </aside>
      </div>
    </div>
  );
}

function CartSkeleton() {
  return (
    <div className="grid gap-6 lg:grid-cols-[1fr_340px]" aria-label="Đang tải giỏ hàng">
      <div className="flex flex-col gap-3">
        {Array.from({ length: 3 }, (_, i) => (
          <div key={i} className="h-24 animate-pulse rounded-xl bg-white" />
        ))}
      </div>
      <div className="h-72 animate-pulse rounded-xl bg-white" />
    </div>
  );
}
