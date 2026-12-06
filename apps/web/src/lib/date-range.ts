export const MAX_CUSTOM_RANGE_DAYS = 90;

export function formatLocalDate(date: Date): string {
  const year = date.getFullYear();
  const month = String(date.getMonth() + 1).padStart(2, "0");
  const day = String(date.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

export function addDaysToLocalDate(dateStr: string, days: number): string | undefined {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(dateStr);
  if (!match) return undefined;
  const d = new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]));
  if (Number.isNaN(d.getTime())) return undefined;
  d.setDate(d.getDate() + days);
  return formatLocalDate(d);
}

export type CustomDateRangeResult =
  | { valid: true; from: string; to: string }
  | { valid: false; error: string };

export function validateCustomDateRange(
  fromStr: string,
  toStr: string,
  maxDays = MAX_CUSTOM_RANGE_DAYS
): CustomDateRangeResult {
  if (!fromStr || !toStr) {
    return { valid: false, error: "Please select both a start date and an end date." };
  }

  const fromDate = new Date(`${fromStr}T00:00:00`);
  const toDate = new Date(`${toStr}T23:59:59.999`);
  if (Number.isNaN(fromDate.getTime()) || Number.isNaN(toDate.getTime())) {
    return { valid: false, error: "Please enter valid dates." };
  }

  if (fromStr > toStr || fromDate.getTime() >= toDate.getTime()) {
    return { valid: false, error: "Start date must be on or before end date." };
  }

  const maxMs = maxDays * 24 * 60 * 60 * 1000;
  if (toDate.getTime() - fromDate.getTime() > maxMs) {
    return { valid: false, error: `Custom date range cannot exceed ${maxDays} days.` };
  }

  return {
    valid: true,
    from: fromDate.toISOString(),
    to: toDate.toISOString()
  };
}

export function buildCsvFilename(
  projectId: string,
  selectedRange: string,
  customFrom?: string,
  customTo?: string
): string {
  if (selectedRange === "custom" && customFrom && customTo) {
    return `kinetiq-${projectId}-${customFrom}_to_${customTo}.csv`;
  }
  return `kinetiq-${projectId}-${selectedRange}.csv`;
}
