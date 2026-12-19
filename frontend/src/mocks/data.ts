import "server-only";

import type { Role } from "@/features/auth/types";
import type { BookDetail } from "@/features/books/types";
import type { Coupon } from "@/features/cart/types";

/* ---------- users ---------- */

export type MockUser = {
  id: string;
  name: string;
  email: string;
  password: string; // plain text — mock only!
  role: Role;
};

/** Test accounts. Log in with these while the backend is not ready. */
export const mockUsers: MockUser[] = [
  { id: "u1", name: "Quản trị viên", email: "admin@bookstore.local", password: "admin123", role: "ADMIN" },
  { id: "u2", name: "Nguyễn Văn An", email: "an@bookstore.local", password: "customer123", role: "CUSTOMER" },
  { id: "u3", name: "Trần Thị Bình", email: "binh@bookstore.local", password: "customer123", role: "CUSTOMER" },
  { id: "u4", name: "Lê Minh Châu", email: "chau@bookstore.local", password: "customer123", role: "CUSTOMER" },
  { id: "u5", name: "Phạm Quốc Dũng", email: "dung@bookstore.local", password: "customer123", role: "CUSTOMER" },
];

/* ---------- coupons ---------- */

export const mockCoupons: Coupon[] = [
  { code: "MOCTHU10", type: "percent", value: 10, label: "Giảm 10% tổng đơn" },
  { code: "GIAM20K", type: "fixed", value: 20_000, label: "Giảm 20.000đ" },
];

/* ---------- books ---------- */

type Seed = {
  id: string;
  title: string;
  author: string;
  price: number;
  originalPrice?: number;
  color: string;
  category: string;
  tags: string[];
  publishedAt: string;
  sold: number;
  rating: number;
  publisher?: string;
  language?: string;
  description?: string;
  authorBio?: string;
};

