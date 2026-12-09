import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";

const webSrc = resolve(import.meta.dir, "../src");

function readWebFile(relPath: string): string {
  return readFileSync(resolve(webSrc, relPath), "utf8");
}

describe("Kinetiq CE Cloud-only cleanup audit (Refs #56)", () => {
  test("/app/settings removes billing icon, quota references, and tier terminology", () => {
    const src = readWebFile("routes/app/settings/+page.svelte");
    expect(src).not.toContain("CreditCard");
    expect(src).not.toContain("Combined Workspace Monthly Event Quota");
    expect(src).not.toContain("monthlyEventQuota");
    expect(src).not.toContain("usedEventsThisMonth");
    expect(src).not.toContain("billingProvider");
    expect(src).not.toContain("3-Tier");
  });

  test("WorkspaceAuditSection removes Enterprise tier copy", () => {
    const src = readWebFile("routes/app/settings/WorkspaceAuditSection.svelte");
    expect(src).not.toContain("Enterprise Audit Trail");
  });

  test("/app layout removes Cloud-only /ops impersonation banner and superadminApi", () => {
    const src = readWebFile("routes/app/+layout.svelte");
    expect(src).not.toContain("superadminApi");
    expect(src).not.toContain("IMPERSONATION MODE");
    expect(src).not.toContain('"/ops"');
    expect(src).not.toContain("Exit to /ops");
  });

  test("auth-client.ts removes Cloud-only plan, billingProvider, and quota fields", () => {
    const src = readWebFile("lib/auth-client.ts");
    expect(src).not.toContain("monthlyEventQuota");
    expect(src).not.toContain("usedEventsThisMonth");
    expect(src).not.toContain("billingProvider");
    expect(src).not.toContain('"starter" | "growth" | "enterprise"');
  });

  test("api.ts removes Cloud-only billing and multi-tenant ops clients", () => {
    const src = readWebFile("lib/api.ts");
    expect(src).not.toContain("getProjectQuota");
    expect(src).not.toContain("ProjectQuota");
    expect(src).not.toContain("CheckoutRequest");
    expect(src).not.toContain("billingApi");
    expect(src).not.toContain("superadminApi");
    expect(src).not.toContain("overrideTenantQuota");
    expect(src).not.toContain("/ops/financials");
    expect(src).not.toContain("/ops/tenants");
  });

  test("AuthShell uses self-hosted ingestion endpoint instead of Cloud ingest.kinetiq.io", () => {
    const src = readWebFile("lib/components/ui/AuthShell.svelte");
    expect(src).not.toContain("ingest.kinetiq.io");
    expect(src).not.toContain("http://localhost:8080/v1/events");
  });

  test("project overview and settings contain no Cloud quota or plan tier labels", () => {
    const overview = readWebFile("routes/app/projects/[projectId]/+page.svelte");
    expect(overview).not.toContain("getProjectQuota");
    expect(overview).not.toContain("Upgrade Kuota");
    expect(overview).not.toContain("Tingkatkan Paket");
    expect(overview).not.toContain("Enterprise Analytics");

    const projSettings = readWebFile("routes/app/projects/[projectId]/settings/+page.svelte");
    expect(projSettings).not.toContain("(Starter)");
    expect(projSettings).not.toContain("(Growth)");
  });
});
