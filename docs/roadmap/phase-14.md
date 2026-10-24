## 📋 Fase 14: Transactional Mailer Engine & Outbox Reliability Dispatcher *(Improvement)*



Memastikan seluruh email transaksional dan weekly digest terkirim dengan jaminan keandalan tinggi:

- [ ] **1. Asynchronous Outbox Worker & Retries**:
  - Background worker berdedikasi untuk memproses antrean tabel `auth_email_outbox`.
  - Strategi *Exponential Backoff Retry* untuk kegagalan sementara pada SMTP atau provider Resend.
  - Pelacakan status siklus hidup email: `stored` $\rightarrow$ `sending` $\rightarrow$ `sent` / `failed` disertai pencatatan `error_message` mendalam.
- [ ] **2. Outbox Retention & Housekeeping**:
  - Auto-purge riwayat email yang telah berstatus `sent` lebih dari 30 hari guna menjaga kebersihan storage database.

---

