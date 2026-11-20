---
title: Live Inspector & Smart Snooze
description: Developer experience tooling mencakup Live Payload Inspector dan Smart Snooze otomatis pada aturan alert.
---

import { Tabs, TabItem, Steps, Card } from '@astrojs/starlight/components';

Fitur **Live Payload Inspector & Smart Snooze** dirancang untuk mempermudah developer mendiagnosis masalah payload serta mencegah kelelahan notifikasi (*alert fatigue*) saat insiden sedang ditangani.

---

## 1. Live Payload Inspector

Sebelum Fase 13, developer harus mengecek log server untuk melihat isi event mentah. Dengan **Live Payload Inspector**:
- Anda dapat mengklik event apa pun di feed *Live Stream Tail*.
- Panel drawer samping akan terbuka menampilkan JSON payload yang telah diformat rapi dengan tombol *Copy JSON*.
- Mendukung filter instan berdasarkan nama event, user ID, atau kata kunci properti secara real-time.

```mermaid
sequenceDiagram
    autonumber
    participant Client as Web / Mobile Client
    participant Dashboard as Kinetiq Live Tail
    participant Dev as Developer / QA

    Client->>Dashboard: Telemetry Event Stream (SSE)
    Dashboard->>Dashboard: Render Live Tile
    Dev->>Dashboard: Klik Event Tile
    Dashboard->>Dev: Buka Drawer Inspector & Tampilkan Parsed JSON
```

---

## 2. Smart Snooze & Recovery pada Alert

Saat insiden sistem sedang dalam perbaikan aktif oleh tim engineer, rentetan notifikasi alert yang terus berbunyi setiap menit bisa sangat mengganggu.

### Mekanisme Smart Snooze

Anda dapat menunda (*snooze*) aturan alert langsung dari Dashboard atau via REST API:

1. Klik tombol **Snooze Alert** pada kartu peringatan.
2. Pilih durasi penundaan: **30 Menit**, **1 Jam**, **4 Jam**, atau **24 Jam**.
3. Selama periode snooze aktif:
   - Evaluator background tetap mencatat metrik tetapi **tidak akan mengirimkan payload webhook ulang**.
   - Status badge di dashboard berubah menjadi <span style="color:#eab308;font-weight:bold;">SNOOZED</span>.

---

## 3. Eksekusi Snooze via REST API

```bash title="Terminal"
curl -X POST http://localhost:8080/api/v1/projects/YOUR_PROJECT_ID/alerts/rules/RULE_ID/snooze \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_SESSION_TOKEN" \
  -d '{
    "duration_minutes": 60,
    "reason": "Sedang dalam maintenance database dan deployment hotfix"
  }'
```

#### Respon Konfirmasi

```json title="Response 200 OK"
{
  "rule_id": "rule_err_spike_01",
  "status": "snoozed",
  "snoozed_until": "2026-10-23T21:30:00Z",
  "message": "Alert rule successfully silenced for 60 minutes."
}
```
