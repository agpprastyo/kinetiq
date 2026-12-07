const SHORT_MONTHS = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec"
] as const;

export function formatCohortDate(dateStr: string): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})/.exec(dateStr);
  if (match) {
    const year = Number(match[1]);
    const month = Number(match[2]) - 1;
    const day = Number(match[3]);
    const d = new Date(year, month, day);
    if (!Number.isNaN(d.getTime()) && d.getFullYear() === year && d.getMonth() === month && d.getDate() === day) {
      return `${day} ${SHORT_MONTHS[month]} ${year}`;
    }
    return dateStr;
  }
  const parsed = new Date(dateStr);
  if (Number.isNaN(parsed.getTime())) return dateStr;
  return `${parsed.getDate()} ${SHORT_MONTHS[parsed.getMonth()]} ${parsed.getFullYear()}`;
}

export function paginateCohorts<T>(cohorts: T[] | null | undefined, page: number, pageSize = 10): {
  items: T[];
  currentPage: number;
  totalPages: number;
  totalCohorts: number;
} {
  const list = cohorts ?? [];
  const totalCohorts = list.length;
  const totalPages = Math.max(1, Math.ceil(totalCohorts / pageSize));
  const currentPage = Math.max(1, Math.min(page, totalPages));
  const start = (currentPage - 1) * pageSize;
  return {
    items: list.slice(start, start + pageSize),
    currentPage,
    totalPages,
    totalCohorts
  };
}
