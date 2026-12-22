"use client";

import { useEffect } from "react";

import { useCart } from "@/providers/cart-provider";

/** Empties the cart once the order is confirmed (rendered on the success page). */
export function ClearCart() {
  const { clear } = useCart();
  useEffect(() => {
    clear();
  }, [clear]);
  return null;
}
