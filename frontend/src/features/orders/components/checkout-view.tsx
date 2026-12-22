"use client";

import Link from "next/link";
import { useActionState } from "react";
import type { ReactNode } from "react";

import { ArrowLeftIcon, ArrowRightIcon, LockIcon } from "@/components/ui/icons";
import { BookCover } from "@/features/books/client";
import { TotalsRows } from "@/features/cart";
import { formatPrice } from "@/lib/format";
import { useAuth } from "@/providers/auth-provider";
import { useCart } from "@/providers/cart-provider";
import { createOrder, type CheckoutState } from "../actions";

const initialState: CheckoutState = {};

const inputClass = (invalid?: boolean) =>
  `w-full rounded-md border bg-white px-3 py-2.5 text-sm text-ink outline-none transition placeholder:text-muted/70 focus:ring-2 ${
    invalid ? "border-red-500 focus:ring-red-500/15" : "border-line focus:border-brand focus:ring-brand/15"
  }`;

/** Must be inside <Suspense>: useAuth() suspends while the user loads (used to prefill the form). */
export function CheckoutView() {
  const user = useAuth();
  const { items, coupon, totals, ready } = useCart();
  const [state, formAction, pending] = useActionState(createOrder, initialState);

  if (!ready) return <div className="h-96 animate-pulse rounded-xl bg-white" aria-label="Đang tải" />;

  if (items.length === 0) {
    return (
      <div className="rounded-xl border border-line bg-white px-6 py-16 text-center">
        <p className="text-sm text-muted">Giỏ hàng đang trống, chưa có gì để thanh toán.</p>
        <Link href="/books" className="mt-4 inline-block text-sm font-semibold text-brand underline underline-offset-4">
          Khám phá sách
        </Link>
      </div>
    );
  }

  const v = state.values ?? {};
  const e = state.errors ?? {};

  return (
    <form action={formAction} className="grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_360px]" noValidate>
      <input type="hidden" name="items" value={JSON.stringify(items.map(({ bookId, quantity }) => ({ bookId, quantity })))} />
      <input type="hidden" name="couponCode" value={coupon?.code ?? ""} />

      <section className="rounded-xl border border-line bg-white p-6">
        <h2 className="font-semibold text-ink">Thông tin giao hàng</h2>

        <div className="mt-5 grid gap-4 sm:grid-cols-2">
          <Field label="Họ và tên" error={e.name}>
            <input name="name" autoComplete="name" defaultValue={v.name ?? user?.name} placeholder="Nguyễn Minh Anh" className={inputClass(!!e.name)} />
          </Field>
          <Field label="Số điện thoại" error={e.phone}>
            <input name="phone" type="tel" autoComplete="tel" defaultValue={v.phone} placeholder="09xx xxx xxx" className={inputClass(!!e.phone)} />
          </Field>
          <Field label="Email" error={e.email} wide>
            <input name="email" type="email" autoComplete="email" defaultValue={v.email ?? user?.email} placeholder="minhanh@email.com" className={inputClass(!!e.email)} />
          </Field>
          <Field label="Địa chỉ" error={e.address} wide>
            <input name="address" autoComplete="street-address" defaultValue={v.address} placeholder="Số nhà, tên đường, phường/xã, tỉnh/thành phố" className={inputClass(!!e.address)} />
          </Field>
          <Field label="Ghi chú (không bắt buộc)" wide>
            <textarea name="note" rows={3} defaultValue={v.note} placeholder="Ví dụ: giao giờ hành chính" className={`${inputClass()} resize-y`} />
          </Field>
        </div>
      </section>

      <aside className="flex flex-col gap-4 rounded-xl border border-line bg-white p-5 lg:sticky lg:top-4">
        <h2 className="font-semibold text-ink">Đơn hàng ({totals.itemCount} sản phẩm)</h2>

        <ul className="flex max-h-72 flex-col gap-3 overflow-y-auto">
          {items.map((item) => (
            <li key={item.bookId} className="flex items-center gap-3">
              <div className="w-10 shrink-0">
                <BookCover book={item} size="xs" static />
              </div>
              <div className="min-w-0 flex-1">
                <p className="line-clamp-2 text-xs font-medium text-ink">{item.title}</p>
                <p className="text-[11px] text-muted">SL: {item.quantity}</p>
              </div>
              <p className="text-xs font-semibold text-ink">{formatPrice(item.price * item.quantity)}</p>
            </li>
          ))}
        </ul>

        <div className="border-t border-line pt-4">
          <TotalsRows totals={totals} coupon={coupon} />
        </div>

        {state.formError && (
          <p role="alert" className="rounded-md bg-red-50 px-3 py-2 text-xs text-red-700">
            {state.formError}
          </p>
        )}

        <button
          type="submit"
          disabled={pending}
          className="flex items-center justify-center gap-2 rounded-md bg-brand py-3 text-sm font-semibold text-white transition-colors hover:bg-brand-hover disabled:opacity-60"
        >
          {pending ? "Đang tạo đơn hàng..." : (
            <>
              Tiếp tục đến Stripe <ArrowRightIcon size={16} />
            </>
          )}
        </button>

        <p className="flex items-start gap-1.5 text-[11px] text-muted">
          <LockIcon size={13} className="mt-px shrink-0" /> Bạn sẽ được chuyển sang trang thanh toán bảo mật của Stripe.
        </p>
        <p className="text-center text-[11px] text-muted">
          Bằng việc đặt hàng, bạn đồng ý với{" "}
          <Link href="/terms" className="text-brand underline">
            Điều khoản
          </Link>{" "}
          của Mộc Thư.
        </p>
        <Link href="/cart" className="flex items-center justify-center gap-1.5 text-xs font-medium text-ink hover:text-brand">
          <ArrowLeftIcon size={14} /> Quay lại giỏ hàng
        </Link>
      </aside>
    </form>
  );
}

function Field({ label, error, wide, children }: { label: string; error?: string; wide?: boolean; children: ReactNode }) {
  return (
    <label className={`flex flex-col gap-1.5 ${wide ? "sm:col-span-2" : ""}`}>
      <span className="text-xs font-semibold text-ink">{label}</span>
      {children}
      {error && <span className="text-xs text-red-700">{error}</span>}
    </label>
  );
}
