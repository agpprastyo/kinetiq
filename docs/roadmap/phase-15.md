## 📋 Fase 15: Deep Product Analytics — User Explorer & Activity Timeline View *(Fitur Baru)*



Memberikan visibilitas 360 derajat terhadap perilaku setiap pengguna aplikasi:

- [ ] **1. User Explorer Directory (`/app/projects/[projectId]/users`)**:
  - Daftar seluruh user / pelanggan yang terlacak berdasarkan `distinct_id`.
  - Pencarian cepat berdasarkan ID, email, atau atribut first-seen / last-seen.
  - Ringkasan metrik per-user: Total events, session count, dan properti user profil (`identify()` payload).
- [ ] **2. Vertical Interactive Activity Timeline**:
  - Visualisasi kronologis vertikal seluruh event yang dilakukan oleh user terpilih (misal: `signup` $\rightarrow$ `dashboard_viewed` $\rightarrow$ `plan_upgraded`).
  - Drawer inspeksi detail payload properties dan timestamp presisi per-event.

---

