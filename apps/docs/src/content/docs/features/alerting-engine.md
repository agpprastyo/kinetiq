---
title: Alerting Engine & Deteksi Onboarding
description: Mesin peringatan multi-kondisi, notifikasi webhook real-time, dan detektor onboarding instan.
---

import { Tabs, TabItem } from '@astrojs/starlight/components';

Fitur **Alerting Engine** (Fase 3) memungkinkan tim teknis dan produk memantau kondisi kritis secara real-time dan menerima peringatan instan ketika metrik tertentu melampaui ambang batas (*threshold*).

---

## 1. Jenis Aturan Peringatan (Alert Rules)

Tilik mendukung evaluasi berkala untuk kondisi-kondisi berikut:
1. **Event Count Spike / Drop**: Memicu peringatan jika volume event tertentu melebihi atau turun di bawah batas normal dalam jangka waktu tertentu (misal: `error_occurred > 50 dalam 5 menit`).
2. **Unique User Threshold**: Memantau lonjakan jumlah pengguna unik.
3. **Real-Time Onboarding Detector**: Mendeteksi saat pengguna baru berhasil mengirimkan event pertama (`first_event_received`) untuk keperluan verifikasi integrasi.

---

## 2. Saluran Pengiriman Notifikasi (Webhook Delivery)

Peringatan dikirimkan dalam format JSON standar via HTTP POST ke webhook endpoint yang didaftarkan (misal: Slack, Discord, atau internal ticketing):

```json
{
  "event": "alert.triggered",
  "project_id": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d",
  "rule_id": "rule_err_spike_01",
  "severity": "critical",
  "title": "Lonjakan Error Terdeteksi",
  "description": "Event error_occurred mencapai 74 (ambang batas: 50) dalam 5 menit terakhir.",
  "occurred_at": "2026-10-23T12:30:00Z"
}
```
