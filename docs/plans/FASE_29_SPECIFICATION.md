# Technical Specification & PRD: Fase 29 — Self-Hosted Enterprise Authentication (SSO, SAML, OIDC, LDAP, SCIM)

**Status**: DRAFT / APPROVED FOR ROADMAP
**Author**: Project Manager Agent
**Target Delivery**: Kinetiq Self-Hosted v1.3.0 (Enterprise)
**Related Epics**: Fase 2 (Better-Auth), Fase 27 (Deployment)

---

## 1. Executive Summary & Objective

Menyediakan autentikasi enterprise untuk self-hosted: SSO via SAML 2.0 & OIDC, LDAP/AD binding, dan SCIM provisioning, agar Kinetiq dapat diadopsi di organisasi dengan kebijakan identitas terpusat.

## 2. Core Pillars

### 2.1 SAML 2.0 & OIDC SSO
- Konfigurasi IdP metadata (entity ID, SSO URL, certificate) via admin UI.
- SP-initiated & IdP-initiated flow.
- Just-in-time (JIT) user provisioning dengan mapping role dari IdP claims/groups.

### 2.2 LDAP / Active Directory
- Bind DN + search base + filter; periodic sync.
- Group-to-role mapping.

### 2.3 SCIM 2.0 Provisioning
- Endpoint `/scim/v2/Users`, `/Groups` untuk create/update/deactivate.
- Bearer token auth; audit log setiap perubahan.

### 2.4 Session & Security
- Enforce SSO-only mode (disable password login) per workspace.
- MFA step-up untuk admin actions.

## 3. Acceptance Criteria
- [ ] Login via SAML IdP (Okta/Azure AD) sukses end-to-end.
- [ ] OIDC flow (Google Workspace) sukses.
- [ ] LDAP sync membuat user & group.
- [ ] SCIM deactivate user menonaktifkan akses.
- [ ] Zero regression.