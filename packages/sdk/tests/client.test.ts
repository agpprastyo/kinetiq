import { describe, it, expect, vi, beforeEach } from 'vitest';
import { StreamPulseClient } from '../src/client';

describe('StreamPulseClient', () => {
  beforeEach(() => {
    vi.restoreAllMocks();
  });

  it('buffers events and flushes payload to endpoint', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ status: 'success', data: { ingested: 1 } }),
    });
    globalThis.fetch = fetchMock;

    const client = new StreamPulseClient({
      apiKey: 'sp_live_test123',
      endpoint: 'http://localhost:8080',
      flushIntervalMs: 0, // Manual flush only for test
    });

    client.track('button_clicked', { button_id: 'hero_cta' });
    await client.flush();

    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, options] = fetchMock.mock.calls[0];
    expect(url).toBe('http://localhost:8080/api/v1/ingest');
    expect(options.headers['Authorization']).toBe('Bearer sp_live_test123');
    
    const body = JSON.parse(options.body);
    expect(body.events).toHaveLength(1);
    expect(body.events[0].event_name).toBe('button_clicked');
    expect(body.events[0].properties).toEqual({ button_id: 'hero_cta' });
  });

  it('automatically flushes when maxBatchSize is reached', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ status: 'success', data: { ingested: 2 } }),
    });
    globalThis.fetch = fetchMock;

    const client = new StreamPulseClient({
      apiKey: 'sp_live_test123',
      endpoint: 'http://localhost:8080',
      maxBatchSize: 2,
      flushIntervalMs: 0,
    });

    client.track('event_1');
    expect(fetchMock).not.toHaveBeenCalled();

    client.track('event_2');
    // Allow microtask to run
    await Promise.resolve();

    expect(fetchMock).toHaveBeenCalledTimes(1);
  });
});
