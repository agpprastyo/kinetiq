# PNTC Suite: Web UI & Playwright E2E Automations

Target: Embedded SvelteKit UI served by `kinetiq-server --with-worker` (`E2E_BASE_URL`).

---

## 1. Setup, Login & Session Flows (6 cases)

| ID | Type | Route / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-E2E-P01` | Positive | Visit `/setup` on fresh instance and complete 3-step wizard | Creates admin & org, redirects to `/app` or `/login` |
| `PNTC-E2E-P02` | Positive | Visit `/login` with valid credentials | Signs in and redirects to `/app` |
| `PNTC-E2E-P03` | Positive | Sign out from `/app` | Clears session and redirects to `/login` |
| `PNTC-E2E-N01` | Negative | Visit `/app` while unauthenticated | Redirects to `/login` |
| `PNTC-E2E-N02` | Negative | Submit `/login` with wrong password | Shows inline error, remains on `/login` |
| `PNTC-E2E-N03` | Negative | Visit `/setup` after instance is initialized | Redirects away from `/setup` |

---

## 2. Projects Workspace `/app` (10 cases)

| ID | Type | Route / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-E2E-P04` | Positive | Create new project via UI modal/form | Project appears in `/app` list and opens |
| `PNTC-E2E-P05` | Positive | Search projects by name in `/app` | Filters visible project cards/rows |
| `PNTC-E2E-P06` | Positive | Toggle Card / List view on `/app` | Switches layout cleanly without errors |
| `PNTC-E2E-P07` | Positive | Cursor pagination (`Load more` / next page) on `/app` | Loads next page of projects |
| `PNTC-E2E-P08` | Positive | Bulk select & archive projects on `/app` | Selected projects archived |
| `PNTC-E2E-P09` | Positive | Bulk select & delete projects on `/app` | Selected projects removed |
| `PNTC-E2E-P10` | Positive | Open mobile navigation drawer at `390px` | Drawer opens and closes cleanly |
| `PNTC-E2E-N04` | Negative | Search for non-existent project name | Shows empty state without errors |
| `PNTC-E2E-N05` | Negative | Submit create-project form with empty name | Validation prevents submission |

---

## 3. Project Dashboard `/app/projects/[id]` (12 cases)

| ID | Type | Route / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-E2E-P11` | Positive | Open `/app/projects/[id]` overview | Renders KPI cards & charts without 5xx/console errors |
| `PNTC-E2E-P12` | Positive | View onboarding cURL snippet on empty project | Displays copyable cURL / SDK snippet |
| `PNTC-E2E-P13` | Positive | Open Live Feed (`/app/projects/[id]/live`) | Connects SSE stream without console errors |
| `PNTC-E2E-P14` | Positive | Open Users tab (`/app/projects/[id]/users`) | Renders distinct users table |
| `PNTC-E2E-P15` | Positive | Open Settings (`/app/projects/[id]/settings`) | Renders project settings & API key section |
| `PNTC-E2E-P16` | Positive | Create public share link from Share panel | Generates `/share/[slug]` URL |
| `PNTC-E2E-P17` | Positive | Revoke public share link from Share panel | Removes share link |
| `PNTC-E2E-P18` | Positive | Open `/app/projects/[id]/funnels` & `/retention` | Renders funnel & retention views |
| `PNTC-E2E-N06` | Negative | Visit `/app/projects/00000000-0000-0000-0000-000000000000` | Shows not-found/error state without crash |
| `PNTC-E2E-N07` | Negative | Visit `/app/projects/[id]/settings` unauthenticated | Redirects to `/login` |

---

## 4. Public Share, Theme & Responsive Layout (9 cases)

| ID | Type | Route / Action | Expected Result |
| :--- | :---: | :--- | :--- |
| `PNTC-E2E-P19` | Positive | Visit `/share/[slug]` in incognito (no auth cookie) | Renders public dashboard without redirect |
| `PNTC-E2E-P20` | Positive | Toggle dark / light theme | Updates `dark` class / theme attribute |
| `PNTC-E2E-P21` | Positive | Responsive check at `390px` (mobile) | `scrollWidth <= innerWidth` (no horizontal overflow) |
| `PNTC-E2E-P22` | Positive | Responsive check at `768px` (tablet) | `scrollWidth <= innerWidth` (no horizontal overflow) |
| `PNTC-E2E-P23` | Positive | Responsive check at `1440px` (desktop) | `scrollWidth <= innerWidth` (no horizontal overflow) |
| `PNTC-E2E-N08` | Negative | Visit `/share/nonexistent-slug-999` | Shows 404 / not-found state cleanly |
| `PNTC-E2E-N09` | Negative | Visit revoked `/share/[slug]` | Shows 404 / not-found state cleanly |
