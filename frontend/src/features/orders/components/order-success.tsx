import Link from "next/link";

import { CheckIcon } from "@/components/ui/icons";
import { BookCover } from "@/features/books/client";
import { TotalsRows } from "@/features/cart";
import { formatPrice } from "@/lib/format";
import { getOrder } from "../api/get-order";
import { ClearCart } from "./clear-cart";

type RawParams = Record<string, string | string[] | undefined>;

/** Step 3 "Hoàn tất": Stripe (or the mock) redirects here with ?order=<id>. */
export async function OrderSuccess({ searchParams }: { searchParams: Promise<RawParams> }) {
  const raw = (await searchParams).order;
  const orderId = Array.isArray(raw) ? raw[0] : raw;
  const order = orderId ? await getOrder(orderId) : null;

  if (!order) {
    return (
      <div className="rounded-xl border border-line bg-white px-6 py-16 text-center">
        <h1 className="font-serif text-2xl font-semibold text-ink">Không tìm thấy đơn hàng</h1>
        <p className="mt-2 text-sm text-muted">Đường dẫn không hợp lệ hoặc đơn hàng đã hết hạn.</p>
        <Link href="/" className="mt-6 inline-block text-sm font-semibold text-brand underline underline-offset-4">
          Về trang chủ
        </Link>
      </div>
    );
  }

  return (
    <div className="mx-auto flex max-w-2xl flex-col gap-6">
      <ClearCart />

      <div className="flex flex-col items-center rounded-xl border border-line bg-white px-6 py-10 text-center">
        <span className="flex size-14 items-center justify-center rounded-full bg-green-100 text-green-700">
          <CheckIcon size={28} strokeWidth={2.5} />
        </span>
        <h1 className="mt-4 font-serif text-3xl font-semibold text-ink">Đặt hàng thành công!</h1>
        <p className="mt-2 text-sm text-muted">
          Cảm ơn {order.customer.name}. Mã đơn hàng của bạn là{" "}
          <strong className="font-semibold text-brand">#{order.id}</strong>.
        </p>
        <p className="mt-1 text-xs text-muted">Xác nhận đơn hàng đã được gửi tới {order.customer.email}.</p>
      </div>

      <div className="grid gap-6 rounded-xl border border-line bg-white p-6 sm:grid-cols-2">
        <section>
          <h2 className="text-sm font-semibold text-ink">Giao tới</h2>
          <address className="mt-2 text-xs leading-relaxed text-muted not-italic">
            <span className="font-medium text-ink">{order.customer.name}</span>
            <br />
            {order.customer.phone}
            <br />
            {order.customer.address}
            {order.customer.note && (
              <>
                <br />
                Ghi chú: {order.customer.note}
              </>
            )}
          </address>
        </section>

        <section>
          <h2 className="text-sm font-semibold text-ink">Sản phẩm</h2>
          <ul className="mt-2 flex flex-col gap-2.5">
            {order.items.map((item) => (
              <li key={item.bookId} className="flex items-center gap-3">
                <div className="w-8 shrink-0">
                  <BookCover book={item} size="xs" static />
                </div>
                <p className="min-w-0 flex-1 truncate text-xs text-ink">
                  {item.title} <span className="text-muted">× {item.quantity}</span>
                </p>
                <p className="text-xs font-medium text-ink">{formatPrice(item.price * item.quantity)}</p>
              </li>
            ))}
          </ul>
        </section>

        <div className="border-t border-line pt-4 sm:col-span-2">
          <TotalsRows totals={order.totals} coupon={order.coupon} />
        </div>
      </div>

      <div className="flex flex-wrap justify-center gap-3">
        <Link href="/books" className="rounded-md bg-brand px-6 py-2.5 text-sm font-semibold text-white hover:bg-brand-hover">
          Tiếp tục mua sắm
        </Link>
        <Link href="/" className="rounded-md border border-line bg-white px-6 py-2.5 text-sm font-semibold text-ink hover:bg-cream">
          Về trang chủ
        </Link>
      </div>
    </div>
  );
}
