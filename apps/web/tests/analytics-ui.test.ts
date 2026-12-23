import { describe, expect, it } from "bun:test";
import type { ProjectAnnotation, VolumePoint } from "../src/lib/api";
import {
  bucketVolumePoints,
  computeWaveAnnotationPositions,
  formatDeltaBadge,
  mapAnnotationsToBuckets,
} from "../src/lib/analytics-ui";

function makeAnnotation(overrides: Partial<ProjectAnnotation> = {}): ProjectAnnotation {
  return {
    id: "ann-1",
    project_id: "proj-1",
    label: "v1.4.0 Release",
    category: "release",
    occurred_at: "2026-06-01T12:00:00Z",
    created_at: "2026-06-01T12:00:00Z",
    ...overrides,
  };
}

describe("analytics-ui pure helpers (Refs #158)", () => {
  describe("bucketVolumePoints", () => {
    it("returns empty array for empty points or non-positive maxBars", () => {
      expect(bucketVolumePoints([])).toEqual([]);
      expect(bucketVolumePoints([{ timestamp: "2026-06-01T00:00:00Z", count: 5 }], 0)).toEqual([]);
    });

    it("returns points unchanged when length <= maxBars", () => {
      const points: VolumePoint[] = [
        { timestamp: "2026-06-01T00:00:00Z", count: 10 },
        { timestamp: "2026-06-01T01:00:00Z", count: 20 },
      ];
      expect(bucketVolumePoints(points, 8)).toEqual(points);
    });

    it("sums contiguous chunks when length > maxBars and preserves legacy bucket timestamps", () => {
      const points = Array.from({ length: 10 }, (_, i) => ({
        timestamp: "",
        bucket: `2026-06-01T0${i}:00:00Z`,
        count: i + 1,
      })) as VolumePoint[];

      const buckets = bucketVolumePoints(points, 4);
      // chunkSize = ceil(10/4) = 3 -> chunks of [3, 3, 3, 1]
      expect(buckets).toEqual([
        { timestamp: "2026-06-01T00:00:00Z", count: 1 + 2 + 3 },
        { timestamp: "2026-06-01T03:00:00Z", count: 4 + 5 + 6 },
        { timestamp: "2026-06-01T06:00:00Z", count: 7 + 8 + 9 },
        { timestamp: "2026-06-01T09:00:00Z", count: 10 },
      ]);
    });
  });

  describe("mapAnnotationsToBuckets", () => {
    const buckets: VolumePoint[] = [
      { timestamp: "2026-06-01T00:00:00Z", count: 5 },
      { timestamp: "2026-06-01T06:00:00Z", count: 10 },
      { timestamp: "2026-06-01T12:00:00Z", count: 15 },
    ];

    it("returns empty map when buckets or annotations are empty", () => {
      expect(mapAnnotationsToBuckets([], [makeAnnotation()]).size).toBe(0);
      expect(mapAnnotationsToBuckets(buckets, []).size).toBe(0);
    });

    it("maps annotations to nearest bucket and skips invalid timestamps", () => {
      const a1 = makeAnnotation({ id: "a1", occurred_at: "2026-06-01T05:30:00Z" });
      const a2 = makeAnnotation({ id: "a2", occurred_at: "2026-06-01T11:45:00Z" });
      const a3 = makeAnnotation({ id: "a3", occurred_at: "2026-06-01T12:10:00Z" });
      const invalid = makeAnnotation({ id: "bad", occurred_at: "not-a-date" });

      const mapped = mapAnnotationsToBuckets(buckets, [a1, a2, a3, invalid]);
      expect(mapped.get(0)).toBeUndefined();
      expect(mapped.get(1)?.map((a) => a.id)).toEqual(["a1"]);
      expect(mapped.get(2)?.map((a) => a.id)).toEqual(["a2", "a3"]);
    });
  });

  describe("computeWaveAnnotationPositions", () => {
    const points: VolumePoint[] = [
      { timestamp: "2026-06-01T00:00:00Z", count: 5 },
      { timestamp: "2026-06-01T10:00:00Z", count: 15 },
    ];

    it("returns empty array when fewer than 2 points or invalid point timestamps", () => {
      expect(computeWaveAnnotationPositions([points[0]], [makeAnnotation()])).toEqual([]);
      expect(
        computeWaveAnnotationPositions(
          [
            { timestamp: "invalid", count: 1 },
            { timestamp: "2026-06-01T10:00:00Z", count: 2 },
          ],
          [makeAnnotation()],
        ),
      ).toEqual([]);
    });

    it("computes proportional x coordinates and clamps out-of-range timestamps", () => {
      const before = makeAnnotation({ id: "before", occurred_at: "2026-05-31T23:00:00Z" });
      const mid = makeAnnotation({ id: "mid", occurred_at: "2026-06-01T05:00:00Z" });
      const after = makeAnnotation({ id: "after", occurred_at: "2026-06-01T12:00:00Z" });
      const invalid = makeAnnotation({ id: "bad", occurred_at: "nope" });

      const positions = computeWaveAnnotationPositions(points, [before, mid, after, invalid], 800);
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

    it("formats zero, positive, and negative deltas", () => {
      expect(formatDeltaBadge(0)).toEqual({ text: "+0%", positive: true });
      expect(formatDeltaBadge(24.5)).toEqual({ text: "+24.5%", positive: true });
      expect(formatDeltaBadge(-12.3)).toEqual({ text: "-12.3%", positive: false });
    });
  });
});
