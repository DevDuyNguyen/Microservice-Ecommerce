import type { Metadata } from "next";

import { CartView } from "@/features/cart";

export const metadata: Metadata = {
  title: "Giỏ hàng",
};

export default function CartPage() {
  return (
    <div className="flex-1 bg-cream">
      <div className="mx-auto w-full max-w-6xl px-4 py-10 sm:px-6">
        <CartView />
      </div>
    </div>
  );
}
