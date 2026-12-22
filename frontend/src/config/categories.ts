/**
 * Book categories shown in the header nav (and reusable for filters, footer...).
 * Later this can come from book-service; keep the same shape.
 */
export type SubCategory = { slug: string; label: string };

export type Category = {
  slug: string;
  label: string;
  /** Highlight in brand color (e.g. promotions) */
  highlight?: boolean;
  children?: SubCategory[];
};

export const categories: Category[] = [
  {
    slug: "sach",
    label: "Sách",
    children: [
      { slug: "moi", label: "Sách mới" },
      { slug: "ban-chay", label: "Sách bán chạy" },
      { slug: "sap-phat-hanh", label: "Sắp phát hành" },
      { slug: "giam-gia", label: "Đang giảm giá" },
    ],
  },
  {
    slug: "van-hoc",
    label: "Văn học",
    children: [
      { slug: "viet-nam", label: "Văn học Việt Nam" },
      { slug: "nuoc-ngoai", label: "Văn học nước ngoài" },
      { slug: "tieu-thuyet", label: "Tiểu thuyết" },
      { slug: "truyen-ngan", label: "Truyện ngắn" },
      { slug: "tho", label: "Thơ" },
      { slug: "trinh-tham", label: "Trinh thám" },
      { slug: "kinh-dien", label: "Kinh điển" },
    ],
  },
  {
    slug: "kinh-te",
    label: "Kinh tế",
    children: [
      { slug: "quan-tri", label: "Quản trị - Lãnh đạo" },
      { slug: "marketing", label: "Marketing - Bán hàng" },
      { slug: "khoi-nghiep", label: "Khởi nghiệp" },
      { slug: "tai-chinh", label: "Tài chính - Đầu tư" },
      { slug: "kinh-te-hoc", label: "Kinh tế học" },
    ],
  },
  {
    slug: "thieu-nhi",
    label: "Thiếu nhi",
    children: [
      { slug: "truyen-co-tich", label: "Truyện cổ tích" },
      { slug: "bach-khoa", label: "Kiến thức bách khoa" },
      { slug: "to-mau", label: "Sách tô màu" },
      { slug: "song-ngu", label: "Sách song ngữ" },
    ],
  },
  {
    slug: "ky-nang-song",
    label: "Kỹ năng sống",
    children: [
      { slug: "phat-trien-ban-than", label: "Phát triển bản thân" },
      { slug: "tam-ly", label: "Tâm lý học" },
      { slug: "giao-tiep", label: "Giao tiếp" },
      { slug: "nghe-thuat-song", label: "Nghệ thuật sống" },
    ],
  },
  {
    slug: "ngoai-ngu",
    label: "Ngoại ngữ",
    children: [
      { slug: "tieng-anh", label: "Tiếng Anh" },
      { slug: "tieng-nhat", label: "Tiếng Nhật" },
      { slug: "tieng-han", label: "Tiếng Hàn" },
      { slug: "tieng-trung", label: "Tiếng Trung" },
      { slug: "luyen-thi", label: "Luyện thi IELTS - TOEIC" },
    ],
  },
  {
    slug: "truyen-tranh",
    label: "Truyện tranh",
    children: [
      { slug: "manga", label: "Manga" },
      { slug: "manhwa", label: "Manhwa" },
      { slug: "comic", label: "Comic" },
      { slug: "viet-nam", label: "Truyện tranh Việt Nam" },
    ],
  },
  {
    slug: "sach-nuoc-ngoai",
    label: "Sách nước ngoài",
    children: [
      { slug: "fiction", label: "Fiction" },
      { slug: "non-fiction", label: "Non-fiction" },
      { slug: "children", label: "Children's books" },
      { slug: "business", label: "Business" },
    ],
  },
  {
    slug: "ebook-sach-noi",
    label: "Ebook & Sách nói",
    children: [
      { slug: "ebook", label: "Ebook" },
      { slug: "sach-noi", label: "Sách nói" },
      { slug: "sach-noi-thieu-nhi", label: "Sách nói thiếu nhi" },
    ],
  },
  { slug: "khuyen-mai", label: "Khuyến mãi", highlight: true },
];

/** "sach" = every book, "khuyen-mai" = books on sale; the rest are real categories. */
export const ALL_BOOKS_SLUG = "sach";
export const PROMO_SLUG = "khuyen-mai";

export const findCategory = (slug?: string | null) => categories.find((c) => c.slug === slug);

export const categoryHref =(category: string, sub?: string) =>
  sub ? `/books?category=${category}&sub=${sub}` : `/books?category=${category}`;
