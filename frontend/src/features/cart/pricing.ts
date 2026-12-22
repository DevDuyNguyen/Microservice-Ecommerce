import type { Coupon } from "./types";

/** Pure pricing rules shared by the cart UI, checkout UI and the mock backend. */

export const FREE_SHIPPING_THRESHOLD = 250_000;
export const SHIPPING_FEE = 25_000;

export type Totals = {
  itemCount: number;
  subtotal: number;
  discount: number;
  shipping: number;
  total: number;
  /** How much more to buy to get free shipping (0 = already free) */
  remainingForFreeShipping: number;
};

export function calcTotals(
  items: { price: number; quantity: number }[],
  coupon?: Coupon | null,
): Totals {
  const itemCount = items.reduce((sum, i) => sum + i.quantity, 0);
  const subtotal = items.reduce((sum, i) => sum + i.price * i.quantity, 0);

  let discount = 0;
  if (coupon && subtotal > 0) {
    discount =
      coupon.type === "percent" ? Math.round((subtotal * coupon.value) / 100) : Math.min(coupon.value, subtotal);
  }

  const shipping = subtotal === 0 || subtotal >= FREE_SHIPPING_THRESHOLD ? 0 : SHIPPING_FEE;

  return {
    itemCount,
    subtotal,
    discount,
    shipping,
    total: subtotal - discount + shipping,
    remainingForFreeShipping: Math.max(0, FREE_SHIPPING_THRESHOLD - subtotal),
  };
}
