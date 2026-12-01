import { Hero } from "@/components/home/hero";
import { MemberBanner } from "@/components/home/member-banner";
import { BookSection } from "@/features/books";

export default function Home() {
  return (
    <>
      <Hero />
      <div className="mx-auto flex w-full max-w-6xl flex-col gap-14 px-4 py-14 sm:px-6">
        <BookSection title="Sách bán chạy" sort="bestseller" pageSize={8} />
        <BookSection title="Sách mới phát hành" sort="newest" pageSize={6} />
        <MemberBanner />
      </div>
    </>
  );
}
