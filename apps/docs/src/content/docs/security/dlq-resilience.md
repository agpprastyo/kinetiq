---
title: Dead-Letter Queue (DLQ) & Resilience
description: Penanganan kegagalan antrean, isolasi event korup, dan mekanisme replay.
---

Jika sebuah event gagal diproses (misalnya karena payload malformed), background worker tidak akan menghentikan konsumsi antrean data lainnya.

Event bermasalah dialihkan ke **Dead-Letter Queue (DLQ)** dengan informasi jejak error lengkap. Administrator platform di portal `/ops` dapat menginspeksi error dan mengeksekusi **Replay DLQ** setelah penyebab masalah diperbaiki.
