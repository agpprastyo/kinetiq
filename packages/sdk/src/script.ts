import { KinetiqClient } from './client';

export type QueuedCall = [method: string, ...args: unknown[]];

function extractDeclarativeProps(el: Element): Record<string, unknown> {
  const props: Record<string, unknown> = {
    tag: el.tagName.toLowerCase(),
  };
  for (let i = 0; i < el.attributes.length; i++) {
    const attr = el.attributes[i];
    if (attr.name.startsWith('data-kinetiq-') && attr.name !== 'data-kinetiq-event') {
      const key = attr.name.slice('data-kinetiq-'.length).replace(/-/g, '_');
      if (key) props[key] = attr.value;
    }
  }
  return props;
}

export function initFromScript(doc: Document, win: Window & Record<string, any>): KinetiqClient | null {
  const scriptEl =
    (doc.currentScript as HTMLScriptElement | null) ||
    (doc.querySelector('script[data-key]') as HTMLScriptElement | null);
  if (!scriptEl) return null;

  const apiKey = scriptEl.getAttribute('data-key')?.trim();
  if (!apiKey) return null;

  let endpoint = scriptEl.getAttribute('data-endpoint')?.trim() || '';
  if (!endpoint) {
    try {
      const src = scriptEl.getAttribute('src');
      endpoint = src ? new URL(src, win.location?.href || 'http://localhost').origin : win.location?.origin || '';
    } catch {
      endpoint = win.location?.origin || '';
    }
  }

  const client = new KinetiqClient({
    apiKey,
    endpoint,
    autocapture: scriptEl.getAttribute('data-spa') !== 'false',
    respectDoNotTrack: scriptEl.getAttribute('data-dnt') !== 'false',
  });

  // Replay any calls queued before the script finished loading:
  // window.kinetiq = window.kinetiq || []; window.kinetiq.push(['track', 'cta_click', { plan: 'pro' }]);
  const preQueue = Array.isArray(win.kinetiq) ? (win.kinetiq as QueuedCall[]) : [];
  for (const item of preQueue) {
    if (!Array.isArray(item) || typeof item[0] !== 'string') continue;
    const [method, ...args] = item;
    if (method === 'track' && typeof args[0] === 'string') {
      client.track(args[0], (args[1] as Record<string, unknown>) || {});
    } else if (method === 'identify' && typeof args[0] === 'string') {
      client.identify(args[0], (args[1] as Record<string, unknown>) || {});
    } else if (method === 'optOut') {
      client.optOut();
    } else if (method === 'optIn') {
      client.optIn();
    } else if (method === 'flush') {
      void client.flush();
    }
  }
  win.kinetiq = client;

  // Declarative HTML click tracking: data-kinetiq-event="cta_click" data-kinetiq-plan="pro"
  doc.addEventListener('click', (event: Event) => {
    const target = event.target as Element | null;
    const trackedEl = target?.closest?.('[data-kinetiq-event]');
    if (!trackedEl) return;
    const eventName = trackedEl.getAttribute('data-kinetiq-event')?.trim();
    if (!eventName) return;
    client.track(eventName, extractDeclarativeProps(trackedEl));
  });

  return client;
}

if (typeof window !== 'undefined' && typeof document !== 'undefined') {
  initFromScript(document, window as Window & Record<string, any>);
}