const seeds: Seed[] = [
  // Văn học
  {
    id: "b1", title: "Nhà Giả Kim", author: "Paulo Coelho", price: 79000, originalPrice: 99000, color: "#b8742a",
    category: "van-hoc", tags: ["nuoc-ngoai", "tieu-thuyet"], publishedAt: "2020-03-01", sold: 9800, rating: 4.8,
    publisher: "NXB Hội Nhà Văn",
    description:
      "Santiago, chàng chăn cừu trẻ người Andalusia, nhiều lần mơ thấy kho báu nằm dưới chân Kim Tự Tháp Ai Cập. Cậu quyết định bán đàn cừu để lên đường theo đuổi giấc mơ, gặp nhà giả kim và học cách lắng nghe trái tim mình.\n\nMột câu chuyện ngụ ngôn giản dị về việc theo đuổi ước mơ, đọc được trong một buổi chiều nhưng ở lại với người đọc rất lâu.",
    authorBio:
      "Paulo Coelho sinh năm 1947 tại Rio de Janeiro, Brazil, là một trong những nhà văn được đọc nhiều nhất thế giới. Nhà Giả Kim đã được dịch ra hơn 80 thứ tiếng và bán hơn 65 triệu bản.",
  },
  { id: "b2", title: "Mắt Biếc", author: "Nguyễn Nhật Ánh", price: 110000, color: "#1f5e57", category: "van-hoc", tags: ["viet-nam", "tieu-thuyet"], publishedAt: "2019-06-10", sold: 8700, rating: 4.9, publisher: "NXB Trẻ" },
  { id: "b7", title: "Cây Cam Ngọt Của Tôi", author: "José Mauro de Vasconcelos", price: 108000, color: "#c0832f", category: "van-hoc", tags: ["nuoc-ngoai", "tieu-thuyet"], publishedAt: "2020-08-08", sold: 6400, rating: 4.8, publisher: "NXB Hội Nhà Văn" },
  { id: "b8", title: "Tôi Thấy Hoa Vàng Trên Cỏ Xanh", author: "Nguyễn Nhật Ánh", price: 125000, color: "#3f5a3a", category: "van-hoc", tags: ["viet-nam", "tieu-thuyet"], publishedAt: "2018-02-14", sold: 6100, rating: 4.7, publisher: "NXB Trẻ" },
  { id: "b15", title: "Truyện Kiều", author: "Nguyễn Du", price: 65000, color: "#c9b48a", category: "van-hoc", tags: ["viet-nam", "tho", "kinh-dien"], publishedAt: "2015-05-01", sold: 5200, rating: 4.9, publisher: "NXB Văn Học" },
  { id: "b16", title: "Số Đỏ", author: "Vũ Trọng Phụng", price: 72000, color: "#a8432c", category: "van-hoc", tags: ["viet-nam", "tieu-thuyet", "kinh-dien"], publishedAt: "2016-09-01", sold: 4300, rating: 4.6, publisher: "NXB Văn Học" },
  { id: "b17", title: "Nỗi Buồn Chiến Tranh", author: "Bảo Ninh", price: 115000, color: "#3d4656", category: "van-hoc", tags: ["viet-nam", "tieu-thuyet"], publishedAt: "2019-04-30", sold: 3900, rating: 4.8, publisher: "NXB Trẻ" },
  { id: "b18", title: "Tắt Đèn", author: "Ngô Tất Tố", price: 56000, color: "#b8742a", category: "van-hoc", tags: ["viet-nam", "tieu-thuyet", "kinh-dien"], publishedAt: "2014-03-01", sold: 3600, rating: 4.5, publisher: "NXB Văn Học" },
  { id: "b19", title: "Chí Phèo", author: "Nam Cao", price: 55000, originalPrice: 69000, color: "#25594f", category: "van-hoc", tags: ["viet-nam", "truyen-ngan", "kinh-dien"], publishedAt: "2014-08-01", sold: 3500, rating: 4.7, publisher: "NXB Văn Học" },
  { id: "b20", title: "Rừng Na Uy", author: "Haruki Murakami", price: 135000, color: "#2f5a3f", category: "van-hoc", tags: ["nuoc-ngoai", "tieu-thuyet"], publishedAt: "2018-10-10", sold: 3400, rating: 4.6, publisher: "NXB Hội Nhà Văn" },
  { id: "b21", title: "Trăm Năm Cô Đơn", author: "Gabriel García Márquez", price: 159000, color: "#5a2d4f", category: "van-hoc", tags: ["nuoc-ngoai", "tieu-thuyet", "kinh-dien"], publishedAt: "2017-07-07", sold: 3100, rating: 4.7, publisher: "NXB Văn Học" },
  { id: "b22", title: "Ông Già Và Biển Cả", author: "Ernest Hemingway", price: 62000, color: "#2f4a7a", category: "van-hoc", tags: ["nuoc-ngoai", "kinh-dien"], publishedAt: "2016-06-06", sold: 2900, rating: 4.6, publisher: "NXB Văn Học" },
  { id: "b6", title: "Hoàng Tử Bé", author: "Antoine de Saint-Exupéry", price: 58000, color: "#25594f", category: "van-hoc", tags: ["nuoc-ngoai", "kinh-dien"], publishedAt: "2017-11-11", sold: 6900, rating: 4.9, publisher: "NXB Hội Nhà Văn" },
  { id: "b23", title: "Cánh Đồng Bất Tận", author: "Nguyễn Ngọc Tư", price: 82000, color: "#a8432c", category: "van-hoc", tags: ["viet-nam", "truyen-ngan"], publishedAt: "2019-01-15", sold: 2700, rating: 4.7, publisher: "NXB Trẻ" },
  { id: "b24", title: "Án Mạng Trên Chuyến Tàu Tốc Hành Phương Đông", author: "Agatha Christie", price: 98000, color: "#3d4656", category: "van-hoc", tags: ["nuoc-ngoai", "trinh-tham"], publishedAt: "2018-12-01", sold: 2500, rating: 4.7, publisher: "NXB Trẻ" },
  { id: "b25", title: "Bố Già", author: "Mario Puzo", price: 145000, originalPrice: 180000, color: "#2b211c", category: "van-hoc", tags: ["nuoc-ngoai", "tieu-thuyet"], publishedAt: "2019-09-09", sold: 2400, rating: 4.8, publisher: "NXB Văn Học" },
  { id: "b9", title: "Lời Về Của Gió", author: "Hà Minh Khuê", price: 148000, color: "#2f4a7a", category: "van-hoc", tags: ["viet-nam", "tieu-thuyet"], publishedAt: "2026-11-20", sold: 320, rating: 4.5 },
  { id: "b10", title: "Thành Phố Không Ngủ", author: "Lê Quang Vũ", price: 125000, color: "#3d4656", category: "van-hoc", tags: ["viet-nam", "truyen-ngan"], publishedAt: "2026-11-15", sold: 280, rating: 4.4 },
  { id: "b14", title: "Chuyến Tàu Cuối Năm", author: "Ngô Châu Anh", price: 102000, color: "#5a2d4f", category: "van-hoc", tags: ["viet-nam", "tieu-thuyet"], publishedAt: "2026-10-20", sold: 150, rating: 4.3 },

  // Kinh tế
  { id: "b3", title: "Sapiens: Lược Sử Loài Người", author: "Yuval Noah Harari", price: 199000, color: "#a88d5c", category: "kinh-te", tags: ["kinh-te-hoc"], publishedAt: "2018-09-15", sold: 8100, rating: 4.8, publisher: "NXB Tri Thức" },
  { id: "b13", title: "Kinh Tế Học Đời Thường", author: "Đỗ Minh Tuấn", price: 168000, color: "#a8432c", category: "kinh-te", tags: ["kinh-te-hoc"], publishedAt: "2026-10-28", sold: 230, rating: 4.4 },
  { id: "b26", title: "Cha Giàu Cha Nghèo", author: "Robert T. Kiyosaki", price: 99000, originalPrice: 125000, color: "#5a2d4f", category: "kinh-te", tags: ["tai-chinh"], publishedAt: "2017-05-05", sold: 5600, rating: 4.6, publisher: "NXB Trẻ" },

  // Kỹ năng sống
  { id: "b4", title: "Đắc Nhân Tâm", author: "Dale Carnegie", price: 86000, color: "#a8432c", category: "ky-nang-song", tags: ["giao-tiep"], publishedAt: "2016-01-20", sold: 7900, rating: 4.8, publisher: "NXB Tổng Hợp TP.HCM" },
  { id: "b5", title: "Tuổi Trẻ Đáng Giá Bao Nhiêu", author: "Rosie Nguyễn", price: 90000, color: "#5a2d4f", category: "ky-nang-song", tags: ["phat-trien-ban-than"], publishedAt: "2018-04-02", sold: 7200, rating: 4.6, publisher: "NXB Hội Nhà Văn" },
  { id: "b11", title: "Nghệ Thuật Tập Trung", author: "Trần Thu Hà", price: 119000, color: "#c08a2e", category: "ky-nang-song", tags: ["phat-trien-ban-than"], publishedAt: "2026-11-10", sold: 410, rating: 4.5 },

  // Thiếu nhi
  { id: "b12", title: "Vườn Sách Của Bà", author: "Phạm Ngọc Lan", price: 95000, color: "#36633c", category: "thieu-nhi", tags: ["truyen-co-tich"], publishedAt: "2026-11-05", sold: 190, rating: 4.6 },
  { id: "b27", title: "Dế Mèn Phiêu Lưu Ký", author: "Tô Hoài", price: 48000, color: "#7a5a3c", category: "thieu-nhi", tags: ["truyen-co-tich"], publishedAt: "2015-06-01", sold: 6600, rating: 4.9, publisher: "NXB Kim Đồng" },

  // Truyện tranh / Ngoại ngữ / Sách nước ngoài
  { id: "b28", title: "Doraemon - Tập 1", author: "Fujiko F. Fujio", price: 25000, color: "#2f6fa8", category: "truyen-tranh", tags: ["manga"], publishedAt: "2020-01-01", sold: 9100, rating: 4.9, publisher: "NXB Kim Đồng" },
  { id: "b29", title: "English Grammar in Use", author: "Raymond Murphy", price: 185000, color: "#a8432c", category: "ngoai-ngu", tags: ["tieng-anh"], publishedAt: "2019-03-03", sold: 4100, rating: 4.8, publisher: "Cambridge University Press", language: "Tiếng Anh" },
  { id: "b30", title: "Atomic Habits", author: "James Clear", price: 320000, originalPrice: 380000, color: "#c9a26b", category: "sach-nuoc-ngoai", tags: ["non-fiction"], publishedAt: "2018-10-16", sold: 3800, rating: 4.8, publisher: "Avery", language: "Tiếng Anh" },
];

