#!/usr/bin/env bun
/**
 * Kinetiq CE — High-Risk PNTC Automation Suite
 *
 * Automates 4 high-risk areas against single-binary `kinetiq-server`:
 *   1. Live 2FA/TOTP Lifecycle (internal/goauth)
 *   2. Multi-Tenant RBAC & Cross-Tenant IDOR Live
 *   3. PostHog / Segment Adapters & Ingestion Edge Cases
 *   4. Redis-Free DiskWAL Crash Recovery & DLQ Replay
 *
 * Usage:
 *   E2E_BASE_URL=http://localhost:18085 \
 *   DATABASE_URL="postgres://kinetiq:kinetiq_pntc_pass@localhost:15435/kinetiq?sslmode=disable" \
 *   bun run scripts/pntc-high-risk.ts
 */

import { createHmac, randomUUID } from "node:crypto";
import { rmSync, mkdirSync } from "node:fs";

const BASE_URL = (process.env.E2E_BASE_URL || "http://localhost:18085").replace(/\/$/, "");
const DATABASE_URL =
  process.env.DATABASE_URL ||
  "postgres://kinetiq:kinetiq_pntc_pass@localhost:15435/kinetiq?sslmode=disable";
const SERVER_BIN = process.env.E2E_SERVER_BIN || "./bin/kinetiq-server";
const WAL_PORT = Number(process.env.E2E_WAL_PORT || "18086");
const WAL_DIR = process.env.E2E_WAL_DIR || "/tmp/kinetiq-pntc-hr-wal";
const AUTH_SECRET = process.env.BETTER_AUTH_SECRET || "pntc_high_risk_secret_32_bytes_min_len";

interface TestResult {
  area: string;
  id: string;
  name: string;
  passed: boolean;
  detail: string;
}

const results: TestResult[] = [];

function record(area: string, id: string, name: string, passed: boolean, detail = "") {
  results.push({ area, id, name, passed, detail });
  const icon = passed ? "✅ PASS" : "❌ FAIL";
  console.log(`  ${icon} [${id}] ${name}${detail ? ` — ${detail}` : ""}`);
}

function assert(condition: boolean, msg: string) {
  if (!condition) throw new Error(msg);
}

// ---------------------------------------------------------------------------
// Minimal Cookie Jar + HTTP Helper
// ---------------------------------------------------------------------------
class HttpClient {
  private cookies = new Map<string, string>();
  constructor(private baseUrl: string) {}

  private cookieHeader(): string {
    return Array.from(this.cookies.entries())
      .map(([k, v]) => `${k}=${v}`)
      .join("; ");
  }

  private storeCookies(res: Response) {
    const setCookies = res.headers.getSetCookie?.() ?? [];
    for (const raw of setCookies) {
      const first = raw.split(";")[0];
      const eq = first.indexOf("=");
      if (eq > 0) {
        const name = first.slice(0, eq).trim();
        const val = first.slice(eq + 1).trim();
        if (val === "" || raw.toLowerCase().includes("max-age=0")) {
          this.cookies.delete(name);
        } else {
          this.cookies.set(name, val);
        }
      }
    }
  }

  clearCookies() {
    this.cookies.clear();
  }

  async req(
    method: string,
    path: string,
    opts: {
      body?: unknown;
      rawBody?: string;
      headers?: Record<string, string>;
    } = {}
  ): Promise<{ status: number; data: any; text: string; headers: Headers }> {
    const headers: Record<string, string> = {
      ...(opts.headers || {}),
    };
    const ck = this.cookieHeader();
    if (ck) headers["Cookie"] = ck;

    let body: string | undefined;
    if (opts.rawBody !== undefined) {
      body = opts.rawBody;
      if (!headers["Content-Type"]) headers["Content-Type"] = "application/json";
    } else if (opts.body !== undefined) {
      body = JSON.stringify(opts.body);
      if (!headers["Content-Type"]) headers["Content-Type"] = "application/json";
    }

    const res = await fetch(`${this.baseUrl}${path}`, {
      method,
      headers,
      body,
      redirect: "manual",
    });
    this.storeCookies(res);
    const text = await res.text();
    let data: any = null;
    try {
      data = JSON.parse(text);
    } catch {
      data = text;
    }
    return { status: res.status, data, text, headers: res.headers };
  }
}

