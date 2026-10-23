---
title: Platform Operations & Support (/ops)
description: Hardened internal operations portal, tenant session impersonation, and emergency 2FA recovery.
---

Following Phase 6 & Phase 7 milestones, all platform-level staff operations are segregated into the dedicated **/ops** control panel.

---

## 1. Architectural Segregation

The `/ops` portal is restricted to platform staff with verified privileges (`role = 'superadmin'` or `isPlatformStaff = true`):
- **Complete Isolation**: Segregated routing, state stores, and controllers from regular tenant views (`/app/*`).
- **Zero Cross-Tenant Leakage**: Prevents tenant-level users from accessing internal outboxes, administrative rosters, or DLQ traces (remediates Issue #45).

---

## 2. Platform Support Tools (Phase 7)

### A. Live Session Impersonation
Enables platform engineers to impersonate tenant user sessions directly to reproduce elusive UI/API bugs:
- Every impersonation session records strict immutable audit logs with operator identity, reason, and start/stop timestamps.
- A prominent red banner warns operators that delegated credentials are in effect.

### B. Emergency 2FA Account Recovery
When tenant administrators lose access to their TOTP authenticator devices, platform staff can perform emergency 2FA resets. Every reset requires **mandatory written justification** for compliance governance.
