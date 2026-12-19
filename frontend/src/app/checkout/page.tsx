import type { Metadata } from "next";
import { Suspense } from "react";

import { CheckoutSteps, CheckoutView } from "@/features/orders";

export const metadata: Metadata = {
  title: "Thanh toán",
};

export default function CheckoutPage() {
  return (
    <div className="flex-1 bg-cream">
      <div className="mx-auto flex w-full max-w-6xl flex-col gap-6 px-4 py-10 sm:px-6">
        <div className="flex flex-wrap items-center justify-between gap-4">
          <h1 className="font-serif text-3xl font-semibold text-ink">Thanh toán</h1>
          <CheckoutSteps current={1} />
        </div>
        {/* CheckoutView reads the logged-in user (to prefill) → suspends briefly */}
        <Suspense fallback={<div className="h-96 animate-pulse rounded-xl bg-white" />}>
          <CheckoutView />
        </Suspense>
      </div>
    </div>
  );
}
