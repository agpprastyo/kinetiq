## 📋 Fase 13: Developer Experience & Alerting Resilience *(Improvement)*



Meningkatkan kenyamanan developer saat melakukan debugging live dan keandalan sistem notifikasi:

- [ ] **1. Real-Time Live Stream Inspector & Filter**:
  - Filter instan di sisi klien pada halaman `/app/projects/[projectId]/live` berdasarkan `event_name`, `distinct_id`, atau nilai properti.
  - Kontrol stream interaktif: tombol *"Pause/Resume Stream"* untuk membekukan feed tanpa memutus koneksi SSE.
  - Fitur *"Copy as cURL"* dan *"Copy Raw JSON"* per-event untuk mempermudah reproduksi bug integrasi SDK.
- [ ] **2. Alerting Resilience & Smart Snooze / Recovery**:
  - Notifikasi *"Resolved / Recovered"* otomatis saat traffic atau kondisi alert kembali normal di bawah threshold.
  - Fitur *"Snooze Alert"* (pilihan: 1 jam, 6 jam, 24 jam) langsung dari dashboard agar tim on-call tidak terganggu *alert fatigue*.
  - Live preview payload uji coba alert sebelum rule disimpan.

---

