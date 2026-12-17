import { describe, expect, it } from "bun:test";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";

const webRoot = resolve(import.meta.dir, "..");

describe("Multi-select projects & bulk actions", () => {
  it("api.ts exposes bulkArchiveProjects and bulkDeleteProjects endpoints", () => {
    const apiSrc = readFileSync(resolve(webRoot, "src/lib/api.ts"), "utf-8");
    expect(apiSrc).toContain("archived_at?: string | null;");
    expect(apiSrc).toContain("bulkArchiveProjects:");
    expect(apiSrc).toContain('"/projects/bulk-archive"');
    expect(apiSrc).toContain("bulkDeleteProjects:");
    expect(apiSrc).toContain('"/projects/bulk-delete"');
  });

  it("/app/+page.svelte implements multi-select, status filter, bulk archive/unarchive, and safe delete confirmation", () => {
    const pageSrc = readFileSync(resolve(webRoot, "src/routes/app/+page.svelte"), "utf-8");
    expect(pageSrc).toContain("selectedIds");
    expect(pageSrc).toContain("toggleSelect");
    expect(pageSrc).toContain("toggleSelectAll");
    expect(pageSrc).toContain("handleBulkArchive");
    expect(pageSrc).toContain("handleBulkDelete");
    expect(pageSrc).toContain('deleteConfirmText.trim() !== "DELETE"');
    expect(pageSrc).toContain("statusFilter");
  });
});
