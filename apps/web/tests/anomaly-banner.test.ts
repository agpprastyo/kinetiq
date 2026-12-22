import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";

const webSrc = resolve(import.meta.dir, "../src");

function readWebFile(relPath: string): string {
  return readFileSync(resolve(webSrc, relPath), "utf8");
}

describe("Project Overview Traffic Anomaly Alerting (Refs #119)", () => {
  test("project overview wires api.checkAnomaly and renders anomaly alert banner", () => {
    const src = readWebFile("routes/app/projects/[projectId]/+page.svelte");
    expect(src).toContain("type AnomalyResult");
    expect(src).toContain("api.checkAnomaly");
    expect(src).toContain("anomalies");
    expect(src).toContain("drop_percentage");
    expect(src).toContain("baseline_hourly");
    expect(src).toContain("current_hourly");
  });
});
