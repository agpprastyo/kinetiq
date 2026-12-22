import { describe, expect, test } from "bun:test";
import { existsSync, readFileSync } from "node:fs";
import { resolve } from "node:path";

const authSrc = resolve(import.meta.dir);

function readAuthFile(relPath: string): string {
  return readFileSync(resolve(authSrc, relPath), "utf8");
}

describe("Kinetiq CE Auth Cloud-only cleanup audit (Refs #110)", () => {
  test("index.ts, setup-store.ts, and schema.ts contain no SaaS /api/ops or billing/quota fields", () => {
    const files = ["index.ts", "setup-store.ts", "db/schema.ts"];
    const forbidden = [
      "/api/ops/",
      "billingProvider",
      "monthlyEventQuota",
      "usedEventsThisMonth",
      '"billing:read"',
    ];

    for (const file of files) {
      const content = readAuthFile(file);
      for (const sym of forbidden) {
        expect(content).not.toContain(sym);
      }
    }
  });

  test("unimplemented Cloud/Enterprise stub files remain removed", () => {
    expect(existsSync(resolve(authSrc, "scim.ts"))).toBe(false);
    expect(existsSync(resolve(authSrc, "sso-plugins.ts"))).toBe(false);
  });
});
