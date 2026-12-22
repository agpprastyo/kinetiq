import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";

const webSrc = resolve(import.meta.dir, "../src");

function readWebFile(relPath: string): string {
  return readFileSync(resolve(webSrc, relPath), "utf8");
}

describe("OAuth Provider Guard in Login & Signup (Refs #120)", () => {
  test("login and signup pages gate social buttons behind getEnabledOAuthProviders", () => {
    for (const file of ["routes/login/+page.svelte", "routes/signup/+page.svelte"]) {
      const src = readWebFile(file);
      expect(src).toContain("getEnabledOAuthProviders");
      expect(src).toContain("oauthProviders.google");
      expect(src).toContain("oauthProviders.github");
    }
  });
});
