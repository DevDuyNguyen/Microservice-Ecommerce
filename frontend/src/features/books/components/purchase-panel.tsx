"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";

import { CheckIcon } from "@/components/ui/icons";
import { QuantityStepper } from "@/components/ui/quantity-stepper";
import { useCart } from "@/providers/cart-provider";
import { useToast } from "@/providers/toast-provider";
import type { BookDetail } from "../types";

/** Stock status + quantity + "Thêm vào giỏ hàng" / "Mua ngay". */
export function PurchasePanel({ book }: { book: BookDetail }) {
  const [quantity, setQuantity] = useState(1);
  const { addItem } = useCart();
  const toast = useToast();
  const router = useRouter();

  const inStock = book.stock > 0;
  const maxQty = Math.min(book.stock, 99);

  const add = () =>
    addItem(
      {
        bookId: book.id,
        title: book.title,
        author: book.author,
        price: book.price,
        coverColor: book.coverColor,
        coverUrl: book.coverUrl,
        format: book.format,
      },
      quantity,
    );

  return (
    <div className="flex flex-col gap-4">
      <p className={`flex items-center gap-1.5 text-xs ${inStock ? "text-green-700" : "text-red-700"}`}>
        {inStock ? (
          <>
            <CheckIcon size={14} /> Còn hàng{book.stock <= 10 && ` (chỉ còn ${book.stock} cuốn)`} · Giao từ 1-2 ngày
          </>
        ) : (
          "Tạm hết hàng"
        )}
      </p>

      <div className="flex flex-wrap items-center gap-3">
        <QuantityStepper value={quantity} onChange={setQuantity} max={Math.max(1, maxQty)} />
        <button
          type="button"
          disabled={!inStock}
          onClick={() => {
            add();
            toast.success(`Đã thêm ${quantity} cuốn "${book.title}" vào giỏ hàng`);
          }}
          className="h-10 rounded-md bg-brand px-6 text-sm font-semibold text-white transition-colors hover:bg-brand-hover disabled:opacity-50"
        >
          Thêm vào giỏ hàng
        </button>
        <button
          type="button"
          disabled={!inStock}
          onClick={() => {
            add();
            router.push("/checkout");
          }}
          className="h-10 rounded-md border border-brand px-6 text-sm font-semibold text-brand transition-colors hover:bg-brand/5 disabled:opacity-50"
        >
          Mua ngay
        </button>
      </div>
    </div>
  );
}
