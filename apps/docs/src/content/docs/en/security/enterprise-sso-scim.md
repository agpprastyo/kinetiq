---
title: Enterprise Authentication (SSO SAML/OIDC, LDAP & SCIM 2.0)
description: Self-hosted enterprise authentication foundation for SSO (SAML 2.0, OIDC, LDAP), SSO-only enforcement, and SCIM 2.0 directory provisioning.
---

**Enterprise Authentication** (Phase 29) introduces the enterprise identity plugin foundation in `apps/auth` for self-hosted deployments integrating with centralized Identity Providers (IdPs) such as Okta, Microsoft Entra ID (Azure AD), Google Workspace, or Active Directory / LDAP.

---

## SSO Configuration (`apps/auth/src/sso-plugins.ts`)

`sso-plugins.ts` exposes environment-driven configuration helpers to enable and enforce enterprise SSO policies:

| Environment Variable | Valid Values | Default | Description |
| :--- | :--- | :--- | :--- |
| `SSO_ENABLED` | `true` \| `false` | `false` | Enables the enterprise SSO authentication plugin |
| `SSO_PROVIDER` | `saml` \| `oidc` \| `ldap` | `null` | Selects the active identity protocol |
| `SSO_ONLY` | `true` \| `false` | `false` | Enforces SSO-only authentication (disables local password login) |

### Internal Helpers (`sso-plugins.ts`)
- **`getSSOConfig(): SSOConfig`**: Returns `{ enabled: boolean, provider: "saml" | "oidc" | "ldap" | null }`.
- **`enforceSSOOnly(): boolean`**: Returns `true` when `SSO_ONLY="true"`, allowing auth handlers to require IdP-backed logins.

---

## SCIM 2.0 Provisioning (`apps/auth/src/scim.ts`)

`scim.ts` provides a Hono SCIM 2.0 sub-router for automated user and group lifecycle provisioning from enterprise IdPs:

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/Users` | Lists provisioned users (`totalResults`, `Resources`) |
| `POST` | `/Users` | Provisions a new user (`201 Created` returning generated UUID) |
| `PATCH` | `/Users/:id` | Updates attributes or deactivates a provisioned user by `id` |
| `GET` | `/Groups` | Lists provisioned groups (`totalResults`, `Resources`) |

> [!NOTE]
> Phase 29 delivers the self-hosted SSO configuration hooks (`sso-plugins.ts`) and SCIM 2.0 endpoint scaffolding (`scim.ts`), ready to be wired to organization-specific IdP adapters (SAML metadata, OIDC discovery, or LDAP bind DN) in enterprise self-hosted environments.