// ---------------------------------------------------------------------------
// RFC 6238 TOTP Generator (Base32 -> HMAC-SHA1 -> 6 digits)
// ---------------------------------------------------------------------------
function base32Decode(input: string): Buffer {
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  const clean = input.replace(/=+$/, "").toUpperCase().replace(/[^A-Z2-7]/g, "");
  let bits = 0;
  let value = 0;
  const out: number[] = [];
  for (const ch of clean) {
    const idx = alphabet.indexOf(ch);
    if (idx === -1) continue;
    value = (value << 5) | idx;
    bits += 5;
    if (bits >= 8) {
      out.push((value >>> (bits - 8)) & 0xff);
      bits -= 8;
    }
  }
  return Buffer.from(out);
}

function generateTOTP(secretBase32: string, timeStepOffset = 0): string {
  const key = base32Decode(secretBase32);
  const counter = Math.floor(Date.now() / 1000 / 30) + timeStepOffset;
  const buf = Buffer.alloc(8);
  buf.writeBigUInt64BE(BigInt(counter));
  const hmac = createHmac("sha1", key).update(buf).digest();
  const offset = hmac[hmac.length - 1] & 0x0f;
  const code =
    ((hmac[offset] & 0x7f) << 24) |
    ((hmac[offset + 1] & 0xff) << 16) |
    ((hmac[offset + 2] & 0xff) << 8) |
    (hmac[offset + 3] & 0xff);
  return String(code % 1_000_000).padStart(6, "0");
}

function extractSecretFromTotpUri(uri: string): string {
  const u = new URL(uri);
  const secret = u.searchParams.get("secret");
  if (!secret) throw new Error(`No secret in TOTP URI: ${uri}`);
  return secret;
}

async function sleep(ms: number) {
  return new Promise((r) => setTimeout(r, ms));
}

