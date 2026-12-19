import Link from "next/link";

const columns = [
  {
    title: "Danh mục sách",
    links: [
      { href: "/books?category=van-hoc", label: "Văn học" },
      { href: "/books?category=kinh-te", label: "Kinh tế" },
      { href: "/books?category=thieu-nhi", label: "Thiếu nhi" },
      { href: "/books?category=ky-nang-song", label: "Kỹ năng sống" },
    ],
  },
  {
    title: "Hỗ trợ khách hàng",
    links: [
      { href: "/help", label: "Trung tâm trợ giúp" },
      { href: "/orders", label: "Theo dõi đơn hàng" },
      { href: "/help/returns", label: "Chính sách đổi trả" },
      { href: "/help/faq", label: "Câu hỏi thường gặp" },
    ],
  },
  {
    title: "Về Mộc Thư",
    links: [
      { href: "/about", label: "Giới thiệu" },
      { href: "/stores", label: "Hệ thống nhà sách" },
      { href: "/careers", label: "Tuyển dụng" },
      { href: "/blog", label: "Blog sách" },
    ],
  },
];

export function Footer() {
  return (
    <footer className="border-t border-line bg-white">
      <div className="mx-auto grid max-w-6xl gap-8 px-4 py-10 sm:px-6 md:grid-cols-[1.4fr_1fr_1fr_1fr]">
        <div>
          <p className="font-serif text-lg font-semibold text-brand">Mộc Thư</p>
          <p className="mt-2 max-w-xs text-xs leading-relaxed text-muted">
            Nhà sách trực tuyến với sách tiếng Việt và ngoại văn, chọn lọc cho mọi ngăn kệ.
          </p>
        </div>

        {columns.map((col) => (
          <div key={col.title}>
            <p className="text-sm font-semibold text-ink">{col.title}</p>
            <ul className="mt-2 flex flex-col gap-1.5">
              {col.links.map((l) => (
                <li key={l.href}>
                  <Link href={l.href} className="text-xs text-muted hover:text-brand">
                    {l.label}
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>

      <p className="border-t border-line py-4 text-center text-[11px] text-muted">
        © Mộc Thư. Bản thiết kế minh họa.
      </p>
    </footer>
  );
}
