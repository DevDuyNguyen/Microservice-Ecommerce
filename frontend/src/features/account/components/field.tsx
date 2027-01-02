import type { InputHTMLAttributes } from "react";

type FieldProps = InputHTMLAttributes<HTMLInputElement> & {
  label: string;
  name: string;
  error?: string;
  hint?: string;
};

/** Label + input + hint or error, styled like the checkout form. */
export function Field({ label, name, error, hint, className = "", ...input }: FieldProps) {
  const noteId = `${name}-note`;
  const border = error
    ? "border-red-500 focus:ring-red-500/15"
    : "border-line focus:border-brand focus:ring-brand/15";

  return (
    <div className={`flex flex-col gap-1.5 ${className}`}>
      <label htmlFor={name} className="text-xs font-semibold text-ink">
        {label}
      </label>
      <input
        id={name}
        name={name}
        aria-invalid={!!error}
        aria-describedby={error || hint ? noteId : undefined}
        className={`w-full rounded-md border bg-white px-3 py-2.5 text-sm text-ink outline-none transition placeholder:text-muted/70 focus:ring-2 read-only:bg-cream read-only:text-muted ${border}`}
        {...input}
      />
      {(error || hint) && (
        <p id={noteId} className={`text-xs ${error ? "text-red-700" : "text-muted"}`}>
          {error ?? hint}
        </p>
      )}
    </div>
  );
}