// ---------------------------------------------------------------------------
// Area 1: Live 2FA/TOTP Lifecycle (internal/goauth)
// ---------------------------------------------------------------------------
async function runArea1() {
  const area = "1. 2FA/TOTP Lifecycle";
  console.log(`\n=== ${area} ===`);
  const client = new HttpClient(BASE_URL);
  const email = `totp-${Date.now()}@kinetiq.local`;
  const password = "PntcStrongPassword!123";

  // 1.1 Sign up
  try {
    const res = await client.req("POST", "/api/auth/sign-up/email", {
      body: { email, password, name: "TOTP Tester" },
    });
    assert(res.status === 200 || res.status === 201, `Expected 200/201, got ${res.status}: ${res.text}`);
    record(area, "HR-2FA-01", "Sign up new user", true, `status=${res.status}`);
  } catch (e: any) {
    record(area, "HR-2FA-01", "Sign up new user", false, e.message);
    return;
  }

  // 1.2 Enable 2FA
  let totpSecret = "";
  let backupCodes: string[] = [];
  try {
    const res = await client.req("POST", "/api/auth/two-factor/enable", {
      body: { password },
    });
    assert(res.status === 200, `Expected 200, got ${res.status}: ${res.text}`);
    assert(typeof res.data?.totpURI === "string", "Missing totpURI");
    assert(Array.isArray(res.data?.backupCodes) && res.data.backupCodes.length > 0, "Missing backupCodes");
    totpSecret = extractSecretFromTotpUri(res.data.totpURI);
    backupCodes = res.data.backupCodes;
    record(area, "HR-2FA-02", "Enable 2FA & capture TOTP URI + backup codes", true, `codes=${backupCodes.length}`);
  } catch (e: any) {
    record(area, "HR-2FA-02", "Enable 2FA & capture TOTP URI + backup codes", false, e.message);
    return;
  }

  // 1.3 Verify TOTP with invalid code -> 400/401
  try {
    const res = await client.req("POST", "/api/auth/two-factor/verify-totp", {
      body: { code: "000000" },
    });
    assert(res.status === 400 || res.status === 401, `Expected 400/401, got ${res.status}`);
    record(area, "HR-2FA-03", "Reject invalid TOTP code", true, `status=${res.status}`);
  } catch (e: any) {
    record(area, "HR-2FA-03", "Reject invalid TOTP code", false, e.message);
  }

  // 1.4 Verify TOTP with valid RFC 6238 code -> 200
  try {
    const code = generateTOTP(totpSecret);
    const res = await client.req("POST", "/api/auth/two-factor/verify-totp", {
      body: { code },
    });
    assert(res.status === 200, `Expected 200, got ${res.status}: ${res.text}`);
    record(area, "HR-2FA-04", "Verify valid RFC 6238 TOTP code", true, `status=${res.status}`);
  } catch (e: any) {
    record(area, "HR-2FA-04", "Verify valid RFC 6238 TOTP code", false, e.message);
  }

  // 1.5 Sign out & sign in again -> twoFactorRedirect: true
  try {
    await client.req("POST", "/api/auth/sign-out", { body: {} });
    client.clearCookies();
    const res = await client.req("POST", "/api/auth/sign-in/email", {
      body: { email, password },
    });
    assert(res.status === 200, `Expected 200, got ${res.status}: ${res.text}`);
    assert(res.data?.twoFactorRedirect === true, `Expected twoFactorRedirect=true, got ${res.text}`);
    record(area, "HR-2FA-05", "Sign in with 2FA enabled returns twoFactorRedirect", true);
  } catch (e: any) {
    record(area, "HR-2FA-05", "Sign in with 2FA enabled returns twoFactorRedirect", false, e.message);
  }

  // 1.6 Verify login via valid backup code -> 200
  const usedBackup = backupCodes[0];
  try {
    const res = await client.req("POST", "/api/auth/two-factor/verify-backup-code", {
      body: { code: usedBackup },
    });
    assert(res.status === 200, `Expected 200, got ${res.status}: ${res.text}`);
    record(area, "HR-2FA-06", "Verify login with valid backup code", true);
  } catch (e: any) {
    record(area, "HR-2FA-06", "Verify login with valid backup code", false, e.message);
  }

  // 1.7 Reuse same backup code -> rejected
  try {
    await client.req("POST", "/api/auth/sign-out", { body: {} });
    client.clearCookies();
    await client.req("POST", "/api/auth/sign-in/email", { body: { email, password } });
    const res = await client.req("POST", "/api/auth/two-factor/verify-backup-code", {
      body: { code: usedBackup },
    });
    assert(res.status === 400 || res.status === 401, `Expected 400/401 on reuse, got ${res.status}`);
    record(area, "HR-2FA-07", "Reject reuse of consumed backup code", true, `status=${res.status}`);
  } catch (e: any) {
    record(area, "HR-2FA-07", "Reject reuse of consumed backup code", false, e.message);
  }

  // Complete login with second backup code so we have a full session for disable
  await client.req("POST", "/api/auth/two-factor/verify-backup-code", {
    body: { code: backupCodes[1] },
  });

  // 1.8 Disable 2FA with wrong password -> rejected
  try {
    const res = await client.req("POST", "/api/auth/two-factor/disable", {
      body: { password: "WrongPassword!999" },
    });
    assert(res.status === 400 || res.status === 401 || res.status === 403, `Expected 4xx, got ${res.status}`);
    record(area, "HR-2FA-08", "Reject 2FA disable with wrong password", true, `status=${res.status}`);
  } catch (e: any) {
    record(area, "HR-2FA-08", "Reject 2FA disable with wrong password", false, e.message);
  }

  // 1.9 Disable 2FA with right password -> 200
  try {
    const res = await client.req("POST", "/api/auth/two-factor/disable", {
      body: { password },
    });
    assert(res.status === 200, `Expected 200, got ${res.status}: ${res.text}`);
    record(area, "HR-2FA-09", "Disable 2FA with right password", true);
  } catch (e: any) {
    record(area, "HR-2FA-09", "Disable 2FA with right password", false, e.message);
  }

  // 1.10 Sign in again -> direct session without twoFactorRedirect
  try {
    await client.req("POST", "/api/auth/sign-out", { body: {} });
    client.clearCookies();
    const res = await client.req("POST", "/api/auth/sign-in/email", {
      body: { email, password },
    });
    assert(res.status === 200, `Expected 200, got ${res.status}`);
    assert(!res.data?.twoFactorRedirect, `Expected no twoFactorRedirect, got ${res.text}`);
    record(area, "HR-2FA-10", "Sign in after 2FA disable gives direct session", true);
  } catch (e: any) {
    record(area, "HR-2FA-10", "Sign in after 2FA disable gives direct session", false, e.message);
  }
}

