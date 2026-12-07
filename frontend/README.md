# Frontend — Mộc Thư (nhà sách trực tuyến)

Next.js 16 (App Router, Cache Components) + React 19 + TypeScript + Tailwind CSS v4.
Mọi dữ liệu đi qua **API Gateway** của hệ thống microservice. Khi backend chưa có, dùng **Mock API** (xem bên dưới).

## Chạy

```bash
cp .env.example .env.local   # mặc định MOCK_API=true → chạy được không cần backend
npm install
npm run dev                  # http://localhost:3000
```

| Biến (`.env.local`) | Mặc định | Ý nghĩa |
|---|---|---|
| `API_GATEWAY_URL` | `http://localhost:8080` | Địa chỉ gateway (chỉ dùng phía server) |
| `AUTH_COOKIE_NAME` | `access_token` | Tên cookie JWT backend đặt khi đăng nhập |
| `MOCK_API` | `true` | `true` = dùng mock trong `src/mocks`, `false` = gọi gateway thật |

Đổi biến môi trường thì phải tắt và chạy lại `npm run dev`.

## Các trang

| Route | Trang | Ghi chú |
|---|---|---|
| `/` | Trang chủ | Hero, "Sách bán chạy", "Sách mới phát hành", banner thành viên |
| `/books` | Danh sách sách | Lọc qua URL: `?category=&sub=&q=&sort=&page=` |
| `/books/[id]` | Chi tiết sách | Thêm vào giỏ, Mua ngay, thông tin chi tiết, sách liên quan |
| `/cart` | Giỏ hàng | Sửa số lượng, mã giảm giá, miễn phí ship từ 250.000đ |
| `/checkout` | Thanh toán | Form giao hàng → tạo đơn → chuyển sang Stripe |
| `/checkout/success` | Hoàn tất | `?order=<id>`, tự xóa giỏ hàng |
| `/login` | Đăng nhập | "Nhớ mật khẩu" bỏ tick → cookie mất khi đóng trình duyệt |
| `/users` | Danh sách user | Trang mẫu ban đầu |

Chưa làm (link đã có, đang ra trang 404): `/register`, `/forgot-password`, `/wishlist`, `/account`, `/orders`, `/admin`.

## Cấu trúc thư mục (theo tính năng)

```
src/
├── app/                  # CHỈ routing: page, layout, loading, error, not-found
├── features/             # mỗi tính năng ứng với 1 microservice / domain
│   ├── auth/             # đăng nhập, user hiện tại, AccountMenu
│   ├── books/            # danh sách, chi tiết, card, bìa sách
│   ├── cart/             # giỏ hàng, mã giảm giá, cách tính tiền (pricing.ts)
│   ├── orders/           # thanh toán, tạo đơn, trang hoàn tất
│   └── users/
│       ├── api/          # hàm gọi service (server-only)
│       ├── components/   # UI riêng của tính năng
│       ├── actions.ts    # Server Actions (nếu có)
│       ├── types.ts
│       └── index.ts      # public API của feature
├── components/
│   ├── ui/               # nút, icon, phân trang, breadcrumb, stepper...
│   ├── layout/           # header, category-nav, footer
│   └── home/             # các khối của trang chủ
├── providers/            # context phía client: Query, Auth, Cart, Toast
├── mocks/                # Mock API (data.ts + handler.ts)
├── lib/                  # api-client, session (cookie), format
├── config/               # env.ts (biến môi trường), categories.ts (danh mục)
└── types/                # type dùng chung (ApiError, Paginated...)
```

## Quy ước

- `app/` mỏng: page chỉ lấy dữ liệu từ feature và ghép UI.
- Import feature qua `@/features/<tên>`, không import file bên trong feature khác.
  - `index.ts` của feature có thể chứa code server-only → **Client Component không import nó**.
    Với books, Client Component dùng `@/features/books/client`.
- Mọi request tới backend đi qua `apiFetch` / `gatewayFetch` trong `src/lib/api-client.ts`.
- Provider mới thêm vào `src/providers/index.tsx`, không sửa `layout.tsx`.
- Dữ liệu cho trang → fetch ở Server Component. Phần nào đọc dữ liệu lúc request (cookie, `searchParams`, `params`) phải nằm trong `<Suspense>` (yêu cầu của Cache Components).
- Màu và font dùng token trong `src/app/globals.css`: `bg-brand`, `bg-cream`, `text-ink`, `text-muted`, `border-line`, `font-serif`. Không có dark mode.
- `API_GATEWAY_URL` chỉ dùng phía server; nếu cần ở client thì tạo biến `NEXT_PUBLIC_*` riêng.

## Xác thực (JWT trong cookie)

