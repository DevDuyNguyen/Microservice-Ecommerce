import Link from "next/link";

import { ArrowRightIcon } from "@/components/ui/icons";

export function Hero() {
  return (
    <section className="bg-cream">
      <div className="mx-auto grid max-w-6xl items-center gap-10 px-4 py-14 sm:px-6 md:grid-cols-[1.1fr_1fr] md:py-20">
        <div>
          <p className="text-[11px] font-semibold tracking-[0.18em] text-brand uppercase">Nhà sách Mộc Thư</p>
          <h1 className="mt-4 font-serif text-4xl leading-tight font-semibold text-ink md:text-5xl">
            Mỗi cuốn sách là một chuyến đi
          </h1>
          <p className="mt-4 max-w-md text-sm leading-relaxed text-muted md:text-base">
            Hơn 200.000 đầu sách tiếng Việt và ngoại văn, chọn lọc cho mọi ngăn kệ.
          </p>
          <Link
            href="/books"
            className="mt-8 inline-flex items-center gap-2 rounded-md bg-brand px-6 py-3 text-sm font-semibold text-white transition-colors hover:bg-brand-hover"
          >
            Khám phá sách
            <ArrowRightIcon size={16} />
          </Link>
        </div>

        <ShelfIllustration />
      </div>
    </section>
  );
}

/** Books standing on a shelf under a warm sun. Pure SVG, no image request. */
function ShelfIllustration() {
  const books = [
    { w: 22, h: 120, color: "#7b1e2b" },
    { w: 26, h: 150, color: "#b8742a" },
    { w: 20, h: 135, color: "#ece2cf" },
    { w: 28, h: 112, color: "#3d4656" },
    { w: 24, h: 158, color: "#a8432c" },
    { w: 22, h: 168, color: "#5a2d4f" },
    { w: 30, h: 128, color: "#c9a26b" },
  ];
  const shelfY = 222;
  const gap = 6;
  const startX = 90;

  let x = startX;
  const placed = books.map((b) => {
    const item = { ...b, x };
    x += b.w + gap;
    return item;
  });

  return (
    <div className="overflow-hidden rounded-2xl bg-cream-dark/70">
      <svg viewBox="0 0 400 270" className="h-auto w-full" role="img" aria-label="Kệ sách minh họa">
        <circle cx="300" cy="78" r="38" fill="#f2d49b" />
        {placed.map((b, i) => (
          <g key={i}>
            <rect x={b.x} y={shelfY - b.h} width={b.w} height={b.h} rx="2" fill={b.color} />
            <rect x={b.x + 3} y={shelfY - b.h + 14} width={b.w - 6} height="2" fill="#fff" opacity="0.25" />
            <rect x={b.x + 3} y={shelfY - 22} width={b.w - 6} height="2" fill="#fff" opacity="0.2" />
          </g>
        ))}
        <rect x="70" y={shelfY} width="270" height="9" rx="2" fill="#7a5a3c" />
      </svg>
    </div>
  );
}