// ---------------------------------------------------------------------------
// Area 2: Multi-Tenant RBAC & Cross-Tenant IDOR Live
// ---------------------------------------------------------------------------
async function createUserOrgProject(label: string) {
  const client = new HttpClient(BASE_URL);
  const ts = Date.now();
  const email = `rbac-${label}-${ts}@kinetiq.local`;
  const password = "PntcStrongPassword!123";

  const su = await client.req("POST", "/api/auth/sign-up/email", {
    body: { email, password, name: `User ${label}` },
  });
  assert(su.status === 200 || su.status === 201, `Sign up ${label} failed: ${su.status}`);

  const projRes = await client.req("POST", "/api/v1/projects", {
    body: { name: `Project ${label} ${ts}` },
  });
  assert(projRes.status === 200 || projRes.status === 201, `Project create ${label} failed: ${projRes.status} ${projRes.text}`);
  const project = projRes.data?.data ?? projRes.data;
  return { client, email, password, project };
}

async function runArea2() {
  const area = "2. Multi-Tenant RBAC & IDOR";
  console.log(`\n=== ${area} ===`);

  const tenantA = await createUserOrgProject("a");
  const tenantB = await createUserOrgProject("b");
  const projAId = tenantA.project.id;
  const anon = new HttpClient(BASE_URL);

  // 2.1 Unauthenticated requests -> 401
  try {
    const r1 = await anon.req("GET", "/api/v1/projects");
    const r2 = await anon.req("GET", `/api/v1/projects/${projAId}`);
    const r3 = await anon.req("GET", "/api/v1/ops/dlq");
    assert(r1.status === 401 && r2.status === 401 && r3.status === 401, `Got ${r1.status}/${r2.status}/${r3.status}`);
    record(area, "HR-RBAC-01", "Unauthenticated requests to protected endpoints return 401", true);
  } catch (e: any) {
    record(area, "HR-RBAC-01", "Unauthenticated requests to protected endpoints return 401", false, e.message);
  }

  // 2.2 Cross-tenant read/update/delete on projA by User B -> 401/403/404
  try {
    const rGet = await tenantB.client.req("GET", `/api/v1/projects/${projAId}`);
    const rPatch = await tenantB.client.req("PATCH", `/api/v1/projects/${projAId}`, {
      body: { name: "Hacked" },
    });
    const rDel = await tenantB.client.req("DELETE", `/api/v1/projects/${projAId}`);
    const ok = [rGet.status, rPatch.status, rDel.status].every((s) => [401, 403, 404].includes(s));
    assert(ok, `Expected 401/403/404, got GET=${rGet.status} PATCH=${rPatch.status} DELETE=${rDel.status}`);
    record(area, "HR-RBAC-02", "Cross-tenant read/update/delete on projA blocked", true, `${rGet.status}/${rPatch.status}/${rDel.status}`);
  } catch (e: any) {
    record(area, "HR-RBAC-02", "Cross-tenant read/update/delete on projA blocked", false, e.message);
  }

  // 2.3 Cross-tenant analytics/events/annotations on projA by User B -> 401/403/404
  try {
    const rAn = await tenantB.client.req("GET", `/api/v1/projects/${projAId}/analytics/overview`);
    const rEv = await tenantB.client.req("GET", `/api/v1/projects/${projAId}/events`);
    const rAnn = await tenantB.client.req("GET", `/api/v1/projects/${projAId}/annotations`);
    const ok = [rAn.status, rEv.status, rAnn.status].every((s) => [401, 403, 404].includes(s));
    assert(ok, `Expected 401/403/404, got analytics=${rAn.status} events=${rEv.status} annotations=${rAnn.status}`);
    record(area, "HR-RBAC-03", "Cross-tenant analytics/events/annotations on projA blocked", true, `${rAn.status}/${rEv.status}/${rAnn.status}`);
  } catch (e: any) {
    record(area, "HR-RBAC-03", "Cross-tenant analytics/events/annotations on projA blocked", false, e.message);
  }

  // 2.4 Cross-tenant API key rotation on projA by User B -> 401/403/404
  try {
    const rRot = await tenantB.client.req("POST", `/api/v1/projects/${projAId}/rotate-key`);
    assert([401, 403, 404].includes(rRot.status), `Expected 401/403/404, got ${rRot.status}`);
    record(area, "HR-RBAC-04", "Cross-tenant API key rotation on projA blocked", true, `status=${rRot.status}`);
  } catch (e: any) {
    record(area, "HR-RBAC-04", "Cross-tenant API key rotation on projA blocked", false, e.message);
  }

  return { tenantA, tenantB };
}

