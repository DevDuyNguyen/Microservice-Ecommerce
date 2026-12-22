"use client";

import Link from "next/link";

import { headerActionClass } from "@/components/layout/styles";
import { BagIcon } from "@/components/ui/icons";
import { useCart } from "@/providers/cart-provider";

export function CartBadge() {
  const { totals } = useCart();
  const totalQuantity = totals.itemCount;

  return (
    <Link href="/cart" className={headerActionClass}>
      <BagIcon />
      Giỏ hàng{totalQuantity > 0 && ` (${totalQuantity})`}
    </Link>
  );
}
