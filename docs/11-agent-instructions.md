# 11 --- Instructions for AI Coding Agent

You are implementing StreamPulse from the documents in this directory.
Treat these documents as the MVP contract.

## 1. Before coding

1.  Read `README.md` and all numbered specs.
2.  Inspect the existing repository before creating or overwriting
    files.
3.  Identify current language/runtime versions and existing conventions.
4.  If a spec conflicts with repository reality or a library API, verify
    the installed version's official documentation, choose the smallest
    safe adaptation, and update the relevant spec.
5.  Write a concise implementation plan with files to create/change and
    tests to run.

## 2. Execution loop

For each small milestone: 1. Implement only the milestone scope. 2. Run
formatter, typecheck/lint, build, and relevant tests. 3. Fix failures
before moving forward. 4. Update docs/API examples if behavior changes.
5. Summarize changed files, decisions, commands run, results, and known
gaps.

Do not claim tests passed unless you ran them and observed success.

## 3. Architecture constraints

-   Keep Better Auth in the Bun + Hono auth service.
-   Do not implement a second password/session system in Go.
-   Go API must validate browser sessions through the private auth
    introspection contract.
-   Do not trust browser-supplied user IDs.
-   Every project-scoped route must enforce ownership server-side.
-   Store only hashes of project API keys.
-   Event ingestion must enqueue before returning `202`.
-   Do not use unbounded goroutines or in-memory fire-and-forget queues.
-   Worker must acknowledge queue messages only after database commit.
-   Use a unique constraint and idempotent inserts for duplicate event
    delivery.
-   Keep analytics SQL bounded and parameterized.
-   Do not add Kafka, Kubernetes, ClickHouse, billing, organizations, or
    other non-goals.

## 4. Security requirements

-   Never commit real secrets.
-   Never log passwords, cookies, session tokens, raw API keys, or
    internal auth secret.
-   Keep internal introspection endpoint off public routing.
-   Use explicit request size/batch limits.
-   Use timeouts for all network calls.
-   Validate all external input.
-   Fail closed when authentication cannot be verified.
-   Use trusted origins and secure production cookie settings.
-   Do not disable CSRF protections to fix local development issues.

## 5. Code expectations

-   Prefer readable, idiomatic code over clever abstractions.
-   Keep handlers thin: parse/validate request, call service, map result
    to response.
-   Keep SQL source in query files and use sqlc-generated methods.
-   Keep domain behavior testable without HTTP server where practical.
-   Use context cancellation for request/worker shutdown.
-   Avoid premature abstraction and unnecessary dependencies.
-   Use stable deterministic response sorting.
-   Add comments for non-obvious retry, recovery, and funnel semantics.

## 6. Unknowns and decisions

If a detail is missing: - Prefer the smallest implementation that meets
the user journey. - Do not invent a feature that expands product
scope. - Record meaningful decisions in `docs/decisions/` as short
ADRs. - If an ambiguity impacts security, data loss, or public API
compatibility, stop and explain the options instead of guessing.

## 7. Definition of done for each task

-   Implementation matches the spec.
-   Relevant tests added/updated and run.
-   No secrets or sensitive values in logs.
-   Error paths are handled.
-   Documentation stays accurate.
-   Report any unimplemented acceptance criteria explicitly.

## 8. First task

Start by inspecting the repository and producing a brief gap analysis
against the specs. Then implement Week 1 foundation/auth in small
verifiable steps. Do not generate the entire application in one
unreviewable change.
