import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";

const webSrc = resolve(import.meta.dir, "../src");

function readWebFile(relPath: string): string {
  return readFileSync(resolve(webSrc, relPath), "utf8");
}

describe("Dead Letter Queue (DLQ) Inspector UI (Refs #118)", () => {
  test("DLQInspectorSection wires all dlqApi actions and safe error handling", () => {
    const src = readWebFile("routes/app/settings/DLQInspectorSection.svelte");
    expect(src).toContain("dlqApi.listDeadLetters");
    expect(src).toContain("dlqApi.replayDeadLetter");
    expect(src).toContain("dlqApi.replayAllDeadLetters");
    expect(src).toContain("dlqApi.purgeDeadLetter");
    expect(src).toContain("dlqApi.purgeAllDeadLetters");
    expect(src).toContain("toSafeUserMessage");
    expect(src).toContain("Confirm Purge All");
    expect(src).toContain("Load More Entries");
  });

  test("/app/settings exposes Dead Letter Queue tab and mounts DLQInspectorSection", () => {
    const src = readWebFile("routes/app/settings/+page.svelte");
    expect(src).toContain('import DLQInspectorSection from "./DLQInspectorSection.svelte"');
    expect(src).toContain('"dlq"');
    expect(src).toContain("Dead Letter Queue");
    expect(src).toContain("<DLQInspectorSection />");
  });
});
