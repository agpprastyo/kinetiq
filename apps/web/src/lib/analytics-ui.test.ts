/// <reference types="bun" />
import { describe, expect, it } from "bun:test";
import type { ProjectAnnotation, VolumePoint } from "$lib/api";
import {
  bucketVolumePoints,
  computeWaveAnnotationPositions,
  formatDeltaBadge,
  mapAnnotationsToBuckets,
} from "./analytics-ui";

function makeAnnotation(id: string, occurred_at: string): ProjectAnnotation {
  return {
    id,
    project_id: "proj-1",
    label: `Annotation ${id}`,
    category: "deploy",
    occurred_at,
    created_at: occurred_at,
  };
}

describe("bucketVolumePoints", () => {
  it("returns empty array for empty input or non-positive maxBars", () => {
    expect(bucketVolumePoints([])).toEqual([]);
    expect(bucketVolumePoints([{ timestamp: "2026-01-01T00:00:00Z", count: 5 }], 0)).toEqual([]);
    expect(bucketVolumePoints([{ timestamp: "2026-01-01T00:00:00Z", count: 5 }], -2)).toEqual([]);
  });

  it("returns points unchanged when length <= maxBars", () => {
    const points: VolumePoint[] = [
      { timestamp: "2026-01-01T00:00:00Z", count: 10 },
      { timestamp: "2026-01-01T01:00:00Z", count: 20 },
    ];
    expect(bucketVolumePoints(points, 8)).toEqual(points);
  });

  it("down-samples points into contiguous summed chunks", () => {
    const points: VolumePoint[] = [
      { timestamp: "2026-01-01T00:00:00Z", count: 1 },
      { timestamp: "2026-01-01T01:00:00Z", count: 2 },
      { timestamp: "2026-01-01T02:00:00Z", count: 3 },
      { timestamp: "2026-01-01T03:00:00Z", count: 4 },
      { timestamp: "2026-01-01T04:00:00Z", count: 5 },
    ];
    const bucketed = bucketVolumePoints(points, 2);
    expect(bucketed).toEqual([
      { timestamp: "2026-01-01T00:00:00Z", count: 6 },
      { timestamp: "2026-01-01T03:00:00Z", count: 9 },
    ]);
  });
});

describe("mapAnnotationsToBuckets", () => {
  it("returns empty map when buckets or annotations are empty", () => {
    expect(mapAnnotationsToBuckets([], [makeAnnotation("1", "2026-01-01T00:00:00Z")]).size).toBe(0);
    expect(
      mapAnnotationsToBuckets([{ timestamp: "2026-01-01T00:00:00Z", count: 1 }], []).size,
    ).toBe(0);
  });

  it("maps each annotation to the closest bucket and ignores invalid timestamps", () => {
    const buckets: VolumePoint[] = [
      { timestamp: "2026-01-01T00:00:00Z", count: 10 },
      { timestamp: "2026-01-01T02:00:00Z", count: 20 },
    ];
    const annotations = [
      makeAnnotation("a1", "2026-01-01T00:15:00Z"),
      makeAnnotation("a2", "2026-01-01T01:45:00Z"),
      makeAnnotation("bad", "not-a-date"),
    ];
    const result = mapAnnotationsToBuckets(buckets, annotations);
    expect(result.get(0)?.map((a) => a.id)).toEqual(["a1"]);
    expect(result.get(1)?.map((a) => a.id)).toEqual(["a2"]);
    expect(result.size).toBe(2);
  });
});

describe("computeWaveAnnotationPositions", () => {
  it("returns empty array when fewer than 2 points or no annotations", () => {
    expect(computeWaveAnnotationPositions([], [makeAnnotation("1", "2026-01-01T00:00:00Z")])).toEqual([]);
    expect(
      computeWaveAnnotationPositions(
        [{ timestamp: "2026-01-01T00:00:00Z", count: 1 }],
        [makeAnnotation("1", "2026-01-01T00:00:00Z")],
      ),
    ).toEqual([]);
  });

  it("computes clamped horizontal SVG coordinates", () => {
    const points: VolumePoint[] = [
      { timestamp: "2026-01-01T00:00:00Z", count: 1 },
      { timestamp: "2026-01-01T02:00:00Z", count: 2 },
    ];
    const annotations = [
      makeAnnotation("before", "2025-12-31T23:00:00Z"),
      makeAnnotation("mid", "2026-01-01T01:00:00Z"),
      makeAnnotation("after", "2026-01-01T05:00:00Z"),
      makeAnnotation("invalid", "invalid"),
    ];
    const positions = computeWaveAnnotationPositions(points, annotations, 800);
    expect(positions.map((p) => ({ id: p.ann.id, x: p.x }))).toEqual([
      { id: "before", x: 0 },
      { id: "mid", x: 400 },
      { id: "after", x: 800 },
    ]);
  });
});

describe("formatDeltaBadge", () => {
  it("returns null for undefined, null, or NaN", () => {
    expect(formatDeltaBadge(undefined)).toBeNull();
    expect(formatDeltaBadge(null)).toBeNull();
    expect(formatDeltaBadge(Number.NaN)).toBeNull();
  });

  it("formats positive, zero, and negative deltas", () => {
    expect(formatDeltaBadge(12)).toEqual({ text: "+12%", positive: true });
    expect(formatDeltaBadge(0)).toEqual({ text: "+0%", positive: true });
    expect(formatDeltaBadge(-5.5)).toEqual({ text: "-5.5%", positive: false });
  });
});
