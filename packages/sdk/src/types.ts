export interface TilikConfig {
  apiKey: string;
  endpoint?: string;
  flushIntervalMs?: number;
  maxBatchSize?: number;
  maxQueueSize?: number;
  defaultUserId?: string;
}

/** @deprecated Use TilikConfig instead */
export type ClientConfig = TilikConfig;

export interface IngestEvent {
  event_id?: string;
  event_name: string;
  distinct_id?: string;
  user_id?: string;
  timestamp?: string;
  occurred_at?: string;
  properties?: Record<string, unknown>;
}
