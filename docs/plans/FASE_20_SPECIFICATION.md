# Technical Specification: Fase 20 — SDK Telemetry Resilience & Offline Persistence

> **Template Reference**: API & Platform Capability PRD (`docs/templates/PRD_API_TEMPLATE.md`)
> **Target Worktree**: `Core Dev`
> **Owner (PM)**: `project-manager`
> **Status**: `Backlog / Specs` -> `Todo`
> **Priority**: `P2-Medium`

---

## 1. Overview & Context

- **Initiative Name**: SDK Telemetry Resilience & Offline Persistence
- **Package**: `packages/sdk` (`@kinetiq/sdk`)
- **Target Release / Fase**: Fase 20
- **Owner**: `project-manager`
- **Target Worktree**: `Core Dev`
- **Priority**: `P2-Medium`

### Summary & Background
Saat ini, `@kinetiq/sdk` menggunakan antrean buffer murni di dalam memori (`this.queue: IngestEvent[] = []`). 
Ketika aplikasi web atau single-page app (SPA) berjalan di lingkungan koneksi tidak stabil (misal: mode pesawat, koneksi seluler terputus di terowongan, atau pengguna menutup/me-refresh tab browser sebelum antrean ter-flush):
1. **Data Loss on Tab Refresh/Unload**: Semua event yang belum terkirim di dalam memori JavaScript akan hilang permanen saat tab ditutup atau di-reload.
2. **Offline Data Dropping**: Ketika perangkat offline dalam jangka waktu agak lama, antrean memori mencapai batas `maxQueueSize` (default 1000) dan mulai membuang event lama (*FIFO drop*).
3. **No Automatic Network Reconnect Listener**: SDK hanya mengandalkan interval timer pasif (`setInterval`) tanpa mendengarkan event native browser `window.addEventListener('online')` untuk langsung memicu pengiriman segera (*immediate sync*) saat koneksi kembali pulih.
4. **Browser Unload Hook Absence**: Tidak ada penggunaan `navigator.sendBeacon` atau `fetch(..., { keepalive: true })` saat event browser `pagehide` / `visibilitychange` terpicu.

---

## 2. Consumers & Developer Jobs

- **Primary Consumers**: Web Browser Clients (Svelte, React, Vue, Next.js, static HTML), Mobile Web/PWA, Node.js/Bun Server-side environments.
- **Developer Job**: Developer cukup memanggil `kinetiq.track('order_placed', { ... })` dan dapat mempercayai bahwa event tersebut tidak akan hilang meskipun user langsung menutup tab atau sedang offline tanpa koneksi internet.

---

## 3. Goals & Non-Goals

### Goals
1. **Pluggable Persistence Adapter**:
   - Mendukung penyimpanan persisten lokal yang dapat dikonfigurasi:
     - `indexedDB` (rekomendasi untuk web browser modern, kapasitas besar & asinkron).
     - `localStorage` (fallback jika IndexedDB tidak tersedia/diblokir).
     - `memory` (default untuk lingkungan Node.js / Bun server-side).
2. **Transparent Network Reconnect Listener**:
   - Otomatis mendaftarkan event listener `online` di lingkungan browser untuk segera melakukan `flush()` saat internet tersambung kembali.
3. **Safe Page Lifecycle & Beacon Unload**:
   - Mendaftarkan listener `visibilitychange` (`document.visibilityState === 'hidden'`) atau `pagehide` untuk mengosongkan antrean menggunakan `fetch` dengan opsi `{ keepalive: true }` atau `navigator.sendBeacon`.
4. **Exponential Backoff with Jitter for Retries**:
   - Mencegah fenomena *thundering herd* saat server pulih dengan menambahkan jitter acak pada retry backoff.
5. **Universal Compatibility**:
   - Berfungsi mulus di Node.js, Bun, Cloudflare Workers, dan Browser tanpa menghasilkan runtime error `window is not defined`.

### Non-Goals (Out of Scope)
- Sinkronisasi peer-to-peer antar tab (cukup shared storage buffer di IndexedDB/localStorage).
- Enkripsi end-to-end database client IndexedDB pada rilis V1.

---

## 4. API Contract & SDK Configuration (`packages/sdk`)

