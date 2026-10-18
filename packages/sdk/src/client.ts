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
  private currentUserId?: string;

  constructor(config: TilikConfig) {
    this.apiKey = config.apiKey;
    this.endpoint = (config.endpoint || 'http://localhost:8080').replace(/\/$/, '');
    this.maxBatchSize = config.maxBatchSize || 50;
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
        // Re-queue on non-2xx failure
        this.queue.unshift(...batch);
      }
    } catch {
      // Re-queue on network error
      this.queue.unshift(...batch);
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
