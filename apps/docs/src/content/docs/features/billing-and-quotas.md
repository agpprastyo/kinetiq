---
title: Monetisasi Cloud, Billing & Kuota
description: Integrasi payment gateway Midtrans & Stripe, tier paket langganan, dan penegakan kuota event bulanan.
---

Fitur **Cloud Monetization & Billing** (Fase 4) mengelola kuota penggunaan event bulanan, batasan rate-limiting, dan integrasi multi-gateway pembayaran.

---

## 1. Paket & Penegakan Kuota (*Quota Enforcement*)

Setiap workspace memiliki kuota event bulanan:
- **Free / Starter Tier**: 100.000 events / bulan.
- **Pro Tier**: 5.000.000 events / bulan.
- **Enterprise**: Kustom dengan dukungan dedicated ingestion endpoints.

Ketika kuota penggunaan mencapai 100%, sistem otomatis memberikan peringatan di dashboard dan secara halus menolak event baru dengan status HTTP `403 Forbidden: Monthly quota exceeded`.

---

## 2. Multi-Payment Gateway (Midtrans & Stripe)

Sistem billing mendukung transaksi lokal dan internasional:
- **Midtrans Snap / Core API**: Pembayaran lokal via QRIS, Virtual Account Bank (BCA, Mandiri, BNI, BRI), dan e-Wallet.
- **Stripe Checkout / Customer Portal**: Kartu kredit global dan langganan berulang otomatis (*recurring subscription*).
