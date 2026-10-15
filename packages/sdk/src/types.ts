export interface ClientConfig {
  apiKey: string;
  endpoint?: string;
  flushIntervalMs?: number;
  maxBatchSize?: number;
}

export interface IngestEvent {
  event_name: string;
  timestamp?: string;
  user_id?: string;
  properties?: Record<string, unknown>;
}
