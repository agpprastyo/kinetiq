# 07 --- Dashboard

## 1. Stack and style

-   SvelteKit + TypeScript.
-   Use the official Better Auth client integration compatible with the
    installed version.
-   Use a small charting library; avoid building a chart framework.
-   Keep UI responsive and accessible.
-   The dashboard is secondary to backend correctness; implement
    functional, clean screens before visual polish.

## 2. Routes

Suggested routes: - `/signup` - `/login` - `/app` --- project list or
redirect to selected project. - `/app/projects/new` -
`/app/projects/[projectId]` --- overview. -
`/app/projects/[projectId]/settings` --- project name/key rotation.

Use route guards for UX, but API middleware remains the security
boundary.

## 3. Screens

### Signup/login

-   Email and password forms.
-   Loading state and inline validation/error messages.
-   Redirect authenticated users to `/app`.
-   Signout action in app shell.

### Project list

-   List owned projects.
-   Create project form.
-   Empty state with clear CTA.
-   Show project name and creation date.

### Create project

-   Name input.
-   On success, display raw API key once with copy button and explicit
    warning that it cannot be shown again.
-   Do not persist raw key in browser local storage or analytics.

### Project overview

-   Project selector/name.
-   Date range control (default last 24 hours).
-   Total events card.
-   Unique distinct IDs card.
-   Event volume chart.
-   Top event names table/chart.
-   Funnel with two or three configured event steps.
-   Loading, empty, and error states.
-   Display data freshness note because cache can delay visibility.

### Project settings

-   Rotate API key with confirmation.
-   Show new raw key once.
-   Warn that old key stops working after rotation.

## 4. Frontend data handling

-   Use typed API clients or small typed fetch helpers.
-   Keep auth cookies same-origin where possible.
-   Do not put session tokens or raw project keys in local storage.
-   Abort obsolete requests when date range/project changes if
    supported.
-   Show API errors without leaking backend internals.
-   Do not fake analytics data in production view. A clearly labeled
    demo seed script is acceptable.

## 5. Dashboard acceptance criteria

-   A logged-out user cannot access app screens beyond the login flow.
-   A logged-in user can create and select projects.
-   API key is visible only after create/rotate response.
-   Date range updates analytics queries.
-   Empty project has helpful empty state.
-   Loading and error states are present.
-   Layout works on desktop and narrow mobile widths.
