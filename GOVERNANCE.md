# Governance Model

## Overview
Kinetiq follows a **Private-first, dual-repo** governance model:
- **Private Core** (`streampulse-mvp`): Source of truth, contains full feature set including cloud/enterprise modules
- **Public Community** (`kinetiq`): Community Edition, sanitized export of core features

## Roles and Responsibilities

### Maintainers
- Approve PRs in both repositories
- Manage releases and sync between repos
- Handle security disclosures
- Enforce Code of Conduct

### Contributors
- Submit PRs to public repo (or discuss features via issues)
- Follow DCO requirements
- Adhere to contribution guidelines

## Decision Making
- Bug fixes: Maintainer discretion
- Features: Discuss in issues/RFCs before implementation
- Breaking changes: Require RFC approval
- Security issues: Handled privately per SECURITY.md

## Sync Policy
- Private → Public: Via automated sync on releases (PR bot, never force-push)
- Public → Private: Contributions imported within SLA (≤ 2 days) with attribution
- Cloud-only features never exported to public repo

## License
Apache License 2.0
