# PNTC Suite: Auth, Setup, 2FA, OAuth & Multi-Tenant RBAC

Target: `kinetiq-server --with-worker` (`KINETIQ_AUTH_MODE=native`, `REDIS_URL=""`, `KINETIQ_WAL_DIR=/tmp/kinetiq-pntc-wal`).

---

## 1. Initial Setup Flow (6 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-AUTH-P01` | Positive | `GET /api/v1/setup/status` on fresh DB | `200 OK` (`needs_setup: true`) without auth cookie |
| `PNTC-AUTH-P02` | Positive | `POST /api/v1/setup` (first admin + org) on fresh DB | `200`/`201` creating first admin & organization |
| `PNTC-AUTH-P03` | Positive | `GET /api/v1/setup/status` after setup | `200 OK` (`needs_setup: false`) |
| `PNTC-AUTH-N01` | Negative | `POST /api/v1/setup` when already initialized | `403`/`409` rejecting re-initialization |
| `PNTC-AUTH-N02` | Negative | `POST /api/v1/setup` with missing/invalid email | `400`/`422` validation error |
| `PNTC-AUTH-N03` | Negative | `POST /api/v1/setup` with weak password (<8 chars) | `400`/`422` validation error |

---

## 2. Sign-Up, Sign-In, Session & Sign-Out (9 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-AUTH-P04` | Positive | `POST /api/auth/sign-up/email` (new user) | `200 OK` returning user + session cookie |
| `PNTC-AUTH-P05` | Positive | `POST /api/auth/sign-in/email` (valid credentials) | `200 OK` with session cookie |
| `PNTC-AUTH-P06` | Positive | `GET /api/auth/get-session` (with valid cookie) | `200 OK` with user & session JSON |
| `PNTC-AUTH-P07` | Positive | `POST /api/auth/sign-out` | `200 OK` (`{"success":true}`), clears session |
| `PNTC-AUTH-P12` | Positive | `GET /api/auth/list-sessions` (authenticated) | `200 OK` listing active sessions |
| `PNTC-AUTH-P13` | Positive | `POST /api/auth/revoke-session` (specific session token) | `200 OK` revoking target session |
| `PNTC-AUTH-P14` | Positive | `POST /api/auth/revoke-other-sessions` | `200 OK` revoking all other sessions |
| `PNTC-AUTH-N04` | Negative | `POST /api/auth/sign-up/email` (duplicate email) | `409 Conflict` or `422` rejecting duplicate |
| `PNTC-AUTH-N05` | Negative | `POST /api/auth/sign-up/email` (invalid email format) | `400`/`422` rejecting invalid email |
| `PNTC-AUTH-N06` | Negative | `POST /api/auth/sign-in/email` (wrong password) | `401 Unauthorized` |
| `PNTC-AUTH-N07` | Negative | `GET /api/auth/get-session` (after sign-out) | `200 OK` with `null` body |
| `PNTC-AUTH-N08` | Negative | `GET /api/v1/projects` (unauthenticated) | `401 Unauthorized` |
| `PNTC-AUTH-N12` | Negative | `POST /api/auth/sign-in/email` (non-existent email) | `401 Unauthorized` |
| `PNTC-AUTH-N13` | Negative | `POST /api/auth/sign-in/email` (rate limit burst > threshold) | `429 Too Many Requests` |
| `PNTC-AUTH-N14` | Negative | `POST /api/auth/revoke-session` (unauthenticated) | `401 Unauthorized` |

---

