"use client";

import { MinusIcon, PlusIcon } from "@/components/ui/icons";

type Props = {
  value: number;
  onChange: (value: number) => void;
  min?: number;
  max?: number;
  size?: "sm" | "md";
  label?: string;
};

/** − [ n ] + control. Typing a number is allowed; it is clamped to [min, max]. */
export function QuantityStepper({ value, onChange, min = 1, max = 99, size = "md", label = "Số lượng" }: Props) {
  const clamp = (n: number) => Math.max(min, Math.min(max, Number.isFinite(n) ? Math.floor(n) : min));
  const box = size === "sm" ? "h-8" : "h-10";
  const btn = `flex ${size === "sm" ? "w-8" : "w-10"} items-center justify-center text-ink transition-colors hover:bg-cream disabled:opacity-30 disabled:hover:bg-transparent`;

  return (
    <div className={`inline-flex ${box} items-stretch overflow-hidden rounded-md border border-line bg-white`}>
      <button type="button" className={btn} onClick={() => onChange(clamp(value - 1))} disabled={value <= min} aria-label="Giảm">
        <MinusIcon size={14} />
      </button>
      <input
        type="number"
        inputMode="numeric"
        aria-label={label}
        value={value}
        min={min}
        max={max}
        onChange={(e) => onChange(clamp(Number(e.target.value)))}
        className="w-10 [appearance:textfield] border-x border-line text-center text-sm outline-none [&::-webkit-inner-spin-button]:appearance-none"
      />
      <button type="button" className={btn} onClick={() => onChange(clamp(value + 1))} disabled={value >= max} aria-label="Tăng">
        <PlusIcon size={14} />
      </button>
    </div>
  );
}
