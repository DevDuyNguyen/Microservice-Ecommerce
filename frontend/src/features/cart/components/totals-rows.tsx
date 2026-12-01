import { formatPrice } from "@/lib/format";
import type { Totals } from "../pricing";
import type { Coupon } from "../types";

/** Tạm tính / Giảm giá / Phí vận chuyển / Tổng cộng — shared by cart and checkout. */
export function TotalsRows({ totals, coupon }: { totals: Totals; coupon?: Coupon | null }) {
  return (
    <div className="flex flex-col gap-2.5 text-sm">
      <Row label={`Tạm tính (${totals.itemCount} sản phẩm)`} value={formatPrice(totals.subtotal)} />
      {totals.discount > 0 && (
        <Row label={`Giảm giá${coupon ? ` (${coupon.code})` : ""}`} value={`-${formatPrice(totals.discount)}`} accent />
      )}
      <Row label="Phí vận chuyển" value={totals.shipping === 0 ? "Miễn phí" : formatPrice(totals.shipping)} />

      <div className="mt-2 flex items-start justify-between border-t border-line pt-4">
        <span className="font-semibold text-ink">Tổng cộng</span>
        <div className="text-right">
          <p className="font-serif text-2xl font-semibold text-brand">{formatPrice(totals.total)}</p>
          <p className="text-[11px] text-muted">Đã bao gồm VAT</p>
        </div>
      </div>
    </div>
  );
}

function Row({ label, value, accent }: { label: string; value: string; accent?: boolean }) {
  return (
    <div className="flex justify-between gap-4">
      <span className="text-muted">{label}</span>
      <span className={accent ? "font-medium text-green-700" : "text-ink"}>{value}</span>
    </div>
  );
}
