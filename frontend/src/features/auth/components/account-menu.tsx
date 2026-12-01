"use client";

import Link from "next/link";

import { headerActionClass } from "@/components/layout/styles";
import { UserIcon } from "@/components/ui/icons";
import { useAuth } from "@/providers/auth-provider";
import { logout } from "../actions";

const itemClass = "block w-full px-4 py-2 text-left text-sm text-ink hover:bg-cream";

/** Header "Tài khoản". Must be inside <Suspense>: useAuth() suspends until the user is loaded. */
export function AccountMenu() {
  const user = useAuth();

  if (!user) {
    return (
      <Link href="/login" className={headerActionClass}>
        <UserIcon />
        Tài khoản
      </Link>
    );
  }

  // Dropdown opens on hover and on keyboard focus (focus-within), no JS state needed.
  return (
    <div className="group relative">
      <button type="button" className={headerActionClass} aria-haspopup="menu">
        <UserIcon />
        <span className="max-w-20 truncate">{user.name.split(" ").at(-1)}</span>
      </button>

      <div className="invisible absolute right-0 z-40 pt-2 opacity-0 transition group-focus-within:visible group-focus-within:opacity-100 group-hover:visible group-hover:opacity-100">
        <div role="menu" className="w-52 overflow-hidden rounded-md border border-line bg-white py-1 shadow-lg">
          <div className="border-b border-line px-4 py-2">
            <p className="truncate text-sm font-medium text-ink">{user.name}</p>
            <p className="truncate text-xs text-muted">{user.email}</p>
          </div>
          <Link href="/account" className={itemClass} role="menuitem">
            Tài khoản của tôi
          </Link>
          <Link href="/orders" className={itemClass} role="menuitem">
            Đơn hàng
          </Link>
          {user.role === "ADMIN" && (
            <Link href="/admin" className={`${itemClass} font-medium text-brand`} role="menuitem">
              Trang quản trị
            </Link>
          )}
          <form action={logout} className="border-t border-line">
            <button type="submit" className={itemClass} role="menuitem">
              Đăng xuất
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
