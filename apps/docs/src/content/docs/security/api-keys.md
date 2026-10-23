---
title: Manajemen & Rotasi API Key
description: Rotasi kunci API tanpa downtime dengan masa tenggang validitas ganda.
---

API Key proyek (`sp_live_...`) digunakan untuk mengautentikasi pengiriman event dari SDK klien ke Ingestion Gateway.

## Rotasi Kunci Tanpa Downtime (*Zero-Downtime Rotation*)

Saat merotasi kunci API:
1. Sistem menerbitkan kunci API baru secara instan.
2. Kunci lama diberikan masa transisi tenggang sebelum dinonaktifkan secara permanen.
3. Tim dev dapat memperbarui environment variable aplikasi klien tanpa ada event yang terbuang (*dropped*).
