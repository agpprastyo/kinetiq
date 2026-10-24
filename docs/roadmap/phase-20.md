## 📋 Fase 20: SDK Telemetry Resilience & Offline Persistence *(Improvement)*



Mencegah hilangnya event di browser saat terjadi network drop atau penutupan tab secara tiba-tiba:

- [ ] **1. Pluggable Local Storage Engine (`IndexedDB` / `localStorage` / `Memory`)**:
  - Penyimpanan event asinkron ke storage browser klien jika network offline, dengan auto-sync instan saat event `online` terdeteksi.
- [ ] **2. Beacon API & Page Lifecycle Unload**:
  - Pemanggilan `fetch(..., { keepalive: true })` atau `navigator.sendBeacon` pada event `visibilitychange` / `pagehide` agar payload terakhir tetap terkirim saat tab ditutup.

---

