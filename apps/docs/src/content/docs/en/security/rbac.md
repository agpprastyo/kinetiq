---
title: Multi-Tenant RBAC & Permissions
description: Role-based access control matrix across Workspace and Project scopes.
---

Tilik enforces granular multi-tenant permission boundaries:

| Role | Query Analytics | Create/Edit Projects | Invite Members | Rotate API Keys | Delete Workspace |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **Owner** | ✅ | ✅ | ✅ | ✅ | ✅ |
| **Admin** | ✅ | ✅ | ✅ | ✅ | ❌ |
| **Member** | ✅ | ✅ | ❌ | ❌ | ❌ |
| **Viewer** | ✅ | ❌ | ❌ | ❌ | ❌ |
