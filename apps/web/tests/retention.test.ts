import { describe, expect, test } from "bun:test";
import { formatCohortDate, paginateCohorts } from "../src/lib/retention";

describe("formatCohortDate", () => {
  test("formats YYYY-MM-DD consistently as D MMM YYYY", () => {
    expect(formatCohortDate("2026-09-04")).toBe("4 Sep 2026");
    expect(formatCohortDate("2026-11-04")).toBe("4 Nov 2026");
  });

  test("returns original string for invalid dates", () => {
    expect(formatCohortDate("not-a-date")).toBe("not-a-date");
  });
});

describe("paginateCohorts", () => {
  test("handles null or empty cohorts safely", () => {
    expect(paginateCohorts(null, 2, 10)).toEqual({
      items: [],
      currentPage: 1,
      totalPages: 1,
      totalCohorts: 0
    });
  });

  test("clamps out-of-bounds page to totalPages", () => {
    const cohorts = Array.from({ length: 15 }, (_, i) => ({ id: i + 1 }));
    const res = paginateCohorts(cohorts, 5, 10);
    expect(res.currentPage).toBe(2);
    expect(res.totalPages).toBe(2);
    expect(res.totalCohorts).toBe(15);
    expect(res.items.length).toBe(5);
    expect(res.items[0]).toEqual({ id: 11 });
  });
});
