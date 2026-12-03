/**
 * Formats a nullable or undefined digest count for display, defaulting to 0.
 */
export function formatDigestCount(value: number | null | undefined): string {
  return (value ?? 0).toLocaleString();
}

/**
 * Formats a nullable or undefined digest conversion rate as a percentage or "N/A".
 */
export function formatDigestConversion(rate: number | null | undefined): string {
  return (rate ?? 0) > 0 ? `${rate}%` : "N/A";
}
