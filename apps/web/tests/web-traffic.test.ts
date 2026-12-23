import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";

const webSrc = resolve(import.meta.dir, "../src");

function readWebFile(relPath: string): string {
  return readFileSync(resolve(webSrc, relPath), "utf8");
}

describe("Web Traffic View & Import Documentation (Refs #121)", () => {
  test("WebTrafficCard renders Top Pages ($pageview), UTM Sources, and UTM Campaigns", () => {
    const src = readWebFile("lib/components/analytics/WebTrafficCard.svelte");
    expect(src).toContain("Top Pages ($pageview)");
    expect(src).toContain("UTM Sources");
    expect(src).toContain("UTM Campaigns");
    expect(src).toContain("utm_source");
    expect(src).toContain("utm_campaign");
  });

  test("project overview loads $pageview path, utm_source, and utm_campaign breakdowns for WebTrafficCard", () => {
    const src = readWebFile("routes/app/projects/[projectId]/+page.svelte");
    expect(src).toContain("WebTrafficCard");
    expect(src).toContain('"$pageview"');
    expect(src).toContain('"utm_source"');
    expect(src).toContain('"utm_campaign"');
  });

  test("docs/quickstart.md and README.md document kinetiq import for PostHog and Mixpanel", () => {
    const quickstart = readFileSync(resolve(webSrc, "../../../docs/quickstart.md"), "utf8");
    const readme = readFileSync(resolve(webSrc, "../../../README.md"), "utf8");
    expect(quickstart).toContain("kinetiq import posthog");
    expect(quickstart).toContain("kinetiq import mixpanel");
    expect(readme).toContain("kinetiq import");
  });
});
