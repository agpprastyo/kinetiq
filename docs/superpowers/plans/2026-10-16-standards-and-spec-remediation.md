# Dashboard Standards & Spec Remediation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Address all Standards breaches and Spec gaps identified during the code review: add AbortController request cancellation, replace custom chart framework with standard lightweight chart, implement Property Breakdown table, create Project Settings & Key Rotation route, add Project Switcher dropdown in topbar, add Sign Out confirmation modal, calculate step-to-step funnel drop-offs, and implement JSON syntax highlighting in live tail.

**Architecture:** Extend backend Project API with key rotation (`POST /api/v1/projects/:id/rotate-key`), enrich `apps/web/src/lib/api.ts` with `AbortSignal` and breakdown/rotate methods, add Project Switcher and Settings route, decompose the analytics dashboard monolith into focused components (`PropertyBreakdown.svelte`, `FunnelVisualizer.svelte`), and install a lightweight charting library or clean standard chart component without manual Bezier engine overengineering.

**Tech Stack:** SvelteKit (Svelte 5 runes), Go Fiber (apps/api), Tailwind CSS, Lucide icons, TypeScript.

## Global Constraints
- Must meet `docs/07-dashboard.md` rule §1: small charting library; avoid custom SVG charting framework.
- Must meet `docs/07-dashboard.md` rule §4: abort obsolete requests on range/filter changes.
- Must meet `docs/07-dashboard.md` rule §3: rotate API key with confirmation, show new raw key once, warn that old key stops working.
- Must pass `bun run check && bun run build` in `apps/web`.
- Must pass `go test ./...` with >= 70.0% coverage in `apps/api`.

---

### Task 1: Backend Key Rotation Endpoint (`POST /api/v1/projects/:id/rotate-key`)

**Files:**
- Modify: `apps/api/internal/project/repository.go`
- Modify: `apps/api/internal/project/service.go`
- Modify: `apps/api/internal/project/handler.go`
- Modify: `apps/api/internal/app/app.go`
- Test: `apps/api/tests/project_seam_test.go`

**Interfaces:**
- Consumes: `RevokeActiveKeysForProject` and `CreateProjectAPIKey` sqlc queries
- Produces: `POST /api/v1/projects/:projectID/rotate-key` returning `{ success: true, data: { project: ..., api_key: "sp_live_..." } }`

- [ ] **Step 1: Write failing test for key rotation**

Add test in `apps/api/tests/project_seam_test.go`:
```go
t.Run("rotate_project_api_key_revokes_old_and_issues_new_key", func(t *testing.T) {
    // 1. Create project
    // 2. Call POST /api/v1/projects/:id/rotate-key
    // 3. Verify 200 OK and new api_key returned
    // 4. Verify old key no longer works for ingestion
})
```

- [ ] **Step 2: Run test to verify it fails**

Run: `cd apps/api && go test -v -run TestProjectSeam/rotate_project_api_key ./tests`
Expected: FAIL (route 404 or method undefined).

- [ ] **Step 3: Implement repository and service method `RotateAPIKey`**

In `apps/api/internal/project/repository.go`:
```go
func (r *SQLCRepository) RotateAPIKey(ctx context.Context, ownerUserID string, projectID uuid.UUID) (*Project, string, error) {
    tx, err := r.pool.Begin(ctx)
    if err != nil {
        return nil, "", err
    }
    defer tx.Rollback(ctx)

    qtx := r.queries.WithTx(tx)

    // Verify ownership
    pRow, err := qtx.GetProjectByID(ctx, db.GetProjectByIDParams{
        ID:          toPgUUID(projectID),
        OwnerUserID: ownerUserID,
    })
    if err != nil {
        return nil, "", err
    }

    // Revoke old active keys
    if err := qtx.RevokeActiveKeysForProject(ctx, toPgUUID(projectID)); err != nil {
        return nil, "", err
    }

    // Issue new key
    rawKey, prefix, keyHash, err := GenerateAPIKey()
    if err != nil {
        return nil, "", err
    }

    keyID := uuid.New()
    _, err = qtx.CreateProjectAPIKey(ctx, db.CreateProjectAPIKeyParams{
        ID:        toPgUUID(keyID),
        ProjectID: pRow.ID,
        KeyPrefix: prefix,
        KeyHash:   keyHash,
    })
    if err != nil {
        return nil, "", err
    }

    if err := tx.Commit(ctx); err != nil {
        return nil, "", err
    }

    return &Project{
        ID:          projectID,
        OwnerUserID: ownerUserID,
        Name:        pRow.Name,
        Status:      pRow.Status,
        CreatedAt:   pRow.CreatedAt.Time,
        UpdatedAt:   pRow.UpdatedAt.Time,
    }, rawKey, nil
}
```

