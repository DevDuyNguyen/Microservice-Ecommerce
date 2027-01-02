"use client";

import Link from "next/link";

import { headerActionClass } from "@/components/layout/styles";
import { Avatar } from "@/components/ui/avatar";
import { ChevronDownIcon, UserIcon } from "@/components/ui/icons";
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
        <Avatar name={user.name} size="sm" />
        <span className="flex items-center gap-0.5">
          <span className="max-w-20 truncate">{user.name.trim().split(/\s+/).at(-1)}</span>
          <ChevronDownIcon size={12} className="opacity-50 transition-transform group-hover:rotate-180" />
        </span>
      </button>

      <div className="invisible absolute right-0 z-40 pt-2 opacity-0 transition group-focus-within:visible group-focus-within:opacity-100 group-hover:visible group-hover:opacity-100">
        <div role="menu" className="w-60 overflow-hidden rounded-md border border-line bg-white pb-1 shadow-lg">
          <div className="mb-1 flex items-center gap-3 border-b border-line bg-cream px-4 py-3">
            <Avatar name={user.name} />
            <div className="min-w-0">
              <p className="truncate text-sm font-medium text-ink">{user.name}</p>
              <p className="truncate text-xs text-muted">{user.email}</p>
            </div>
          </div>
          <Link href="/account" className={itemClass} role="menuitem">
            Thông tin cá nhân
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
