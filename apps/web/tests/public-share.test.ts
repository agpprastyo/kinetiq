import { describe, expect, it } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const webRoot = join(import.meta.dir, "..");

describe("Public Shareable Dashboards (Refs #139)", () => {
  it("api.ts exposes share CRUD and unauthenticated getPublicDashboard", () => {
    const src = readFileSync(join(webRoot, "src/lib/api.ts"), "utf8");
    expect(src).toContain("export interface SharedDashboard");
    expect(src).toContain("export interface PublicDashboardData");
    expect(src).toContain("listShares:");
    expect(src).toContain("createShare:");
    expect(src).toContain("revokeShare:");
    expect(src).toContain("getPublicDashboard:");
    expect(src).toContain('credentials: "omit"');
  });

  it("/share/[slug] renders aggregate metrics, VolumeChart, and Powered by Kinetiq footer", () => {
    const src = readFileSync(join(webRoot, "src/routes/share/[slug]/+page.svelte"), "utf8");
    expect(src).toContain("api.getPublicDashboard(");
    expect(src).toContain("<VolumeChart");
    expect(src).toContain("Powered by Kinetiq");
    expect(src).not.toContain("getUserTimeline");
    expect(src).not.toContain("listUsers");
  });

  it("project overview exposes Share Dashboard management UI via ShareDashboardPanel", () => {
    const overviewSrc = readFileSync(join(webRoot, "src/routes/app/projects/[projectId]/+page.svelte"), "utf8");
    const panelSrc = readFileSync(join(webRoot, "src/lib/components/project/ShareDashboardPanel.svelte"), "utf8");
    expect(overviewSrc).toContain("<ShareDashboardPanel");
    expect(panelSrc).toContain("api.listShares(");
    expect(panelSrc).toContain("api.createShare(");
    expect(panelSrc).toContain("api.revokeShare(");
    expect(panelSrc).toContain("/share/");
  });
});
