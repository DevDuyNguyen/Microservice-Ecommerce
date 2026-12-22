"use server";

import { apiFetch } from "@/lib/api-client";
import { ApiError } from "@/types/api";
import type { Coupon } from "./types";

export type CouponResult = { coupon: Coupon; error?: never } | { coupon?: never; error: string };

/** Calls promotion-service via the gateway: POST /api/coupons/validate */
export async function validateCoupon(code: string): Promise<CouponResult> {
  const clean = code.trim().toUpperCase();
  if (!clean) return { error: "Vui lòng nhập mã giảm giá." };
  if (clean.length > 32) return { error: "Mã giảm giá không hợp lệ." };

  try {
    const coupon = await apiFetch<Coupon>("/api/coupons/validate", { method: "POST", body: { code: clean } });
    return { coupon };
  } catch (error) {
    if (error instanceof ApiError && (error.status === 404 || error.status === 400)) {
      return { error: "Mã giảm giá không tồn tại hoặc đã hết hạn." };
    }
    return { error: "Không kiểm tra được mã lúc này. Thử lại sau." };
  }
}
