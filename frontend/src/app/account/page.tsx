import type { Metadata } from "next";
import { Suspense } from "react";

import { Breadcrumb } from "@/components/ui/breadcrumb";
import { AccountView } from "@/features/account";

export const metadata: Metadata = {
  title: "Thông tin cá nhân",
};

export default function AccountPage() {
  return (
    <div className="flex-1 bg-cream">
      <div className="mx-auto flex w-full max-w-6xl flex-col gap-6 px-4 py-10 sm:px-6">
        <Breadcrumb items={[{ label: "Trang chủ", href: "/" }, { label: "Thông tin cá nhân" }]} />
        <h1 className="font-serif text-3xl font-semibold text-ink">Thông tin cá nhân</h1>
        <Suspense fallback={<div className="h-96 animate-pulse rounded-xl bg-white" />}>
          <AccountView />
        </Suspense>
      </div>
    </div>
  );
}