### Konfigurasi Baru (`KinetiqConfig`)
```typescript
export type StorageType = 'indexeddb' | 'localstorage' | 'memory';

export interface KinetiqConfig {
  apiKey: string;
  endpoint?: string;
  flushIntervalMs?: number;
  maxBatchSize?: number;
  maxQueueSize?: number;
  defaultUserId?: string;

  // New in Fase 20: Persistence & Resilience
  storage?: StorageType; // Default: 'indexeddb' in browser, 'memory' in server
  storageKey?: string;   // Default: 'kinetiq_telemetry_events'
  autoSyncOnOnline?: boolean; // Default: true (listen to 'online' event)
  flushOnPageHide?: boolean;  // Default: true (keepalive / sendBeacon on close)
}
```

---

## 5. Architectural Components (`packages/sdk/src/`)

### A. Storage Engine Interface (`storage/index.ts`)
```typescript
export interface StorageEngine {
  init(): Promise<void>;
  enqueue(events: IngestEvent[]): Promise<void>;
  dequeue(count: number): Promise<IngestEvent[]>;
  requeue(events: IngestEvent[]): Promise<void>;
  count(): Promise<number>;
  clear(): Promise<void>;
}
```
- **Implementasi**:
  1. `MemoryStorage`: Array in-memory sederhana (kompatibel untuk Node/SSR).
  2. `LocalStorageAdapter`: Serialized JSON array dengan penanganan `QuotaExceededError`.
  3. `IndexedDBStorage`: Object store `kinetiq_store` menggunakan API `indexedDB` native ringan tanpa library eksternal besar.

### B. Lifecycle & Network Listener (`client.ts`)
- Di dalam constructor browser:
  ```typescript
  if (typeof window !== 'undefined' && typeof window.addEventListener === 'function') {
    if (this.config.autoSyncOnOnline) {
      window.addEventListener('online', () => {
        void this.flush();
      });
    }

    if (this.config.flushOnPageHide) {
      const handleVisibilityChange = () => {
        if (document.visibilityState === 'hidden') {
          this.flushKeepAlive();
        }
      };
      document.addEventListener('visibilitychange', handleVisibilityChange);
      window.addEventListener('pagehide', () => this.flushKeepAlive());
    }
  }
  ```

### C. Reliable Page Unload Flusher (`client.ts`)
- `flushKeepAlive()` menggunakan `fetch(url, { method: 'POST', body, keepalive: true, headers })` untuk memastikan request tetap diselesaikan oleh browser meskipun dokumen dihentikan.

---

## 6. Edge Cases & Guardrails

- **Edge Case 1 (Incognito / Disabled Storage)**: Jika pengguna berada di mode Incognito atau browser memblokir IndexedDB (`SecurityError`), SDK harus secara transparan fallback ke `LocalStorageAdapter`, dan jika gagal kembali fallback ke `MemoryStorage` tanpa melempar unhandled exception.
- **Edge Case 2 (SSR & Multi-runtime)**: SDK harus aman saat diimpor di server SvelteKit/Next.js (`typeof window === 'undefined'`), tidak boleh ada referensi langsung ke `window` atau `document` di top-level script scope.
- **Guardrail**: Batas antrean IndexedDB maksimal 5.000 event untuk mencegah penggunaan memori disk berlebih pada perangkat klien.

---

## 7. Acceptance Criteria (Checklist)

- [ ] Interface `StorageEngine` dan implementasi `MemoryStorage`, `LocalStorageAdapter`, dan `IndexedDBStorage` dibuat bersih.
- [ ] Fallback berjenjang: `IndexedDB` $\rightarrow$ `localStorage` $\rightarrow$ `Memory` jika storage native tidak tersedia.
- [ ] Unit Test `Offline Queuing`:
  - Saat `fetch` disimulasikan gagal/offline, event tersimpan di storage engine.
  - Saat `online` dipicu atau koneksi pulih, event di-dequeue dan terkirim ke backend.
- [ ] Unit Test `Page Unload`:
  - `flushKeepAlive` dipanggil saat `visibilitychange` (`hidden`) terdeteksi.
- [ ] Zero Memory Leak: Event terlama dibuang secara elegan jika kapasitas melebihi `maxQueueSize`.
- [ ] SSR Safety: Eksekusi SDK di Bun/Node tanpa browser mock tidak menghasilkan runtime error `window is not defined`.
- [ ] Seluruh unit test SDK lulus: `cd packages/sdk && bun test`.
- [ ] Build SDK lulus tanpa type error: `cd packages/sdk && bun run build`.
- [ ] Frontend apps/web typecheck & build lulus: `cd apps/web && bun run check && bun run build`.
