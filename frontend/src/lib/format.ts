const vnd = new Intl.NumberFormat("vi-VN");

/** 79000 → "79.000đ" */
export function formatPrice(value: number): string {
  return `${vnd.format(value)}đ`;
}

/** 1240 → "1.240" */
export function formatNumber(value: number): string {
  return vnd.format(value);
}

/** 9800 → "9,8k", 950 → "950" */
export function formatCompact(value: number): string {
  if (value < 1000) return String(value);
  return `${(value / 1000).toFixed(1).replace(/\.0$/, "").replace(".", ",")}k`;
}

/** 99000 → 79000 gives 20 (percent off, rounded) */
export function discountPercent(price: number, originalPrice?: number): number {
  if (!originalPrice || originalPrice <= price) return 0;
  return Math.round(((originalPrice - price) / originalPrice) * 100);
}
