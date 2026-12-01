import Link from "next/link";

import { BookIcon } from "@/components/ui/icons";

export default function NotFound() {
  return (
    <section className="flex flex-1 flex-col items-center justify-center gap-3 bg-cream px-4 py-24 text-center">
      <BookIcon size={36} className="text-brand" />
      <h1 className="font-serif text-3xl font-semibold text-ink">Không tìm thấy trang</h1>
      <p className="max-w-sm text-sm text-muted">Cuốn sách hoặc trang bạn tìm có thể đã bị gỡ hoặc đường dẫn không đúng.</p>
      <div className="mt-3 flex gap-3">
        <Link href="/books" className="rounded-md bg-brand px-5 py-2.5 text-sm font-semibold text-white hover:bg-brand-hover">
          Xem sách
        </Link>
        <Link href="/" className="rounded-md border border-line bg-white px-5 py-2.5 text-sm font-semibold text-ink hover:bg-cream">
          Về trang chủ
        </Link>
      </div>
    </section>
  );
}