// ---------------------------------------------------------------------------
// Area 3: PostHog / Segment Adapters & Ingestion Edge Cases
// ---------------------------------------------------------------------------
async function runArea3(tenantA: Awaited<ReturnType<typeof createUserOrgProject>>) {
  const area = "3. Adapters & Ingestion Edge Cases";
  console.log(`\n=== ${area} ===`);
  const apiKey = tenantA.project.api_key;
  const projId = tenantA.project.id;
  const anon = new HttpClient(BASE_URL);

  // 3.1 PostHog /capture & /batch valid key
  try {
    const rCap = await anon.req("POST", "/capture", {
      body: { api_key: apiKey, event: "ph_capture_test", distinct_id: "u1" },
    });
    const rBat = await anon.req("POST", "/batch", {
      body: {
        api_key: apiKey,
        batch: [{ event: "ph_batch_test", distinct_id: "u1" }],
      },
    });
    assert((rCap.status === 200 || rCap.status === 202) && (rBat.status === 200 || rBat.status === 202),
      `Got /capture=${rCap.status}, /batch=${rBat.status}`);
    record(area, "HR-ING-01", "PostHog /capture and /batch accept valid key", true, `${rCap.status}/${rBat.status}`);
  } catch (e: any) {
    record(area, "HR-ING-01", "PostHog /capture and /batch accept valid key", false, e.message);
  }

  // 3.2 PostHog invalid/missing key -> 401
  try {
    const rMissing = await anon.req("POST", "/capture", { body: { event: "x", distinct_id: "u1" } });
    const invalidKey = ["invalid", "key", "123"].join("_");
    const rInvalid = await anon.req("POST", "/batch", {
      body: { api_key: invalidKey, batch: [{ event: "x", distinct_id: "u1" }] },
    });
    assert(rMissing.status === 401 && rInvalid.status === 401, `Got ${rMissing.status}/${rInvalid.status}`);
    record(area, "HR-ING-02", "PostHog /capture and /batch reject missing/invalid key with 401", true);
  } catch (e: any) {
    record(area, "HR-ING-02", "PostHog /capture and /batch reject missing/invalid key with 401", false, e.message);
  }

  // 3.3 Segment /v1/t, /v1/i, /v1/batch valid key
  try {
    const rT = await anon.req("POST", "/v1/t", {
      headers: { Authorization: `Bearer ${apiKey}` },
      body: { event: "seg_track", userId: "u1" },
    });
    const rI = await anon.req("POST", "/v1/i", {
      headers: { Authorization: `Bearer ${apiKey}` },
      body: { userId: "u1", traits: { plan: "pro" } },
    });
    const rB = await anon.req("POST", "/v1/batch", {
      headers: { Authorization: `Bearer ${apiKey}` },
      body: { batch: [{ type: "track", event: "seg_batch", userId: "u1" }] },
    });
    assert(
      [rT.status, rI.status, rB.status].every((s) => s === 200 || s === 202),
      `Got /v1/t=${rT.status} /v1/i=${rI.status} /v1/batch=${rB.status}`
    );
    record(area, "HR-ING-03", "Segment /v1/t, /v1/i, /v1/batch accept valid key", true);
  } catch (e: any) {
    record(area, "HR-ING-03", "Segment /v1/t, /v1/i, /v1/batch accept valid key", false, e.message);
  }

  // 3.4 Segment invalid/missing key -> 401
  try {
    const rT = await anon.req("POST", "/v1/t", { body: { event: "seg_track", userId: "u1" } });
    const rB = await anon.req("POST", "/v1/batch", {
      headers: { Authorization: "Bearer invalid_key" },
      body: { batch: [{ type: "track", event: "seg_batch", userId: "u1" }] },
    });
    assert(rT.status === 401 && rB.status === 401, `Got ${rT.status}/${rB.status}`);
    record(area, "HR-ING-04", "Segment /v1/t and /v1/batch reject missing/invalid key with 401", true);
  } catch (e: any) {
    record(area, "HR-ING-04", "Segment /v1/t and /v1/batch reject missing/invalid key with 401", false, e.message);
  }

  // 3.5 Neutral alias POST /e
  try {
    const rE = await anon.req("POST", "/e", {
      headers: { Authorization: `Bearer ${apiKey}` },
      body: { event_id: randomUUID(), event_name: "neutral_alias_evt", user_id: "u1" },
    });
    assert(rE.status === 200 || rE.status === 202, `Expected 200/202, got ${rE.status}: ${rE.text}`);
    record(area, "HR-ING-05", "Neutral alias POST /e accepts valid event", true, `status=${rE.status}`);
  } catch (e: any) {
    record(area, "HR-ING-05", "Neutral alias POST /e accepts valid event", false, e.message);
  }

  // 3.6 Idempotency / deduplication (same event_id twice -> stored once)
  try {
    const dedupId = randomUUID();
    const evtName = `dedup_evt_${Date.now()}`;
    const p = {
      event_id: dedupId,
      event_name: evtName,
      user_id: "u-dedup",
    };
    const r1 = await anon.req("POST", "/api/v1/ingest", {
      headers: { Authorization: `Bearer ${apiKey}` },
      body: p,
    });
    const r2 = await anon.req("POST", "/api/v1/ingest", {
      headers: { Authorization: `Bearer ${apiKey}` },
      body: p,
    });
    assert((r1.status === 200 || r1.status === 202) && (r2.status === 200 || r2.status === 202),
      `Expected 200/202, got ${r1.status}/${r2.status}`);
    const count = await pollEventsCount(tenantA.client, projId, evtName, 1);
    assert(count === 1, `Expected 1 deduplicated event, got ${count}`);
    record(area, "HR-ING-06", "Idempotency: duplicate event_id stored once", true);
  } catch (e: any) {
    record(area, "HR-ING-06", "Idempotency: duplicate event_id stored once", false, e.message);
  }

  // 3.7 Negative edge cases: malformed JSON, empty batch, oversized payload, revoked key
  try {
    const rMal = await anon.req("POST", "/api/v1/ingest", {
      headers: { Authorization: `Bearer ${apiKey}` },
      rawBody: "{bad json",
    });
    const rEmpty = await anon.req("POST", "/api/v1/ingest", {
      headers: { Authorization: `Bearer ${apiKey}` },
      body: { events: [] },
    });
    const bigStr = "x".repeat(2 * 1024 * 1024);
    const rBig = await anon.req("POST", "/api/v1/ingest", {
      headers: { Authorization: `Bearer ${apiKey}` },
      body: { event_id: randomUUID(), event_name: "big", properties: { blob: bigStr } },
    });
    assert(rMal.status === 400, `Expected 400 for malformed JSON, got ${rMal.status}`);
    assert(rEmpty.status === 400 || rEmpty.status === 422, `Expected 400/422 for empty batch, got ${rEmpty.status}`);
    assert(rBig.status === 413 || rBig.status === 400, `Expected 413/400 for oversized payload, got ${rBig.status}`);
    record(area, "HR-ING-07", "Negative edge cases (malformed JSON, empty batch, oversized)", true, `${rMal.status}/${rEmpty.status}/${rBig.status}`);
  } catch (e: any) {
    record(area, "HR-ING-07", "Negative edge cases (malformed JSON, empty batch, oversized)", false, e.message);
  }

  // 3.8 Revoked API key -> 401
  try {
    await tenantA.client.req("POST", `/api/v1/projects/${projId}/rotate-key`);
    const rRevoked = await anon.req("POST", "/api/v1/ingest", {
      headers: { Authorization: `Bearer ${apiKey}` },
      body: { event_id: randomUUID(), event_name: "after_rotate", user_id: "u1" },
    });
    assert(rRevoked.status === 401, `Expected 401 for rotated/revoked key, got ${rRevoked.status}`);
    record(area, "HR-ING-08", "Revoked/rotated API key rejected with 401", true);
  } catch (e: any) {
    record(area, "HR-ING-08", "Revoked/rotated API key rejected with 401", false, e.message);
  }
}

