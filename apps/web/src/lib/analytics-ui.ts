import type { ProjectAnnotation, VolumePoint } from "$lib/api";

export interface WaveAnnotationPosition {
  ann: ProjectAnnotation;
  x: number;
}

export interface DeltaBadge {
  text: string;
  positive: boolean;
}

type LegacyVolumePoint = VolumePoint & { bucket?: string };

function pointTimestamp(p: LegacyVolumePoint): string {
  return p.timestamp || p.bucket || "";
}

/**
 * Down-samples or buckets volume points into at most `maxBars` pill bars
 * by summing counts in contiguous chunks.
 */
export function bucketVolumePoints(points: VolumePoint[], maxBars = 8): VolumePoint[] {
  if (!points || points.length === 0 || maxBars <= 0) return [];
  if (points.length <= maxBars) return points;

  const chunkSize = Math.ceil(points.length / maxBars);
  const result: VolumePoint[] = [];
  for (let i = 0; i < points.length; i += chunkSize) {
    const slice = points.slice(i, i + chunkSize);
    const sum = slice.reduce((acc, p) => acc + p.count, 0);
    result.push({
      timestamp: pointTimestamp(slice[0]),
      count: sum,
    });
  }
  return result;
}

/**
 * Maps each annotation with a valid `occurred_at` timestamp onto the closest
 * bar bucket index.
 */
export function mapAnnotationsToBuckets(
  buckets: VolumePoint[],
  annotations: ProjectAnnotation[],
): Map<number, ProjectAnnotation[]> {
  const map = new Map<number, ProjectAnnotation[]>();
  if (!annotations || annotations.length === 0 || !buckets || buckets.length === 0) {
    return map;
  }

  const bucketTimes = buckets.map((b) => new Date(pointTimestamp(b)).getTime());
  for (const ann of annotations) {
    const ts = new Date(ann.occurred_at).getTime();
    if (Number.isNaN(ts)) continue;

    let bestIdx = 0;
    let bestDiff = Infinity;
    for (let i = 0; i < bucketTimes.length; i++) {
      const bt = bucketTimes[i];
      if (Number.isNaN(bt)) continue;
      const diff = Math.abs(ts - bt);
      if (diff < bestDiff) {
        bestDiff = diff;
        bestIdx = i;
      }
    }
    if (!Number.isFinite(bestDiff)) continue;

    const existing = map.get(bestIdx) || [];
    existing.push(ann);
    map.set(bestIdx, existing);
  }
  return map;
}

/**
 * Computes clamped horizontal SVG coordinates `[0, width]` for annotations
 * along a wave chart's time span.
 */
export function computeWaveAnnotationPositions(
  points: VolumePoint[],
  annotations: ProjectAnnotation[],
  width = 800,
): WaveAnnotationPosition[] {
  if (!annotations || annotations.length === 0 || !points || points.length < 2) {
    return [];
  }

  const firstTs = new Date(pointTimestamp(points[0])).getTime();
  const lastTs = new Date(pointTimestamp(points[points.length - 1])).getTime();
  if (Number.isNaN(firstTs) || Number.isNaN(lastTs)) return [];

  const span = Math.max(lastTs - firstTs, 1);
  const positions: WaveAnnotationPosition[] = [];
  for (const ann of annotations) {
    const ts = new Date(ann.occurred_at).getTime();
    if (Number.isNaN(ts)) continue;
    const ratio = Math.min(1, Math.max(0, (ts - firstTs) / span));
    positions.push({ ann, x: ratio * width });
  }
  return positions;
}

/**
 * Formats a period-over-period percentage delta for KPI badge rendering.
 */
export function formatDeltaBadge(delta?: number | null): DeltaBadge | null {
  if (delta === undefined || delta === null || Number.isNaN(delta)) {
    return null;
  }
  const positive = delta >= 0;
  return {
    text: `${positive ? "+" : ""}${delta}%`,
    positive,
  };
}