/** Deterministic pseudo-random number from a string (stable mock values). */
function hash(s: string): number {
  let h = 0;
  for (const ch of s) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return h;
}

function toBook(s: Seed): BookDetail {
  const h = hash(s.id);
  return {
    id: s.id,
    title: s.title,
    author: s.author,
    price: s.price,
    originalPrice: s.originalPrice,
    coverColor: s.color,
    category: s.category,
    tags: s.tags,
    publishedAt: s.publishedAt,
    soldCount: s.sold,
    rating: s.rating,
    reviewCount: Math.round(s.sold * 0.25),
    format: "Bìa mềm",
    description:
      s.description ??
      `"${s.title}" của ${s.author} là một trong những cuốn sách được độc giả Mộc Thư yêu thích. Bằng lối viết giàu cảm xúc và sâu sắc, tác phẩm đưa người đọc vào một hành trình đáng nhớ, để lại nhiều suy ngẫm sau khi gấp sách lại.\n\nẤn bản được biên tập cẩn thận, in trên giấy chất lượng cao, phù hợp để đọc, sưu tầm hoặc làm quà tặng.`,
    authorBio:
      s.authorBio ??
      `${s.author} là tác giả có nhiều tác phẩm được đông đảo độc giả đón nhận. Sách của ${s.author} thường xuyên góp mặt trong danh sách bán chạy tại Mộc Thư.`,
    sku: `MT${s.id.slice(1).padStart(6, "0")}`,
    publisher: s.publisher ?? "NXB Văn Học",
    publishYear: Number(s.publishedAt.slice(0, 4)),
    pages: 160 + (h % 340),
    size: "13 x 20.5 cm",
    language: s.language ?? "Tiếng Việt",
    isbn: `978-604-${String(h % 100).padStart(2, "0")}-${String(h % 10000).padStart(4, "0")}-${h % 10}`,
    stock: 5 + (h % 60),
  };
}

export const mockBooks: BookDetail[] = seeds.map(toBook);
