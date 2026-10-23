---
title: Cloud Monetization, Billing & Quotas
description: Multi-gateway payment integrations (Midtrans & Stripe), subscription tiers, and monthly quota enforcement.
---

The **Cloud Monetization & Billing** engine (Phase 4) manages usage quotas, rate-limiting, and billing pipelines.

---

## 1. Subscription Tiers & Quota Enforcement

Every workspace tracks monthly ingestion volume:
- **Free / Starter Tier**: 100,000 events / month.
- **Pro Tier**: 5,000,000 events / month.
- **Enterprise Tier**: Custom volumes with dedicated ingestion pipelines.

When consumption reaches 100%, warning banners surface across the dashboard, and subsequent ingestion requests are rejected with `403 Forbidden: Monthly quota exceeded`.

---

## 2. Multi-Payment Gateway Architecture

- **Midtrans**: Southeast Asian regional payments including QRIS, Virtual Accounts (BCA, Mandiri, BNI, BRI), and e-Wallets.
- **Stripe**: International credit cards and automated recurring subscription lifecycles.
