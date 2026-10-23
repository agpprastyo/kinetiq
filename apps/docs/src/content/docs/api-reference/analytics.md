---
title: Analytics Query API
description: Dokumentasi endpoint REST API untuk mengambil metrik analitik teragregasi.
---

API Server menyediakan endpoint kueri analitik berbasis JSON dengan dukungan parameter rentang waktu (`from`, `to`), filter event, dan pengelompokan breakdown.

## 1. Summary Metrics
`GET /api/v1/projects/:projectId/summary`
Mengembalikan total event, unique users, dan rata-rata event per sesi.

## 2. Event Volume Timeline
`GET /api/v1/projects/:projectId/volume?interval=hourly`
Mengembalikan seri data waktu event untuk perenderan grafik.

## 3. Top Events Breakdown
`GET /api/v1/projects/:projectId/top-events?limit=10`
Mengembalikan peringkat nama event paling sering muncul beserta persentase kontribusinya.
