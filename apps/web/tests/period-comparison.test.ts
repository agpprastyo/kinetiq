import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";

const webSrc = resolve(import.meta.dir, "../src");

function readWebFile(relPath: string): string {
  return readFileSync(resolve(webSrc, relPath), "utf8");
}

describe("Period-over-Period Comparison (Refs #137)", () => {
  test("api.ts supports compare=previous_period on getSummary and SummaryData", () => {
    const apiSrc = readWebFile("lib/api.ts");
    expect(apiSrc).toContain("events_delta_pct");
    expect(apiSrc).toContain("users_delta_pct");
    expect(apiSrc).toContain("previous_total_events");
    expect(apiSrc).toContain('compare?: "previous_period"');
  });

  test("project overview requests previous_period and renders delta badges", () => {
    const overview = readWebFile("routes/app/projects/[projectId]/+page.svelte");
    const kpiCards = readWebFile("lib/components/project/OverviewKpiCards.svelte");
    expect(overview).toContain('"previous_period"');
    expect(overview).toContain("<OverviewKpiCards");
    expect(kpiCards).toContain("events_delta_pct");
    expect(kpiCards).toContain("users_delta_pct");
  });
});
