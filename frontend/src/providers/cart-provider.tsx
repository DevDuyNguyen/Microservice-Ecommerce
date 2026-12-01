"use client";

import { createContext, use, useMemo, useSyncExternalStore } from "react";
import type { ReactNode } from "react";

import { calcTotals, type Totals } from "@/features/cart/pricing";
import type { CartItem, Coupon } from "@/features/cart/types";

const STORAGE_KEY = "bookstore.cart.v2";

type CartState = { items: CartItem[]; coupon: Coupon | null };
const EMPTY: CartState = { items: [], coupon: null };

/* ---------- tiny localStorage store (shared across tabs) ---------- */

const listeners = new Set<() => void>();
let cachedRaw: string | null = null;
let cachedState: CartState = EMPTY;

function readState(): CartState {
  const raw = localStorage.getItem(STORAGE_KEY);
  if (raw !== cachedRaw) {
    cachedRaw = raw;
    try {
      const parsed = raw ? (JSON.parse(raw) as Partial<CartState>) : null;
      cachedState = parsed ? { items: parsed.items ?? [], coupon: parsed.coupon ?? null } : EMPTY;
    } catch {
      cachedState = EMPTY;
    }
  }
  return cachedState; // same reference while unchanged → no extra re-renders
}

function writeState(next: CartState) {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
  listeners.forEach((notify) => notify());
}

function subscribe(notify: () => void) {
  listeners.add(notify);
  const onStorage = (e: StorageEvent) => e.key === STORAGE_KEY && notify();
  window.addEventListener("storage", onStorage); // sync with other tabs
  return () => {
    listeners.delete(notify);
    window.removeEventListener("storage", onStorage);
  };
}

const noopSubscribe = () => () => {};

/* ---------- actions ---------- */

const MAX_QUANTITY = 99;
const clampQty = (q: number) => Math.max(1, Math.min(MAX_QUANTITY, Math.floor(q)));

const actions = {
  addItem(item: Omit<CartItem, "quantity">, quantity = 1) {
    const state = readState();
    const existing = state.items.find((i) => i.bookId === item.bookId);
    const items = existing
      ? state.items.map((i) =>
          i.bookId === item.bookId ? { ...i, ...item, quantity: clampQty(i.quantity + quantity) } : i,
        )
      : [...state.items, { ...item, quantity: clampQty(quantity) }];
    writeState({ ...state, items });
  },
  updateQuantity(bookId: string, quantity: number) {
    const state = readState();
    const items =
      quantity <= 0
        ? state.items.filter((i) => i.bookId !== bookId)
        : state.items.map((i) => (i.bookId === bookId ? { ...i, quantity: clampQty(quantity) } : i));
    writeState({ ...state, items });
  },
  removeItem(bookId: string) {
    const state = readState();
    writeState({ ...state, items: state.items.filter((i) => i.bookId !== bookId) });
  },
  applyCoupon(coupon: Coupon | null) {
    writeState({ ...readState(), coupon });
  },
  clear() {
    writeState(EMPTY);
  },
};

/* ---------- context ---------- */

type CartContextValue = CartState &
  typeof actions & {
    totals: Totals;
    /** false during SSR / first paint: localStorage not read yet → show a skeleton, not "empty cart" */
    ready: boolean;
  };

const CartContext = createContext<CartContextValue | null>(null);

/**
 * Guest cart kept in localStorage. Server render always sees an empty cart,
 * the real content appears after hydration (no hydration mismatch).
 * TODO: when the backend has a cart-service, sync items after login.
 */
export function CartProvider({ children }: { children: ReactNode }) {
  const state = useSyncExternalStore(subscribe, readState, () => EMPTY);
  const ready = useSyncExternalStore(noopSubscribe, () => true, () => false);

  const value = useMemo<CartContextValue>(
    () => ({ ...state, ...actions, totals: calcTotals(state.items, state.coupon), ready }),
    [state, ready],
  );

  return <CartContext value={value}>{children}</CartContext>;
}

export function useCart(): CartContextValue {
  const ctx = use(CartContext);
  if (!ctx) throw new Error("useCart must be used within <CartProvider>");
  return ctx;
}