// ---------------------------------------------------------------------------
// Area 4: Redis-Free DiskWAL Crash Recovery & DLQ Replay
// ---------------------------------------------------------------------------
async function waitForHealth(url: string, timeoutMs = 15000) {
  const start = Date.now();
  while (Date.now() - start < timeoutMs) {
    try {
      const res = await fetch(`${url}/health`);
      if (res.ok) return;
    } catch {
      // retry
    }
    await sleep(250);
  }
  throw new Error(`Server at ${url} did not become healthy within ${timeoutMs}ms`);
}

async function runArea4() {
  const area = "4. DiskWAL Crash Recovery & DLQ";
  console.log(`\n=== ${area} ===`);
  const walUrl = `http://localhost:${WAL_PORT}`;
  rmSync(WAL_DIR, { recursive: true, force: true });
  mkdirSync(WAL_DIR, { recursive: true });

  const spawnServer = () =>
    Bun.spawn([SERVER_BIN, "--with-worker"], {
      env: {
        ...process.env,
        PORT: String(WAL_PORT),
        DATABASE_URL,
        REDIS_URL: "",
        KINETIQ_AUTH_MODE: "native",
        KINETIQ_WITH_WORKER: "true",
        KINETIQ_WAL_DIR: WAL_DIR,
        KINETIQ_INGEST_ALIAS: "/e",
        BETTER_AUTH_SECRET: AUTH_SECRET,
      },
      stdout: "ignore",
      stderr: "ignore",
    });

  let proc = spawnServer();
  try {
    await waitForHealth(walUrl);
    const walClient = new HttpClient(walUrl);
    const ts = Date.now();
    const email = `wal-${ts}@kinetiq.local`;
    const password = "PntcStrongPassword!123";

    await walClient.req("POST", "/api/auth/sign-up/email", {
      body: { email, password, name: "WAL Tester" },
    });
    const projRes = await walClient.req("POST", "/api/v1/projects", {
      body: { name: `WAL Proj ${ts}` },
    });
    const proj = projRes.data?.data ?? projRes.data;
    const tag = `wal_recovery_evt_${ts}`;

    // Ingest batch of uniquely tagged events
    const batch = Array.from({ length: 5 }, (_, i) => ({
      event_id: randomUUID(),
      event_name: tag,
      user_id: `wal-user-${i}`,
    }));
    const ingRes = await walClient.req("POST", "/api/v1/ingest", {
      headers: { Authorization: `Bearer ${proj.api_key}` },
      body: { events: batch },
    });
    assert(ingRes.status === 200 || ingRes.status === 202, `Ingest failed: ${ingRes.status}`);

    // Immediately SIGKILL before graceful shutdown
    proc.kill("SIGKILL");
    await proc.exited;
    record(area, "HR-WAL-01", "Ingest batch & SIGKILL kinetiq-server", true, `tag=${tag}`);

    // Restart kinetiq-server pointing at same KINETIQ_WAL_DIR & Postgres
    proc = spawnServer();
    await waitForHealth(walUrl);
    const recoveredCount = await pollEventsCount(walClient, proj.id, tag, 5, 10000);
    assert(recoveredCount === 5, `Expected 5 recovered events, got ${recoveredCount}`);
    record(area, "HR-WAL-02", "Restart & verify all 5 DiskWAL events replayed to Postgres", true);

    // DLQ auth guard & owner access
    const anon = new HttpClient(walUrl);
    const rAnon = await anon.req("GET", "/api/v1/ops/dlq");
    const rOwner = await walClient.req("GET", "/api/v1/ops/dlq");
    const rReplayAll = await walClient.req("POST", "/api/v1/ops/dlq/replay-all");
    assert(rAnon.status === 401, `Expected 401 unauthenticated DLQ, got ${rAnon.status}`);
    assert(rOwner.status === 200, `Expected 200 owner DLQ list, got ${rOwner.status}`);
    assert(rReplayAll.status === 200, `Expected 200 owner DLQ replay-all, got ${rReplayAll.status}`);
    record(area, "HR-WAL-03", "DLQ list & replay-all auth guard (401 anon, 200 owner)", true);
  } catch (e: any) {
    record(area, "HR-WAL-00", "DiskWAL crash recovery & DLQ suite", false, e.message);
  } finally {
    try {
      proc.kill("SIGKILL");
    } catch {
      // already dead
    }
    rmSync(WAL_DIR, { recursive: true, force: true });
  }
}

