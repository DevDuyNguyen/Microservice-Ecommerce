"use client";

import { useState, useTransition } from "react";

import { useCart } from "@/providers/cart-provider";
import { validateCoupon } from "../actions";

export function CouponForm() {
  const { coupon, applyCoupon } = useCart();
  const [code, setCode] = useState("");
  const [error, setError] = useState<string>();
  const [pending, startTransition] = useTransition();

  if (coupon) {
    return (
      <div className="flex items-center justify-between rounded-md border border-dashed border-green-600 bg-green-50 px-3 py-2 text-xs">
        <span>
          <strong className="text-green-800">{coupon.code}</strong>
          <span className="text-green-700"> · {coupon.label}</span>
        </span>
        <button type="button" onClick={() => applyCoupon(null)} className="font-medium text-muted hover:text-brand">
          Gỡ
        </button>
      </div>
    );
  }

  return (
    <form
      className="flex flex-col gap-1.5"
      onSubmit={(e) => {
        e.preventDefault();
        startTransition(async () => {
          const result = await validateCoupon(code);
          if (result.coupon) {
            applyCoupon(result.coupon);
            setCode("");
            setError(undefined);
          } else {
            setError(result.error);
          }
        });
      }}
    >
      <div className="flex gap-2">
        <input
          value={code}
          onChange={(e) => setCode(e.target.value)}
          placeholder="Nhập mã giảm giá"
          aria-label="Mã giảm giá"
          className="min-w-0 flex-1 rounded-md border border-line px-3 py-2 text-sm uppercase outline-none placeholder:normal-case focus:border-brand"
        />
        <button
          type="submit"
          disabled={pending}
          className="rounded-md border border-line px-4 text-sm font-medium text-ink hover:border-brand hover:text-brand disabled:opacity-50"
        >
          {pending ? "..." : "Áp dụng"}
        </button>
      </div>
      {error && <p className="text-xs text-red-700">{error}</p>}
    </form>
  );
}
