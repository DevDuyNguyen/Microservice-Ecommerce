// Public API of the cart feature. Cart state/hook lives in "@/providers/cart-provider" (useCart).
export { validateCoupon } from "./actions";
export { CartBadge } from "./components/cart-badge";
export { CartView } from "./components/cart-view";
export { TotalsRows } from "./components/totals-rows";
export { calcTotals, FREE_SHIPPING_THRESHOLD, SHIPPING_FEE, type Totals } from "./pricing";
export type { CartItem, Coupon } from "./types";
