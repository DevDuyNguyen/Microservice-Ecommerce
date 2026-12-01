import "server-only";

import { env } from "@/config/env";
import { ALL_BOOKS_SLUG, PROMO_SLUG } from "@/config/categories";
import type { Book, BookDetail } from "@/features/books/types";
import { calcTotals } from "@/features/cart/pricing";
import type { CreateOrderRequest, Order, OrderItem } from "@/features/orders/types";
import { mockBooks, mockCoupons, mockUsers, type MockUser } from "./data";

/**
 * In-memory fake API Gateway. Enabled with MOCK_API=true.
 * gatewayFetch() calls mockFetch() instead of the network, so the rest of the app
 * (login action, getCurrentUser, features) runs exactly as with the real backend.
 *
 * To mock a new endpoint: add an entry to `routes` below.
 */

const TOKEN_TTL_SECONDS = 60 * 60 * 24; // 1 day
const LATENCY_MS = 200; // simulate network delay so loading states are visible

type MockRequest = {
  method: string;
  url: URL;
  body: unknown;
  token: string | undefined;
};

type Route = {
  method: string;
  path: RegExp;
  handle: (req: MockRequest, match: RegExpMatchArray) => Response | Promise<Response>;
};

/* ---------- helpers ---------- */

const json = (data: unknown, status = 200, headers?: HeadersInit) =>
  Response.json(data, { status, headers });

const error = (status: number, message: string) => json({ message }, status);

const publicUser = ({ id, name, email, role }: MockUser) => ({ id, name, email, role });

/** Fake JWT: header.payload.signature (base64url). NOT signed — mock only. */
function createToken(user: MockUser): string {
  const encode = (obj: object) => Buffer.from(JSON.stringify(obj)).toString("base64url");
  const exp = Math.floor(Date.now() / 1000) + TOKEN_TTL_SECONDS;
  return `${encode({ alg: "none", typ: "JWT" })}.${encode({ sub: user.id, role: user.role, exp })}.mock`;
}

function userFromToken(token: string | undefined): MockUser | null {
  if (!token) return null;
  try {
    const payload = JSON.parse(Buffer.from(token.split(".")[1], "base64url").toString()) as {
      sub: string;
      exp: number;
    };
    if (payload.exp * 1000 < Date.now()) return null;
    return mockUsers.find((u) => u.id === payload.sub) ?? null;
  } catch {
    return null;
  }
}

/** Lowercase + strip Vietnamese diacritics, so "nha gia kim" matches "Nhà Giả Kim". */
const normalize = (s: string) =>
  s.toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g, "").replace(/đ/g, "d").trim();

/** List endpoints return card fields only, like a real API would. */
const toListItem = (b: BookDetail): Book => ({
  id: b.id, title: b.title, author: b.author, price: b.price, originalPrice: b.originalPrice,
  coverColor: b.coverColor, coverUrl: b.coverUrl, category: b.category, tags: b.tags,
  publishedAt: b.publishedAt, soldCount: b.soldCount, rating: b.rating, reviewCount: b.reviewCount, format: b.format,
});

const sorters: Record<string, (a: Book, b: Book) => number> = {
  bestseller: (a, b) => b.soldCount - a.soldCount,
  newest: (a, b) => b.publishedAt.localeCompare(a.publishedAt),
  rating: (a, b) => b.rating - a.rating || b.reviewCount - a.reviewCount,
  "price-asc": (a, b) => a.price - b.price,
  "price-desc": (a, b) => b.price - a.price,
};

/** Orders live in memory (kept on globalThis so dev hot-reload does not wipe them). */
const globalForMock = globalThis as unknown as { __mockOrders?: Map<string, Order> };
const mockOrders = (globalForMock.__mockOrders ??= new Map<string, Order>());

/* ---------- routes ---------- */

