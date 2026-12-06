import { describe, expect, test } from "bun:test";
import {
  addDaysToLocalDate,
  buildCsvFilename,
  formatLocalDate,
  validateCustomDateRange
} from "../src/lib/date-range";

describe("formatLocalDate", () => {
  test("formats local year-month-day with zero padding", () => {
    const d = new Date(2026, 8, 4, 23, 55, 0);
    expect(formatLocalDate(d)).toBe("2026-09-04");
  });
});

describe("addDaysToLocalDate", () => {
  test("adds and subtracts days in local calendar", () => {
    expect(addDaysToLocalDate("2026-09-04", 89)).toBe("2026-12-02");
    expect(addDaysToLocalDate("2026-09-04", -89)).toBe("2026-06-07");
  });
});

describe("validateCustomDateRange", () => {
  test("rejects missing start or end date", () => {
    expect(validateCustomDateRange("", "2026-09-10")).toEqual({
      valid: false,
      error: "Please select both a start date and an end date."
    });
    expect(validateCustomDateRange("2026-09-01", "")).toEqual({
      valid: false,
      error: "Please select both a start date and an end date."
    });
  });

  test("rejects start date after end date", () => {
    expect(validateCustomDateRange("2026-09-10", "2026-09-01")).toEqual({
      valid: false,
      error: "Start date must be on or before end date."
    });
  });

  test("accepts same-day range and up to 90 days", () => {
    const sameDay = validateCustomDateRange("2026-09-04", "2026-09-04");
    expect(sameDay.valid).toBe(true);

    const ninetyDays = validateCustomDateRange("2026-01-01", "2026-03-31");
    expect(ninetyDays.valid).toBe(true);
  });

  test("rejects ranges exceeding 90 days", () => {
    const overLimit = validateCustomDateRange("2026-01-01", "2026-04-02");
    expect(overLimit).toEqual({
      valid: false,
      error: "Custom date range cannot exceed 90 days."
    });
  });
});

describe("buildCsvFilename", () => {
  test("includes custom date range when selectedRange is custom", () => {
    expect(buildCsvFilename("proj_1", "custom", "2026-09-01", "2026-09-10")).toBe(
      "kinetiq-proj_1-2026-09-01_to_2026-09-10.csv"
    );
  });

  test("uses preset range name for non-custom ranges", () => {
    expect(buildCsvFilename("proj_1", "24h", "2026-09-01", "2026-09-10")).toBe(
      "kinetiq-proj_1-24h.csv"
    );
  });
});
