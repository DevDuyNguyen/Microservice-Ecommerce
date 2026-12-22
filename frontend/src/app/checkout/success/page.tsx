import type { Metadata } from "next";
import { Suspense } from "react";

import { CheckoutSteps, OrderSuccess } from "@/features/orders";

export const metadata: Metadata = {
  title: "Đặt hàng thành công",
};

/** Stripe's success_url should point here: /checkout/success?order={ORDER_ID} */
export default function CheckoutSuccessPage({ searchParams }: PageProps<"/checkout/success">) {
  return (
    <div className="flex-1 bg-cream">
      <div className="mx-auto flex w-full max-w-6xl flex-col gap-6 px-4 py-10 sm:px-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <h1 className="font-serif text-3xl font-semibold text-ink">Thanh toán</h1>
          <CheckoutSteps current={2} done />
        </div>
        <Suspense fallback={<div className="mx-auto h-80 w-full max-w-2xl animate-pulse rounded-xl bg-white" />}>
          <OrderSuccess searchParams={searchParams} />
        </Suspense>
      </div>
    </div>
  );
}
