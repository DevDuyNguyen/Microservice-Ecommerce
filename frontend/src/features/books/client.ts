// Client-safe public API of the books feature (no server-only imports).
// Client Components import from "@/features/books/client"; server code may use "@/features/books".
export { BookCover } from "./components/book-cover";
export { BookPrice } from "./components/book-price";
