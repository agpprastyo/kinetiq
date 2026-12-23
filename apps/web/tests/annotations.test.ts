import { describe, expect, it } from "bun:test";
import { readFileSync } from "node:fs";
import { join } from "node:path";

const webRoot = join(import.meta.dir, "..");

describe("Deploy & Campaign Annotations (Refs #138)", () => {
  it("api.ts exposes ProjectAnnotation types, listAnnotations, and createAnnotation", () => {
    const src = readFileSync(join(webRoot, "src/lib/api.ts"), "utf8");
    expect(src).toContain("export interface ProjectAnnotation");
    expect(src).toContain("listAnnotations:");
    expect(src).toContain("createAnnotation:");
    expect(src).toContain("/annotations");
  });

  it("VolumeChart.svelte accepts annotations prop and renders markers and tooltips", () => {
    const src = readFileSync(join(webRoot, "src/lib/components/ui/VolumeChart.svelte"), "utf8");
    expect(src).toContain("annotations?: ProjectAnnotation[]");
    expect(src).toContain("bucketAnnotations");
    expect(src).toContain('role="tooltip"');
    expect(src).toContain("waveAnnotationPositions");
  });

  it("project overview loads annotations, passes them to VolumeChart, and supports inline creation", () => {
    const src = readFileSync(join(webRoot, "src/routes/app/projects/[projectId]/+page.svelte"), "utf8");
    expect(src).toContain("api.listAnnotations(");
    expect(src).toContain("api.createAnnotation(");
    expect(src).toContain("<VolumeChart");
    expect(src).toContain("{annotations}");
  });
});
