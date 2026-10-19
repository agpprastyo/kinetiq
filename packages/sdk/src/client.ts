import { TilikConfig, IngestEvent } from './types';

function createEventId(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  return `evt_${Date.now()}_${Math.random().toString(36).slice(2, 10)}`;
}

export class TilikClient {
  private apiKey: string;
  private endpoint: string;
  private queue: IngestEvent[] = [];
  private flushTimer: ReturnType<typeof setInterval> | null = null;
  private maxBatchSize: number;
  private maxQueueSize: number;
  private currentUserId?: string;

  constructor(config: TilikConfig) {
    this.apiKey = config.apiKey;
    this.endpoint = (config.endpoint || 'http://localhost:8080').replace(/\/$/, '');
    this.maxBatchSize = config.maxBatchSize || 50;
    this.maxQueueSize = config.maxQueueSize && config.maxQueueSize > 0 ? config.maxQueueSize : 1000;
    this.currentUserId = config.defaultUserId;

    if (config.flushIntervalMs && config.flushIntervalMs > 0) {
      this.flushTimer = setInterval(() => {
        void this.flush();
      }, config.flushIntervalMs);
    }
  }

  public identify(userId: string, traits?: Record<string, unknown>): void {
    this.currentUserId = userId;
    if (traits && Object.keys(traits).length > 0) {
      this.track('$identify', traits, userId);
    }
  }

  public track(eventName: string, properties?: Record<string, unknown>, userId?: string): void {
    const now = new Date().toISOString();
    const resolvedUser =
      userId ||
      (typeof properties?.distinct_id === 'string' ? properties.distinct_id : undefined) ||
      this.currentUserId;

    this.queue.push({
      event_id: createEventId(),
      event_name: eventName,
      distinct_id: resolvedUser,
      user_id: resolvedUser,
      timestamp: now,
      occurred_at: now,
      properties: properties || {},
    });

    if (this.queue.length > this.maxQueueSize) {
      // Drop oldest events to prevent memory leak
      this.queue = this.queue.slice(this.queue.length - this.maxQueueSize);
    }

    if (this.queue.length >= this.maxBatchSize) {
      void this.flush();
    }
  }

  public getQueueSize(): number {
    return this.queue.length;
  }

  public async flush(): Promise<void> {
    if (this.queue.length === 0) return;
    const batch = [...this.queue];
    this.queue = [];

    const ingestUrl = this.endpoint.endsWith('/api/v1/ingest')
      ? this.endpoint
      : `${this.endpoint}/api/v1/ingest`;

    try {
      const response = await fetch(ingestUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Authorization': `Bearer ${this.apiKey}`,
        },
        body: JSON.stringify({ events: batch }),
      });

      if (!response.ok) {
        // Distinguish retryable vs non-retryable errors
        // 429 (Rate limited) and 5xx (Server error) are retryable
        // 4xx client errors (e.g. 400 Bad Request, 401 Unauthorized, 403 Forbidden) are dropped
        const isRetryable = response.status === 429 || response.status >= 500;
        if (isRetryable) {
          this.requeue(batch);
        }
      }
    } catch {
      // Re-queue on network/connection failure
      this.requeue(batch);
    }
  }

  private requeue(batch: IngestEvent[]): void {
    this.queue.unshift(...batch);
    if (this.queue.length > this.maxQueueSize) {
      this.queue = this.queue.slice(0, this.maxQueueSize);
    }
  }

  public destroy(): void {
    if (this.flushTimer) {
      clearInterval(this.flushTimer);
      this.flushTimer = null;
    }
  }
}

export { TilikClient as Tilik };
/** @deprecated Use Tilik or TilikClient instead */
export { TilikClient as StreamPulseClient };
