import { discountPercent, formatPrice } from "@/lib/format";

type Props = { price: number; originalPrice?: number; size?: "sm" | "lg" };

/** Sale price in brand color + struck-through original price and -x% badge when discounted. */
export function BookPrice({ price, originalPrice, size = "sm" }: Props) {
  const off = discountPercent(price, originalPrice);

  return (
    <p className="flex flex-wrap items-baseline gap-x-2">
      <span className={`font-semibold text-brand ${size === "lg" ? "font-serif text-3xl" : "text-sm"}`}>
        {formatPrice(price)}
      </span>
      {off > 0 && (
        <>
          <span className={`text-muted line-through ${size === "lg" ? "text-base" : "text-xs"}`}>
            {formatPrice(originalPrice!)}
          </span>
          <span className="rounded bg-brand/10 px-1.5 py-0.5 text-[11px] font-semibold text-brand">-{off}%</span>
        </>
      )}
    </p>
  );
}
