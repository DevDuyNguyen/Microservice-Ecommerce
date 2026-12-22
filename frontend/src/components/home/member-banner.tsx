import Link from "next/link";

export function MemberBanner() {
  return (
    <section className="flex flex-col items-start justify-between gap-5 rounded-xl bg-brand px-8 py-8 text-white sm:flex-row sm:items-center">
      <div>
        <h2 className="font-serif text-2xl font-semibold">Trở thành thành viên Mộc Thư</h2>
        <p className="mt-1 text-sm text-white/80">Giảm thêm 10% cho mọi đơn hàng và tích điểm sau mỗi lần mua.</p>
      </div>
      <Link
        href="/register"
        className="shrink-0 rounded-md bg-white px-5 py-2.5 text-sm font-semibold text-brand transition-colors hover:bg-cream"
      >
        Đăng ký miễn phí
      </Link>
    </section>
  );
}