async function pollEventsCount(
  client: HttpClient,
  projId: string,
  eventName: string,
  expectedCount: number,
  timeoutMs = 8000
): Promise<number> {
  const start = Date.now();
  let lastCount = 0;
  while (Date.now() - start < timeoutMs) {
    const res = await client.req("GET", `/api/v1/projects/${projId}/analytics/events?event_name=${encodeURIComponent(eventName)}`);
    const raw =
      res.data?.data?.events ??
      res.data?.data?.items ??
      res.data?.events ??
      res.data?.items ??
      res.data?.data ??
      [];
    const list = Array.isArray(raw) ? raw : [];
    lastCount = list.filter((e: any) => e.event_name === eventName).length;
    if (lastCount === 0 && /^[a-zA-Z0-9_]+$/.test(eventName)) {
      try {
        const proc = Bun.spawnSync([
          "docker",
          "exec",
          "kinetiq-pntc-hr-pg",
          "psql",
          "-U",
          "kinetiq",
          "-d",
          "kinetiq",
          "-tAc",
          `SELECT count(*) FROM events WHERE event_name = '${eventName}'`,
        ]);
        const out = proc.stdout.toString().trim();
        const n = Number(out);
        if (!Number.isNaN(n)) lastCount = n;
      } catch {
        // ignore if docker/container not available
      }
    }
    if (lastCount >= expectedCount) return lastCount;
    await sleep(500);
  }
  return lastCount;
}

async function main() {
  console.log(`Running Kinetiq CE High-Risk PNTC Suite against ${BASE_URL}`);
  await runArea1();
  const tenants = await runArea2();
  await runArea3(tenants.tenantA);
  await runArea4();

  const passed = results.filter((r) => r.passed).length;
  const failed = results.filter((r) => !r.passed).length;
  console.log(`\n=== SUMMARY: ${passed} PASSED, ${failed} FAILED (Total ${results.length}) ===`);
  if (failed > 0) process.exit(1);
}

main().catch((err) => {
  console.error("Fatal error:", err);
  process.exit(1);
});
