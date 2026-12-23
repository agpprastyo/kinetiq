import { describe, expect, it, mock } from 'bun:test';
import { initFromScript } from '../src/script';

describe('kinetiq.js script initializer (Refs #133)', () => {
  it('initializes from data-key, replays window.kinetiq queue, and tracks declarative clicks', async () => {
    const sentPayloads: any[] = [];
    const origFetch = globalThis.fetch;
    globalThis.fetch = mock(async (_url: any, init: any) => {
      sentPayloads.push(JSON.parse(init.body));
      return new Response(JSON.stringify({ ok: true }), { status: 202 });
    }) as any;

    try {
      const clickListeners: Array<(e: any) => void> = [];
      const mockScriptEl = {
        getAttribute: (name: string) => {
          if (name === 'data-key') return 'tlk_live_abc_123';
          if (name === 'src') return 'https://analytics.example.com/kinetiq.js';
          if (name === 'data-spa') return 'false';
          return null;
        },
      };

      const mockDoc = {
        currentScript: mockScriptEl,
        querySelector: () => null,
        addEventListener: (type: string, fn: (e: any) => void) => {
          if (type === 'click') clickListeners.push(fn);
        },
      } as unknown as Document;

      const mockWin: any = {
        location: { href: 'https://app.example.com/', origin: 'https://app.example.com' },
        kinetiq: [
          ['identify', 'user_42', { role: 'founder' }],
          ['track', 'queued_cta', { source: 'hero' }],
        ],
      };

      const client = initFromScript(mockDoc, mockWin);
      expect(client).not.toBeNull();
      expect(mockWin.kinetiq).toBe(client);

      // Trigger a declarative HTML element click
      const trackedEl = {
        tagName: 'BUTTON',
        attributes: [
          { name: 'data-kinetiq-event', value: 'pricing_cta_click' },
          { name: 'data-kinetiq-plan', value: 'pro' },
        ],
        getAttribute: (name: string) => (name === 'data-kinetiq-event' ? 'pricing_cta_click' : null),
      };
      const clickEvent = {
        target: {
          closest: (sel: string) => (sel === '[data-kinetiq-event]' ? trackedEl : null),
        },
      };
      clickListeners.forEach((fn) => fn(clickEvent));

      await client!.flush();
      expect(sentPayloads.length).toBeGreaterThan(0);
      const allEvents = sentPayloads.flatMap((p) => p.events);
      expect(allEvents.some((e: any) => e.event_name === 'queued_cta')).toBe(true);
      expect(
        allEvents.some(
          (e: any) =>
            e.event_name === 'pricing_cta_click' &&
            e.properties?.plan === 'pro' &&
            e.properties?.tag === 'button'
        )
      ).toBe(true);
    } finally {
      globalThis.fetch = origFetch;
    }
  });

  it('returns null safely when data-key is missing', () => {
    const mockDoc = {
      currentScript: null,
      querySelector: () => null,
      addEventListener: () => {},
    } as unknown as Document;

    expect(initFromScript(mockDoc, {} as any)).toBeNull();
  });
});