const routes: Route[] = [
  {
    method: "POST",
    path: /^\/api\/auth\/login$/,
    handle: ({ body }) => {
      const { email, password } = (body ?? {}) as { email?: string; password?: string };
      const user = mockUsers.find((u) => u.email === email && u.password === password);
      if (!user) return error(401, "Invalid email or password");

      const cookie = `${env.authCookieName}=${createToken(user)}; Max-Age=${TOKEN_TTL_SECONDS}; Path=/; HttpOnly; SameSite=Lax`;
      return json({ user: publicUser(user) }, 200, { "Set-Cookie": cookie });
    },
  },
  {
    method: "GET",
    path: /^\/api\/auth\/me$/,
    handle: ({ token }) => {
      const user = userFromToken(token);
      return user ? json(publicUser(user)) : error(401, "Unauthorized");
    },
  },
  {
    method: "POST",
    path: /^\/api\/auth\/logout$/,
    handle: () =>
      new Response(null, {
        status: 204,
        headers: { "Set-Cookie": `${env.authCookieName}=; Max-Age=0; Path=/` },
      }),
  },
  {
    method: "GET",
    path: /^\/api\/books$/,
    handle: ({ url }) => {
      const p = url.searchParams;
      const category = p.get("category");
      const sub = p.get("sub");
      const q = normalize(p.get("q") ?? "");
      const sort = p.get("sort") ?? "bestseller";
      const page = Math.max(1, Number(p.get("page")) || 1);
      const pageSize = Math.max(1, Number(p.get("pageSize")) || 12);

      let books = mockBooks.filter((b) => {
        if (category === PROMO_SLUG) return b.originalPrice !== undefined;
        if (category && category !== ALL_BOOKS_SLUG && b.category !== category) return false;
        if (sub && !b.tags.includes(sub)) return false;
        if (q && !normalize(`${b.title} ${b.author} ${b.isbn}`).includes(q)) return false;
        return true;
      });

      books = books.sort(sorters[sort] ?? sorters.bestseller);
      const start = (page - 1) * pageSize;
      return json({ items: books.slice(start, start + pageSize).map(toListItem), total: books.length, page, pageSize });
    },
  },
  {
    method: "GET",
    path: /^\/api\/books\/([^/]+)$/,
    handle: (_req, [, id]) => {
      const book = mockBooks.find((b) => b.id === id);
      return book ? json(book) : error(404, "Book not found");
    },
  },
  {
    method: "GET",
    path: /^\/api\/books\/([^/]+)\/related$/,
    handle: ({ url }, [, id]) => {
      const book = mockBooks.find((b) => b.id === id);
      if (!book) return error(404, "Book not found");
      const limit = Number(url.searchParams.get("limit")) || 8;
      const related = mockBooks
        .filter((b) => b.id !== id && b.category === book.category)
        .sort(sorters.bestseller)
        .slice(0, limit);
      return json(related.map(toListItem));
    },
  },
  {
    method: "POST",
    path: /^\/api\/coupons\/validate$/,
    handle: ({ body }) => {
      const code = String((body as { code?: string })?.code ?? "").trim().toUpperCase();
      const coupon = mockCoupons.find((c) => c.code === code);
      return coupon ? json(coupon) : error(404, "Coupon not found");
    },
  },
  {
    method: "POST",
    path: /^\/api\/orders$/,
    handle: ({ body }) => {
      const req = body as CreateOrderRequest;
      if (!req?.items?.length) return error(400, "Cart is empty");

      // Server decides prices from its own catalogue, never from the client.
      const items: OrderItem[] = [];
      for (const { bookId, quantity } of req.items) {
        const book = mockBooks.find((b) => b.id === bookId);
        if (!book || quantity < 1) return error(400, `Invalid item ${bookId}`);
        const { title, author, price, coverColor } = book;
        items.push({ bookId, title, author, price, coverColor, quantity });
      }
      const coupon = mockCoupons.find((c) => c.code === req.couponCode?.toUpperCase());

      const order: Order = {
        id: `MT${Date.now().toString().slice(-8)}`,
        createdAt: new Date().toISOString(),
        status: "PAID", // mock: pretend Stripe payment succeeded immediately
        customer: req.customer,
        items,
        coupon,
        totals: calcTotals(items, coupon),
      };
      mockOrders.set(order.id, order);

      return json({ orderId: order.id, checkoutUrl: `/checkout/success?order=${order.id}` }, 201);
    },
  },
  {
    method: "GET",
    path: /^\/api\/orders\/([^/]+)$/,
    handle: (_req, [, id]) => {
      const order = mockOrders.get(id);
      return order ? json(order) : error(404, "Order not found");
    },
  },
  {
    method: "GET",
    path: /^\/api\/users$/,
    handle: ({ url }) => {
      const page = Math.max(1, Number(url.searchParams.get("page")) || 1);
      const pageSize = Math.max(1, Number(url.searchParams.get("pageSize")) || 10);
      const start = (page - 1) * pageSize;
      return json({
        items: mockUsers.slice(start, start + pageSize).map(publicUser),
        total: mockUsers.length,
        page,
        pageSize,
      });
    },
  },
];

/* ---------- entry point ---------- */

function readToken(headers: Headers): string | undefined {
  const cookie = headers.get("Cookie") ?? "";
  const prefix = `${env.authCookieName}=`;
  return cookie
    .split(";")
    .map((c) => c.trim())
    .find((c) => c.startsWith(prefix))
    ?.slice(prefix.length);
}

export async function mockFetch(path: string, init: RequestInit & { headers: Headers }): Promise<Response> {
  await new Promise((resolve) => setTimeout(resolve, LATENCY_MS));

  const url = new URL(path, "http://mock.local");
  const method = (init.method ?? "GET").toUpperCase();
  const req: MockRequest = {
    method,
    url,
    body: typeof init.body === "string" ? JSON.parse(init.body) : undefined,
    token: readToken(init.headers),
  };

  for (const route of routes) {
    const match = route.method === method ? url.pathname.match(route.path) : null;
    if (match) {
      console.info(`[mock] ${method} ${url.pathname}${url.search}`);
      return route.handle(req, match);
    }
  }

  console.warn(`[mock] no handler for ${method} ${url.pathname}`);
  return error(404, `Mock: no handler for ${method} ${url.pathname}`);
}
