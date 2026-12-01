import type { ReactNode } from "react";

import { getCurrentUser } from "@/features/auth";
import { AuthProvider } from "./auth-provider";
import { CartProvider } from "./cart-provider";
import { QueryProvider } from "./query-provider";
import { ToastProvider } from "./toast-provider";

/**
 * All app-wide providers, composed in one place.
 * Add new providers here — not in layout.tsx.
 * This is a Server Component: it starts loading the user and passes the Promise down.
 */
export function AppProviders({ children }: { children: ReactNode }) {
  const userPromise = getCurrentUser(); // do NOT await: keeps the page shell static & fast

  return (
    <QueryProvider>
      <AuthProvider userPromise={userPromise}>
        <CartProvider>
          <ToastProvider>{children}</ToastProvider>
        </CartProvider>
      </AuthProvider>
    </QueryProvider>
  );
}
