const sizes = {
  sm: "size-5 text-[10px]",
  md: "size-10 text-base",
  lg: "size-16 text-2xl",
};

/** Round initial of the given name ("Nguyễn Văn An" → "A"). Decorative: show the name next to it. */
export function Avatar({ name, size = "md" }: { name: string; size?: keyof typeof sizes }) {
  const givenName = name.trim().split(/\s+/).at(-1) ?? "";

  return (
    <span
      aria-hidden
      className={`inline-flex shrink-0 items-center justify-center rounded-full bg-brand font-serif leading-none font-semibold text-white ${sizes[size]}`}
    >
      {givenName.charAt(0).toUpperCase() || "?"}
    </span>
  );
}
