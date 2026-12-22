import { Fragment } from "react";

import { CheckIcon } from "@/components/ui/icons";

const steps = ["Giỏ hàng", "Thông tin giao hàng", "Hoàn tất"];

/** ✓ Giỏ hàng — ② Thông tin giao hàng — ③ Hoàn tất. `current` is 0-based; done = all completed. */
export function CheckoutSteps({ current, done = false }: { current: number; done?: boolean }) {
  return (
    <ol className="flex items-center gap-2 text-xs" aria-label="Các bước thanh toán">
      {steps.map((label, i) => {
        const completed = done || i < current;
        const active = !done && i === current;
        return (
          <Fragment key={label}>
            {i > 0 && <li aria-hidden className={`h-px w-6 sm:w-10 ${completed || active ? "bg-brand" : "bg-line"}`} />}
            <li className="flex items-center gap-1.5" aria-current={active ? "step" : undefined}>
              <span
                className={`flex size-5 items-center justify-center rounded-full text-[10px] font-semibold ${
                  completed
                    ? "bg-brand/10 text-brand"
                    : active
                      ? "bg-brand text-white"
                      : "border border-line text-muted"
                }`}
              >
                {completed ? <CheckIcon size={11} strokeWidth={3} /> : i + 1}
              </span>
              <span className={`hidden sm:inline ${active ? "font-semibold text-ink" : "text-muted"}`}>{label}</span>
            </li>
          </Fragment>
        );
      })}
    </ol>
  );
}
