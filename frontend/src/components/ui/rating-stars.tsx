import { StarIcon } from "@/components/ui/icons";

/** 5 stars, partially filled to the rating (e.g. 4.6 → 4 full + 60% of the 5th). */
export function RatingStars({ rating, size = 14 }: { rating: number; size?: number }) {
  return (
    <span className="relative inline-flex" role="img" aria-label={`${rating} trên 5 sao`}>
      <span className="flex text-line">
        {Array.from({ length: 5 }, (_, i) => (
          <StarIcon key={i} size={size} />
        ))}
      </span>
      <span className="absolute inset-0 flex overflow-hidden text-amber-500" style={{ width: `${(rating / 5) * 100}%` }}>
        {Array.from({ length: 5 }, (_, i) => (
          <StarIcon key={i} size={size} className="shrink-0" />
        ))}
      </span>
    </span>
  );
}
