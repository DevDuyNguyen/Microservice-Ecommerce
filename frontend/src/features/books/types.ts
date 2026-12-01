/** Book as shown in lists/cards. */
export type Book = {
  id: string;
  title: string;
  author: string;
  /** Selling price in VND */
  price: number;
  /** Price before discount (only when on sale) */
  originalPrice?: number;
  /** Placeholder cover color until real cover images exist */
  coverColor: string;
  coverUrl?: string;
  /** Category slug, see src/config/categories.ts */
  category: string;
  /** Sub-category slugs */
  tags: string[];
  /** ISO date */
  publishedAt: string;
  soldCount: number;
  /** 0–5 */
  rating: number;
  reviewCount: number;
  /** e.g. "Bìa mềm" */
  format: string;
};

/** Full book for the detail page. */
export type BookDetail = Book & {
  description: string;
  authorBio: string;
  sku: string;
  publisher: string;
  publishYear: number;
  pages: number;
  size: string;
  language: string;
  isbn: string;
  stock: number;
};

export type BookSort = "bestseller" | "newest" | "price-asc" | "price-desc" | "rating";

export const bookSortOptions: { value: BookSort; label: string }[] = [
  { value: "bestseller", label: "Bán chạy" },
  { value: "newest", label: "Mới nhất" },
  { value: "rating", label: "Đánh giá cao" },
  { value: "price-asc", label: "Giá thấp → cao" },
  { value: "price-desc", label: "Giá cao → thấp" },
];
