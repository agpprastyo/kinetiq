import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { resolveIngestEndpoint } from "../src/lib/api";

const repoRoot = resolve(import.meta.dir, "../../..");
const webSrc = resolve(import.meta.dir, "../src");

function readRepoFile(relPath: string): string {
  return readFileSync(resolve(repoRoot, relPath), "utf8");
}

function readWebFile(relPath: string): string {
  return readFileSync(resolve(webSrc, relPath), "utf8");
}

describe("P0 API/UI contract & Docker Compose regressions (Refs #91)", () => {
  test("User Explorer & Activity Timeline match backend wire fields", () => {
    const apiTs = readWebFile("lib/api.ts");
    expect(apiTs).toContain("first_seen: string");
    expect(apiTs).toContain("last_active: string");
    expect(apiTs).toContain("event_id: string");
    expect(apiTs).toContain("event_name: string");
    expect(apiTs).not.toContain("first_seen_at");
    expect(apiTs).not.toContain("last_seen_at");

    const usersPage = readWebFile("routes/app/projects/[projectId]/users/+page.svelte");
    expect(usersPage).toContain("u.first_seen");
    expect(usersPage).toContain("u.last_active");
    expect(usersPage).toContain("selectedUser.last_active");
    expect(usersPage).toContain("item.event_name");
    expect(usersPage).toContain("item.event_id");
    expect(usersPage).not.toContain("first_seen_at");
    expect(usersPage).not.toContain("last_seen_at");
    expect(usersPage).not.toContain("item.id");
    expect(usersPage).not.toContain("item.name");
  });

  test("Property Breakdown reads backend 'value' field instead of 'property_value'", () => {
    const apiTs = readWebFile("lib/api.ts");
    expect(apiTs).not.toContain("property_value");

    const breakdownComp = readWebFile("lib/components/analytics/PropertyBreakdown.svelte");
    expect(breakdownComp).toContain("item.value");
    expect(breakdownComp).not.toContain("property_value");
  });

  test("Onboarding & cURL snippets use /api/v1/ingest, Bearer auth, and required event fields", () => {
    expect(resolveIngestEndpoint()).toMatch(/\/api\/v1\/ingest$/);

    const overview = readWebFile("routes/app/projects/[projectId]/+page.svelte");
    expect(overview).toContain("api.sendProjectTestEvent");
    expect(overview).toContain("resolveIngestEndpoint()");
    expect(overview).toContain("Authorization: Bearer <YOUR_API_KEY>");
    expect(overview).toContain('"event_id"');
    expect(overview).toContain('"event_name"');
    expect(overview).toContain('"distinct_id"');
    expect(overview).not.toContain("X-API-Key");
    expect(overview).not.toContain("/events");
    expect(overview).not.toContain("Immediate visual celebration in local dev");

    const livePage = readWebFile("routes/app/projects/[projectId]/live/+page.svelte");
    expect(livePage).toContain("resolveIngestEndpoint()");
    expect(livePage).toContain("event_id:");
    expect(livePage).toContain("Authorization: Bearer <YOUR_API_KEY>");
    expect(livePage).not.toContain("/projects/${projectId}/events");

    const authShell = readWebFile("lib/components/ui/AuthShell.svelte");
    expect(authShell).toContain("Authorization");
    expect(authShell).toContain("Bearer <your_project_key>");
    expect(authShell).toContain("event_id");
    expect(authShell).toContain("distinct_id");
    expect(authShell).not.toContain("X-API-Key");

    const quickstart = readRepoFile("docs/quickstart.md");
    expect(quickstart).toContain('"events":');
    expect(quickstart).toContain('"event_id":');
    expect(quickstart).toContain('"event_name":');
    expect(quickstart).toContain('"distinct_id":');
    expect(quickstart).not.toContain('"user_id":');

    const sdkDoc = readRepoFile("docs/sdk.md");
    expect(sdkDoc).toContain('"events":');
    expect(sdkDoc).toContain('"event_id":');
    expect(sdkDoc).toContain('"event_name":');
    expect(sdkDoc).toContain('"distinct_id":');
    expect(sdkDoc).not.toContain('"user_id":');
  });

  test("rbacApi uses nullish coalescing so empty VITE_AUTH_URL stays same-origin", () => {
    const apiTs = readWebFile("lib/api.ts");
    expect(apiTs).toMatch(/AUTH_BASE_URL\s*=[\s\S]*?\?\?/);
  });

  test("BackupRetentionSection uses API_BASE_URL, safe error extraction, and supports downloads", () => {
    const backupUi = readWebFile("routes/app/settings/BackupRetentionSection.svelte");
    expect(backupUi).toContain("API_BASE_URL");
    expect(backupUi).not.toContain('fetch("/api/v1/');
    expect(backupUi).toContain("extractErrorMessage");
    expect(backupUi).toContain("downloadFile");
  });

  test("Docker Compose, Dockerfiles, secret generator, and README match P0 operational requirements", () => {
    const compose = readRepoFile("docker-compose.yml");
    expect(compose).toContain("WEB_ORIGIN: ${WEB_ORIGIN:-http://localhost:3000}");
    expect(compose).toContain("VITE_API_URL: ${VITE_API_URL:-/api/v1}");
    expect(compose).toContain("KINETIQ_BACKUP_DIR: ${KINETIQ_BACKUP_DIR:-/app/backups}");
    expect(compose).toContain("kinetiq_backups_data:/app/backups");
    expect(compose).toContain("APP_ENV: ${APP_ENV:-production}");

    const apiDockerfile = readRepoFile("apps/api/Dockerfile");
    expect(apiDockerfile).toContain("postgresql16-client");
    expect(apiDockerfile).toContain("/app/backups");

    const webDockerfile = readRepoFile("apps/web/Dockerfile");
    expect(webDockerfile).toContain("proxy_buffering off;");

    const genSecrets = readRepoFile("scripts/generate-secrets.sh");
    expect(genSecrets).toContain("ALERT_ENCRYPTION_KEY");

    const readme = readRepoFile("README.md");
    expect(readme).toContain("./scripts/generate-secrets.sh");
  });
});