## 3. 2FA / TOTP & OAuth Gating (7 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-AUTH-P08` | Positive | `POST /api/auth/two-factor/enable` (authenticated + password) | `200 OK` returning `totpURI` & backup codes |
| `PNTC-AUTH-P09` | Positive | `POST /api/auth/two-factor/verify-totp` (valid TOTP code) | `200 OK` enabling 2FA on account |
| `PNTC-AUTH-P10` | Positive | `POST /api/auth/two-factor/disable` (valid password) | `200 OK` disabling 2FA |
| `PNTC-AUTH-P11` | Positive | `GET /api/v1/auth/providers` (empty OAuth env vars) | `200 OK` showing `google: false, github: false` |
| `PNTC-AUTH-P15` | Positive | `POST /api/auth/sign-in/email` (2FA-enabled user) | `200 OK` with `twoFactorRedirect: true` |
| `PNTC-AUTH-P16` | Positive | `POST /api/auth/two-factor/verify-backup-code` (valid backup code) | `200 OK` completing 2FA login & consuming code |
| `PNTC-AUTH-P17` | Positive | `POST /api/auth/two-factor/generate-backup-codes` (valid password) | `200 OK` regenerating backup codes |
| `PNTC-AUTH-N09` | Negative | `POST /api/auth/two-factor/verify-totp` (invalid OTP `000000`) | `400`/`401` rejecting invalid code |
| `PNTC-AUTH-N10` | Negative | `POST /api/auth/two-factor/enable` (unauthenticated) | `401 Unauthorized` |
| `PNTC-AUTH-N11` | Negative | `GET /api/auth/sign-in/social?provider=github` (unconfigured) | `400`/`404` rejecting disabled OAuth provider |
| `PNTC-AUTH-N15` | Negative | `POST /api/auth/two-factor/verify-backup-code` (reused/invalid code) | `400`/`401` rejecting already-used or invalid code |
| `PNTC-AUTH-N16` | Negative | `POST /api/auth/two-factor/disable` (wrong password) | `400`/`401` rejecting wrong password |

---

## 4. Workspace, Multi-Tenant RBAC & API Keys (8 cases)

| ID | Type | Endpoint / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-RBAC-P01` | Positive | `POST /api/v1/projects` (owner/admin) | `201 Created` returning project `id` & `api_key` |
| `PNTC-RBAC-P02` | Positive | `POST /api/v1/projects/:projectID/rotate-key` (owner) | `200 OK` returning new `api_key`, invalidating old key |
| `PNTC-RBAC-P03` | Positive | `POST /api/auth/organization/invite-member` (owner) | `200`/`201` creating invitation |
| `PNTC-RBAC-P04` | Positive | `POST /api/auth/organization/accept-invitation` (invited user) | `200 OK` adding member with assigned role |
| `PNTC-RBAC-P05` | Positive | `GET /api/v1/projects/:projectID` as `viewer` role | `200 OK` read access allowed |
| `PNTC-RBAC-P06` | Positive | `GET /api/v1/projects/:projectID` as `member` role | `200 OK` read access allowed |
| `PNTC-RBAC-P07` | Positive | `POST /api/v1/projects` as `admin` role | `201 Created` |
| `PNTC-RBAC-P08` | Positive | `PATCH /api/v1/projects/:projectID` (owner/admin) | `200 OK` updating project name/domain |
| `PNTC-RBAC-P09` | Positive | `DELETE /api/v1/projects/:projectID` (owner) | `200`/`204` deleting project |
| `PNTC-RBAC-P10` | Positive | `GET /api/v1/projects/:projectID/api-keys` (owner/admin) | `200 OK` listing project API keys |
| `PNTC-RBAC-N01` | Negative | `GET /api/v1/projects/:otherOrgProjectID` (cross-tenant IDOR) | `403`/`404` denying cross-tenant access |
| `PNTC-RBAC-N02` | Negative | `POST /api/v1/projects` as `viewer` role | `403 Forbidden` |
| `PNTC-RBAC-N03` | Negative | `POST /api/v1/projects/:projectID/rotate-key` as `viewer` | `403 Forbidden` |
| `PNTC-RBAC-N04` | Negative | `POST /api/auth/organization/accept-invitation` (invalid token) | `400`/`404` rejecting unknown invitation |
| `PNTC-RBAC-N05` | Negative | `GET /api/v1/projects/00000000-0000-0000-0000-000000000000` | `404 Not Found` |
| `PNTC-RBAC-N06` | Negative | `DELETE /api/v1/projects/:projectID` as `member` or `viewer` | `403 Forbidden` |
| `PNTC-RBAC-N07` | Negative | `PATCH /api/v1/projects/:projectID` as `viewer` | `403 Forbidden` |
| `PNTC-RBAC-N08` | Negative | `POST /api/auth/organization/invite-member` as `member` | `403 Forbidden` |
| `PNTC-RBAC-N09` | Negative | `DELETE /api/v1/projects/:otherOrgProjectID` (cross-tenant IDOR) | `403`/`404` denying cross-tenant delete |
| `PNTC-RBAC-N10` | Negative | `POST /api/v1/projects/:projectID/api-keys/:keyId/revoke` as `viewer` | `403 Forbidden` |
