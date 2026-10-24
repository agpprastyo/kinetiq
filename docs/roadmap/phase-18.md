## 📋 Fase 18: Enterprise Compliance — Workspace Audit Trail & Activity Logs *(Improvement)*



Memberikan akuntabilitas dan jejak forensik bagi Workspace Owner & Admin terhadap seluruh tindakan sensitif:

- [ ] **1. Dedicated Workspace Audit Logging Interceptor**:
  - Tabel `workspace_audit_logs` untuk mencatat mutasi API key (create/revoke), pengelolaan member & role, perubahan billing plan, dan update alert rules / storage sync.
  - Pencatatan konteks aktor: Actor ID, Email, IP Address, User Agent, dan metadata perubahan sebelum/sesudah.
- [ ] **2. Workspace Audit Logs UI**:
  - Tab *"Audit Logs"* di `/app/settings` dengan filter jenis aksi, pencarian aktor, dan drawer inspeksi diff JSON metadata.

---

