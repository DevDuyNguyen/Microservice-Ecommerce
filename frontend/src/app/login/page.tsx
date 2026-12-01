import type { Metadata } from "next";
import { Suspense } from "react";

import { BookIcon } from "@/components/ui/icons";
import { env } from "@/config/env";
import { LoginForm } from "@/features/auth";

export const metadata: Metadata = {
  title: "Đăng nhập",
};

export default function LoginPage() {
  return (
    <section className="flex flex-1 items-start justify-center bg-cream px-4 py-14">
      <div className="w-full max-w-md rounded-xl border border-line bg-white px-8 py-10 shadow-sm">
        <div className="mb-7 flex flex-col items-center text-center">
          <BookIcon size={30} className="text-brand" />
          <h1 className="mt-3 font-serif text-2xl font-semibold text-ink">Chào mừng trở lại</h1>
          <p className="mt-2 max-w-xs text-xs leading-relaxed text-muted">
            Đăng nhập để mua và đọc nhiều loại sách khác nhau.
          </p>
        </div>

        {/* LoginForm reads ?next= from the URL, which is request-time data */}
        <Suspense>
          <LoginForm />
        </Suspense>

        {env.useMockApi && (
          <p className="mt-6 rounded-md border border-dashed border-line bg-cream px-3 py-2 text-[11px] leading-relaxed text-muted">
            <strong className="text-ink">Mock API:</strong> admin@bookstore.local / admin123 (ADMIN) ·
            an@bookstore.local / customer123
          </p>
        )}
      </div>
    </section>
  );
}