```
Trình duyệt ──cookie httpOnly──▶ Next.js (server) ──Cookie: access_token=...──▶ API Gateway
```

- Đăng nhập: Server Action `login` gọi `POST /api/auth/login`, lấy JWT từ `Set-Cookie` của backend (hoặc `{ accessToken }` trong body), rồi lưu thành cookie httpOnly trên domain Next.js.
- Gọi API cần đăng nhập: `apiFetch(path, { auth: true })` tự gắn cookie khi gửi tới gateway.
- User hiện tại: `getCurrentUser()` gọi `GET /api/auth/me` (trả `{ id, name, email, role }`).
- Server: `await requireUser("ADMIN")` đầu page/action cần bảo vệ. Client: `useAuth()` (đặt trong `<Suspense>`), chỉ để ẩn/hiện UI. Backend vẫn phải tự kiểm tra quyền.
- Đăng xuất: Server Action `logout` gọi `POST /api/auth/logout` rồi xóa cookie.

## Giỏ hàng và thanh toán

- `useCart()`: giỏ hàng và mã giảm giá lưu trong localStorage (đồng bộ giữa các tab). Dùng `ready` để tránh hiện "giỏ trống" trước khi đọc xong localStorage.
- `useToast()`: `toast.success("...")`, `toast.error("...")`.
- Cách tính tiền (tạm tính, giảm giá, phí ship, tổng) nằm ở `src/features/cart/pricing.ts`, dùng chung cho giỏ hàng, trang thanh toán và mock.
- Khi đặt hàng, frontend chỉ gửi `bookId` + `quantity` + mã giảm giá. **Server tự tính giá**, không tin giá từ client.
- Luồng thanh toán: `createOrder` → `POST /api/orders` → backend trả `{ orderId, checkoutUrl }` → chuyển sang `checkoutUrl` (trang Stripe). `success_url` của Stripe cần trỏ về `/checkout/success?order={id}`.

## API backend cần có

| Method | Endpoint | Dùng ở |
|---|---|---|
| POST | `/api/auth/login` | Đăng nhập (trả JWT qua `Set-Cookie`) |
| GET | `/api/auth/me` | User hiện tại |
| POST | `/api/auth/logout` | Đăng xuất |
| GET | `/api/books?category=&sub=&q=&sort=&page=&pageSize=` | Trang chủ, danh sách sách |
| GET | `/api/books/:id` | Chi tiết sách |
| GET | `/api/books/:id/related?limit=` | "Độc giả cũng mua" |
| POST | `/api/coupons/validate` | Kiểm tra mã giảm giá `{ code }` |
| POST | `/api/orders` | Tạo đơn + Stripe Checkout Session |
| GET | `/api/orders/:id` | Trang hoàn tất |
| GET | `/api/users?page=` | Trang `/users` |

`sort` nhận: `bestseller`, `newest`, `rating`, `price-asc`, `price-desc`. Danh sách trả về dạng `{ items, total, page, pageSize }`. Kiểu dữ liệu chi tiết xem `types.ts` trong từng feature.

## Mock API (khi backend chưa có)

Đặt `MOCK_API=true` trong `.env.local` → mọi request qua `gatewayFetch` được trả lời bởi `src/mocks/handler.ts` (không cần gateway). Khi backend sẵn sàng: đổi thành `false`, không phải sửa code khác.

| Tài khoản | Mật khẩu | Role |
|---|---|---|
| `admin@bookstore.local` | `admin123` | ADMIN |
| `an@bookstore.local` | `customer123` | CUSTOMER |

| Mã giảm giá | Giảm |
|---|---|
| `MOCTHU10` | 10% tổng đơn |
| `GIAM20K` | 20.000đ |

- Có khoảng 30 cuốn sách mẫu trong `src/mocks/data.ts`.
- Đơn hàng lưu trong bộ nhớ, mất khi tắt server. Mock coi như đã thanh toán ngay, không qua Stripe.
- Thêm endpoint giả: thêm 1 phần tử vào mảng `routes` trong `src/mocks/handler.ts`, dữ liệu mẫu để ở `src/mocks/data.ts`.

## Thêm tính năng mới (vd: `wishlist`)

1. Tạo `src/features/wishlist/{api,components}/`, `types.ts`, `index.ts`.
2. Viết hàm gọi API trong `api/` bằng `apiFetch("/api/wishlist", { auth: true })`.
3. Nếu backend chưa có: thêm route giả trong `src/mocks/handler.ts`.
4. Tạo route `src/app/wishlist/page.tsx` dùng các export từ `@/features/wishlist`.
5. Thêm link vào header (`src/components/layout/header.tsx`) nếu cần.