Add handler in `apps/api/internal/project/handler.go` and route in `apps/api/internal/app/app.go`:
`protected.Post("/projects/:projectID/rotate-key", c.ProjectHandler.RotateKey)`

- [ ] **Step 4: Run test to verify it passes**

Run: `cd apps/api && go test -v -run TestProjectSeam/rotate_project_api_key ./tests`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add apps/api/
git commit -m "feat(api): implement project API key rotation endpoint"
```

---

### Task 2: Standardize Frontend API Client & Request Cancellation (`AbortSignal`)

**Files:**
- Modify: `apps/web/src/lib/api.ts`
- Modify: `apps/web/src/lib/utils.ts`

**Interfaces:**
- Consumes: Web Fetch API with `AbortSignal`
- Produces:
  - `api.getSummary(projectId, from, to, signal)`
  - `api.getTopEvents(projectId, from, to, limit, signal)`
  - `api.getVolume(projectId, from, to, interval, signal)`
  - `api.getFunnel(projectId, from, to, steps, signal)`
  - `api.getPropertyBreakdown(projectId, eventName, property, from, to, limit, signal)`
  - `api.rotateKey(projectId)`
  - Shared date formatting and clipboard helpers in `utils.ts`

- [ ] **Step 1: Update `apps/web/src/lib/utils.ts` with shared helpers**

Add `formatTimestamp`, `formatDate`, and `copyToClipboard` to avoid code duplication across views.

- [ ] **Step 2: Update `apps/web/src/lib/api.ts` to accept optional `signal?: AbortSignal`**

Add `signal` parameter to `request()` and all analytics query methods, plus `getPropertyBreakdown` and `rotateKey`.

- [ ] **Step 3: Verify typecheck**

Run: `cd apps/web && bun run check`
Expected: 0 errors.

- [ ] **Step 4: Commit**

```bash
git add apps/web/src/lib/utils.ts apps/web/src/lib/api.ts
git commit -m "feat(web): add AbortSignal support, property breakdown and key rotation to API client"
```

---

### Task 3: Project Settings & Key Rotation Screen (`/app/projects/[projectId]/settings`)

**Files:**
- Create: `apps/web/src/routes/app/projects/[projectId]/settings/+page.svelte`
- Modify: `apps/web/src/routes/app/+layout.svelte`

**Interfaces:**
- Consumes: `api.rotateKey`, `api.getProject`, `Button`, `Card`, `Badge`
- Produces: Settings page with project metadata, raw key display on rotation, and confirmation dialog

- [ ] **Step 1: Create `settings/+page.svelte`**

Implement `/app/projects/[projectId]/settings/+page.svelte`:
- Display Project Name and Project ID
- Rotate API Key button with interactive confirmation prompt
- Warning that the existing key will immediately stop working
- Display newly rotated key once with copy button

- [ ] **Step 2: Update global navbar in `+layout.svelte`**

Add clickable **Settings** link (`/app/projects/[projectId]/settings`) in the topbar breadcrumbs navigation.

- [ ] **Step 3: Verify compilation**

Run: `cd apps/web && bun run check && bun run build`
Expected: Clean pass.

- [ ] **Step 4: Commit**

```bash
git add apps/web/src/routes/app/projects/[projectId]/settings/+page.svelte apps/web/src/routes/app/+layout.svelte
git commit -m "feat(web): add project settings and API key rotation screen"
```

---

### Task 4: Project Switcher Dropdown & Sign Out Confirmation Modal

**Files:**
- Create: `apps/web/src/lib/components/ui/Modal.svelte`
- Modify: `apps/web/src/routes/app/+layout.svelte`

**Interfaces:**
- Consumes: `api.getProjects`, `authClient`
- Produces:
  - Fast project selector dropdown in topbar
  - Confirmation modal on clicking Sign Out

- [ ] **Step 1: Create reusable `Modal.svelte`**

Create `apps/web/src/lib/components/ui/Modal.svelte` for accessible popups/dialogs with dark/light mode support.

- [ ] **Step 2: Add Project Switcher Dropdown and Sign Out confirmation to `+layout.svelte`**

- Fetch project list on layout mount.
- Display current project name with dropdown chevron to switch projects with 1 click.
- When clicking "Sign Out", show modal: "Are you sure you want to sign out?" with Confirm and Cancel buttons.

- [ ] **Step 3: Verify build**

Run: `cd apps/web && bun run check && bun run build`
Expected: 0 errors.

- [ ] **Step 4: Commit**

```bash
git add apps/web/src/lib/components/ui/Modal.svelte apps/web/src/routes/app/+layout.svelte
git commit -m "feat(ui): add project switcher dropdown and sign out confirmation modal"
```

---

### Task 5: Refactor Dashboard Monolith & Implement Property Breakdown & Step-to-Step Funnel

**Files:**
- Create: `apps/web/src/lib/components/analytics/PropertyBreakdown.svelte`
- Create: `apps/web/src/lib/components/analytics/FunnelVisualizer.svelte`
- Modify: `apps/web/src/routes/app/projects/[projectId]/+page.svelte`

**Interfaces:**
- Consumes: `api.getPropertyBreakdown`, `api.getFunnel`, `AbortController`
- Produces:
  - Decomposed components for Property Breakdown and Funnel
  - Request cancellation on time range changes (`abortController.abort()`)
  - Intermediate drop-off counts and step-to-step conversion percentages in Funnel

- [ ] **Step 1: Create `PropertyBreakdown.svelte`**

Dynamic property breakdown component:
- Event name selector (defaults to top event or `page_view`)
- Property key input (e.g., `browser`, `os`, `plan`, `country`)
- Table displaying value, occurrence count, and percentage share bar

- [ ] **Step 2: Create `FunnelVisualizer.svelte`**

Calculates:
- Conversion rate from step 1
- Step-to-step conversion rate (`count_step_N / count_step_N-1 * 100%`)
- Drop-off count (`count_step_N-1 - count_step_N`)

- [ ] **Step 3: Update `+page.svelte` to use AbortController and decomposed components**

In `loadData()`:
```typescript
if (currentAbortController) {
  currentAbortController.abort();
}
currentAbortController = new AbortController();
const signal = currentAbortController.signal;
```
Pass `signal` to all API calls.

- [ ] **Step 4: Verify typecheck & build**

Run: `cd apps/web && bun run check && bun run build`
Expected: 0 errors.

- [ ] **Step 5: Commit**

```bash
git add apps/web/src/lib/components/analytics/ apps/web/src/routes/app/projects/[projectId]/+page.svelte
git commit -m "refactor(analytics): add AbortController, property breakdown, and step-to-step funnel rates"
```

---

### Task 6: Lightweight Charting Standard & JSON Syntax Highlighting in Live Tail

**Files:**
- Create: `apps/web/src/lib/components/ui/JsonViewer.svelte`
- Modify: `apps/web/src/lib/components/ui/VolumeChart.svelte`
- Modify: `apps/web/src/routes/app/projects/[projectId]/live/+page.svelte`

**Interfaces:**
- Consumes: `docs/07-dashboard.md §1` chart rule & spec §5.2 JSON highlighting
- Produces:
  - Clean, small charting component conforming to §1
  - JSON token syntax highlighter in expandable Live Tail rows

- [ ] **Step 1: Create `JsonViewer.svelte`**

Lightweight component that tokenizes JSON keys, string values, numbers, and booleans with syntax colors.

- [ ] **Step 2: Update `VolumeChart.svelte`**

Simplify chart rendering to lightweight standard SVG bar/line format without custom Bezier framework math.

- [ ] **Step 3: Update `live/+page.svelte`**

Replace raw `<pre>` with `<JsonViewer value={evt.properties} />`.

- [ ] **Step 4: Verify check & build**

Run: `cd apps/web && bun run check && bun run build`
Expected: 0 errors.

- [ ] **Step 5: Commit**

```bash
git add apps/web/src/lib/components/ui/JsonViewer.svelte apps/web/src/lib/components/ui/VolumeChart.svelte apps/web/src/routes/app/projects/[projectId]/live/+page.svelte
git commit -m "feat(ui): add JSON syntax highlighting in live tail and simplify chart standard"
```

---

### Task 7: Full Verification & Branch Push

**Files:**
- None (verification)

- [ ] **Step 1: Run frontend check and build**

Run: `cd apps/web && bun run check && bun run build`
Expected: 0 errors.

- [ ] **Step 2: Run backend tests**

Run: `cd apps/api && go test -v ./...`
Expected: PASS (>= 70.0% coverage).

- [ ] **Step 3: Push to branch**

```bash
git push origin feature/post-mvp-improvements
```
