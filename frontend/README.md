# Frontend — Duy Project

Next.js (App Router) + TypeScript + Tailwind CSS. Gọi các microservice qua **API Gateway**.

## Chạy

```bash
cp .env.example .env.local   # sửa API_GATEWAY_URL nếu cần
npm install
npm run dev                  # http://localhost:3000
```

## Cấu trúc thư mục (theo tính năng)

```
src/
├── app/                  # CHỈ routing: page, layout, loading, error
│   ├── layout.tsx
│   ├── page.tsx
│   └── users/            # route /users → dùng feature "users"
├── features/             # mỗi tính năng ứng với 1 microservice / domain
│   └── users/
│       ├── api/          # hàm gọi service (server-only)
│       ├── components/   # UI riêng của tính năng
│       ├── types.ts
│       └── index.ts      # public API của feature
├── components/           # UI dùng chung
│   ├── ui/               # nút, input, card...
│   └── layout/           # header, footer, sidebar
├── providers/            # context phía client (TanStack Query, sau này: session, theme)
│   └── index.tsx         # AppProviders — bọc toàn app trong layout.tsx
├── lib/                  # api-client, tiện ích chung
├── hooks/                # custom hooks dùng chung
├── config/               # đọc biến môi trường
└── types/                # type dùng chung (ApiError, Paginated...)
```

## Quy ước

- `app/` mỏng: page chỉ lấy dữ liệu từ feature và ghép UI.
- Import feature qua `@/features/<tên>`, không import file bên trong feature khác.
- Mọi request tới backend đi qua `apiFetch` trong `src/lib/api-client.ts`.
- Provider mới thêm vào `src/providers/index.tsx`, không sửa `layout.tsx`.
- Dữ liệu cho trang → fetch ở Server Component. Dữ liệu tương tác phía client (tìm kiếm, phân trang, polling) → `useQuery` của TanStack Query.
- `API_GATEWAY_URL` chỉ dùng phía server; nếu cần ở client thì tạo biến `NEXT_PUBLIC_*` riêng.

## Xác thực (JWT trong cookie)

```
Trình duyệt ──cookie httpOnly──▶ Next.js (server) ──Cookie: access_token=...──▶ API Gateway
```

- Đăng nhập: Server Action `login` gọi `POST /api/auth/login`, lấy JWT từ `Set-Cookie` của backend (hoặc `{ accessToken }` trong body), rồi lưu thành cookie httpOnly trên domain Next.js.
- Gọi API cần đăng nhập: `apiFetch(path, { auth: true })` tự gắn cookie khi gửi tới gateway.
- User hiện tại: `getCurrentUser()` gọi `GET /api/auth/me` (trả `{ id, name, email, role }`).
- Server: `await requireUser("ADMIN")` đầu page/action cần bảo vệ. Client: `useAuth()` (đặt trong `<Suspense>`), chỉ để ẩn/hiện UI.
- Đăng xuất: Server Action `logout` gọi `POST /api/auth/logout` rồi xóa cookie.
- Provider khác: `useCart()` (giỏ hàng lưu localStorage), `useToast()` (thông báo).

## Mock API (khi backend chưa có)

Đặt `MOCK_API=true` trong `.env.local` → mọi request qua `gatewayFetch` được trả lời bởi `src/mocks/handler.ts` (không cần gateway). Khi backend sẵn sàng: đổi thành `false`, không phải sửa code khác.

| Tài khoản | Mật khẩu | Role |
|---|---|---|
| `admin@bookstore.local` | `admin123` | ADMIN |
| `an@bookstore.local` | `customer123` | CUSTOMER |

Thêm endpoint giả: thêm 1 phần tử vào mảng `routes` trong `src/mocks/handler.ts`, dữ liệu mẫu để ở `src/mocks/data.ts`.

## Thêm tính năng mới (vd: `orders`)

1. Tạo `src/features/orders/{api,components}/`, `types.ts`, `index.ts`.
2. Viết hàm gọi API trong `api/` bằng `apiFetch("/api/orders")`.
3. Tạo route `src/app/orders/page.tsx` dùng các export từ `@/features/orders`.
4. Thêm link vào `src/components/layout/header.tsx`.
