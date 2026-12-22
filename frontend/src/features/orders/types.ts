import type { Totals } from "@/features/cart/pricing";
import type { Coupon } from "@/features/cart/types";

export type ShippingInfo = {
  name: string;
  phone: string;
  email: string;
  address: string;
  note?: string;
};

export type OrderItem = {
  bookId: string;
  title: string;
  author: string;
  price: number;
  coverColor: string;
  quantity: number;
};

export type OrderStatus = "PENDING_PAYMENT" | "PAID" | "SHIPPING" | "COMPLETED" | "CANCELLED";

export type Order = {
  id: string;
  /** ISO date */
  createdAt: string;
  status: OrderStatus;
  customer: ShippingInfo;
  items: OrderItem[];
  coupon?: Coupon;
  totals: Totals;
};

/** Body sent to POST /api/orders. Only ids + quantities: the server decides prices. */
export type CreateOrderRequest = {
  customer: ShippingInfo;
  items: { bookId: string; quantity: number }[];
  couponCode?: string;
};

/** Response of POST /api/orders. checkoutUrl = Stripe Checkout page (mock: our success page). */
export type CreateOrderResponse = {
  orderId: string;
  checkoutUrl: string;
};
