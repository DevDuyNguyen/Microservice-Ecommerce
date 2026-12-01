"use server";

import { redirect } from "next/navigation";

import { apiFetch } from "@/lib/api-client";
import { ApiError } from "@/types/api";
import type { CreateOrderRequest, CreateOrderResponse, ShippingInfo } from "./types";

type Field = keyof ShippingInfo;

export type CheckoutState = {
  errors?: Partial<Record<Field, string>>;
  formError?: string;
  values?: Partial<ShippingInfo>;
};

const PHONE_RE = /^(0|\+84)\d{9,10}$/;
const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

function parseItems(raw: FormDataEntryValue | null): CreateOrderRequest["items"] {
  try {
    const parsed = JSON.parse(String(raw ?? "[]")) as { bookId: unknown; quantity: unknown }[];
    return parsed
      .filter((i) => typeof i.bookId === "string" && Number.isInteger(i.quantity) && (i.quantity as number) > 0)
      .map((i) => ({ bookId: i.bookId as string, quantity: Math.min(99, i.quantity as number) }));
  } catch {
    return [];
  }
}

/**
 * Validates the shipping form, then calls order-service via the gateway: POST /api/orders.
 * The backend creates the order + a Stripe Checkout session and returns its URL; we redirect there.
 * (Mock: checkoutUrl points straight to /checkout/success.)
 */
export async function createOrder(_prev: CheckoutState, formData: FormData): Promise<CheckoutState> {
  const values: ShippingInfo = {
    name: String(formData.get("name") ?? "").trim(),
    phone: String(formData.get("phone") ?? "").replace(/[\s.-]/g, ""),
    email: String(formData.get("email") ?? "").trim(),
    address: String(formData.get("address") ?? "").trim(),
    note: String(formData.get("note") ?? "").trim() || undefined,
  };

  const errors: CheckoutState["errors"] = {};
  if (values.name.length < 2) errors.name = "Vui lòng nhập họ và tên.";
  if (!PHONE_RE.test(values.phone)) errors.phone = "Số điện thoại không hợp lệ (vd: 0912345678).";
  if (!EMAIL_RE.test(values.email)) errors.email = "Email không hợp lệ.";
  if (values.address.length < 10) errors.address = "Vui lòng nhập địa chỉ đầy đủ (số nhà, đường, phường, tỉnh/thành).";
  if (Object.keys(errors).length > 0) return { errors, values };

  const items = parseItems(formData.get("items"));
  if (items.length === 0) return { formError: "Giỏ hàng đang trống.", values };

  const body: CreateOrderRequest = {
    customer: values,
    items,
    couponCode: String(formData.get("couponCode") ?? "") || undefined,
  };

  let result: CreateOrderResponse;
  try {
    // auth: true → order is linked to the account when logged in; guests can still check out.
    result = await apiFetch<CreateOrderResponse>("/api/orders", { method: "POST", body, auth: true });
  } catch (error) {
    const formError =
      error instanceof ApiError && error.status === 400
        ? "Một số sản phẩm trong giỏ không còn hợp lệ. Vui lòng kiểm tra lại giỏ hàng."
        : "Không tạo được đơn hàng lúc này. Vui lòng thử lại sau.";
    return { formError, values };
  }

  redirect(result.checkoutUrl); // outside try/catch: redirect() works by throwing
}
