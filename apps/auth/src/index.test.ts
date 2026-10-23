import { describe, expect, it } from "bun:test";
import app from "./index";

const INTERNAL_SECRET = process.env.AUTH_INTERNAL_SECRET || "test-internal-secret";

describe("Auth Service Seam", () => {
  it("rejects introspection request when X-Internal-Auth header is missing or invalid", async () => {
    const resNoHeader = await app.request("/internal/session/introspect", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ cookie: "some-cookie" }),
    });
    expect([401, 403]).toContain(resNoHeader.status);

    const resWrongSecret = await app.request("/internal/session/introspect", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Internal-Auth": "wrong-secret",
      },
      body: JSON.stringify({ cookie: "some-cookie" }),
    });
    expect([401, 403]).toContain(resWrongSecret.status);
  });

  it("handles sign-up and validates session through private introspection", async () => {
    const testEmail = `test_${Date.now()}@example.com`;
    const testPassword = "Password123!";
    const testName = "Test User";

    // 1. Sign up user
    const signUpRes = await app.request("/api/auth/sign-up/email", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        email: testEmail,
        password: testPassword,
        name: testName,
      }),
    });

    expect(signUpRes.status).toBe(200);
    const setCookie = signUpRes.headers.get("set-cookie");
    expect(setCookie).toBeTruthy();

    // 2. Introspect valid session
    const introspectRes = await app.request("/internal/session/introspect", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Internal-Auth": INTERNAL_SECRET,
      },
      body: JSON.stringify({ cookie: setCookie }),
    });

    expect(introspectRes.status).toBe(200);
    const data = await introspectRes.json();
    expect(data.authenticated).toBe(true);
    expect(data.user).toBeDefined();
    expect(data.user.id).toBeDefined();
    expect(data.session).toBeDefined();
    expect(data.session.expiresAt).toBeDefined();

    // 3. Introspect invalid cookie returns authenticated: false
    const invalidIntrospectRes = await app.request("/internal/session/introspect", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Internal-Auth": INTERNAL_SECRET,
      },
      body: JSON.stringify({ cookie: "better-auth.session_token=invalid-token" }),
    });

    expect(invalidIntrospectRes.status).toBe(200);
    const invalidData = await invalidIntrospectRes.json();
    expect(invalidData.authenticated).toBe(false);

    // 4. Sign out
    const signOutRes = await app.request("/api/auth/sign-out", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        cookie: setCookie!,
      },
      body: JSON.stringify({}),
    });
    expect([200, 302]).toContain(signOutRes.status);

    // 5. Introspecting after sign-out should now be unauthenticated
    const afterSignOutIntrospect = await app.request("/internal/session/introspect", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-Internal-Auth": INTERNAL_SECRET,
      },
      body: JSON.stringify({ cookie: setCookie }),
    });
    const afterSignOutData = await afterSignOutIntrospect.json();
    expect(afterSignOutData.authenticated).toBe(false);
  });

  describe("Phase 7: Emergency 2FA Account Recovery (Seam A)", () => {
    it("rejects 2FA reset when not authenticated or not platform staff", async () => {
      const res = await app.request("/api/ops/users/fake-user-id/reset-2fa", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ reason: "Customer ticket #1234" }),
      });
      expect([401, 403]).toContain(res.status);
    });

    it("requires mandatory justification reason to perform emergency 2FA reset", async () => {
      // Create a superadmin staff user
      const adminEmail = `admin_${Date.now()}@example.com`;
      const pass = "Password123!";
      const signUpRes = await app.request("/api/auth/sign-up/email", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: adminEmail, password: pass, name: "Admin User" }),
      });
      const cookie = signUpRes.headers.get("set-cookie")!;

      // Mark user as platform staff superadmin
      const { pool } = await import("./auth");
      await pool.query(`UPDATE "user" SET "isPlatformStaff" = TRUE, "staffRole" = 'superadmin' WHERE "email" = $1`, [adminEmail]);

      // Attempt 2FA reset without reason
      const failRes = await app.request("/api/ops/users/fake-user-id/reset-2fa", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          cookie,
        },
        body: JSON.stringify({ reason: "   " }),
      });
      expect(failRes.status).toBe(400);
      const failData = await failRes.json();
      expect(failData.error.message).toContain("reason");
    });

    it("resets twoFactorEnabled flag, cleans twoFactor records, and logs audit trail", async () => {
      const { pool } = await import("./auth");

      // 1. Create target user with 2FA simulated enabled
      const targetEmail = `target_${Date.now()}@example.com`;
      const pass = "Password123!";
      const targetSignUp = await app.request("/api/auth/sign-up/email", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: targetEmail, password: pass, name: "Target 2FA User" }),
      });
      expect(targetSignUp.status).toBe(200);

      const targetUserQuery = await pool.query(`SELECT "id" FROM "user" WHERE "email" = $1`, [targetEmail]);
      const targetUserId = targetUserQuery.rows[0].id;

      // Simulate 2FA active in database
      await pool.query(`UPDATE "user" SET "twoFactorEnabled" = TRUE WHERE "id" = $1`, [targetUserId]);
      await pool.query(
        `INSERT INTO "twoFactor" ("id", "userId", "secret", "backupCodes") VALUES ($1, $2, $3, $4)`,
        [`tf_${Date.now()}`, targetUserId, "mocksecret", "mockbackupcodes"]
      );

      // Verify active 2FA state
      const preCheck = await pool.query(`SELECT "twoFactorEnabled" FROM "user" WHERE "id" = $1`, [targetUserId]);
      expect(preCheck.rows[0].twoFactorEnabled).toBe(true);

      // 2. Admin resets 2FA
      const adminEmail = `admin_support_${Date.now()}@example.com`;
      const adminSignUp = await app.request("/api/auth/sign-up/email", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: adminEmail, password: pass, name: "Support Agent" }),
      });
      const adminCookie = adminSignUp.headers.get("set-cookie")!;
      await pool.query(`UPDATE "user" SET "isPlatformStaff" = TRUE, "staffRole" = 'support' WHERE "email" = $1`, [adminEmail]);

      const resetRes = await app.request(`/api/ops/users/${targetUserId}/reset-2fa`, {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          cookie: adminCookie,
        },
        body: JSON.stringify({ reason: "Emergency recovery requested via support ticket #9876" }),
      });

      expect(resetRes.status).toBe(200);
      const resetData = await resetRes.json();
      expect(resetData.status).toBe("ok");
      expect(resetData.userId).toBe(targetUserId);
      expect(resetData.twoFactorReset).toBe(true);

      // 3. Verify DB state is reset
      const postCheck = await pool.query(`SELECT "twoFactorEnabled" FROM "user" WHERE "id" = $1`, [targetUserId]);
      expect(postCheck.rows[0].twoFactorEnabled).toBe(false);

      const tfRecordCheck = await pool.query(`SELECT COUNT(*) FROM "twoFactor" WHERE "userId" = $1`, [targetUserId]);
      expect(Number(tfRecordCheck.rows[0].count)).toBe(0);

      // 4. Verify audit trail logged
      const auditCheck = await pool.query(
        `SELECT "action", "target_id", "details" FROM "platform_audit_logs" WHERE "target_id" = $1 AND "action" = 'EMERGENCY_2FA_RESET'`,
        [targetUserId]
      );
      expect(auditCheck.rows.length).toBeGreaterThan(0);
      expect(auditCheck.rows[0].action).toBe("EMERGENCY_2FA_RESET");
      const detailsStr = typeof auditCheck.rows[0].details === "string" 
        ? auditCheck.rows[0].details 
        : JSON.stringify(auditCheck.rows[0].details);
      expect(detailsStr).toContain("#9876");
    });
  });

  describe("Phase 7: Tenant Impersonation & Session Delegation (Seam B)", () => {
    it("rejects impersonation when not authenticated or not platform staff", async () => {
      const res = await app.request("/api/ops/impersonate", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ userId: "target-user" }),
      });
      expect([401, 403]).toContain(res.status);
    });

    it("allows platform staff to impersonate tenant user and stop impersonation with audit trails", async () => {
      const { pool } = await import("./auth");

      // 1. Create target tenant user
      const tenantEmail = `tenant_imp_${Date.now()}@example.com`;
      const pass = "Password123!";
      const tenantSignUp = await app.request("/api/auth/sign-up/email", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: tenantEmail, password: pass, name: "Tenant User" }),
      });
      expect(tenantSignUp.status).toBe(200);
      const tenantQuery = await pool.query(`SELECT "id" FROM "user" WHERE "email" = $1`, [tenantEmail]);
      const targetUserId = tenantQuery.rows[0].id;

      // 2. Create platform staff admin
      const staffEmail = `staff_imp_${Date.now()}@example.com`;
      const staffSignUp = await app.request("/api/auth/sign-up/email", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: staffEmail, password: pass, name: "Staff Member" }),
      });
      const staffCookie = staffSignUp.headers.get("set-cookie")!;
      await pool.query(`UPDATE "user" SET "isPlatformStaff" = TRUE, "staffRole" = 'superadmin' WHERE "email" = $1`, [staffEmail]);

      // 3. Request Impersonation
      const impRes = await app.request("/api/ops/impersonate", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          cookie: staffCookie,
        },
        body: JSON.stringify({ userId: targetUserId }),
      });

      expect(impRes.status).toBe(200);
      const impData = await impRes.json();
      expect(impData.status).toBe("ok");
      expect(impData.impersonating).toBe(true);
      expect(impData.targetUser.email).toBe(tenantEmail);

      // Verify audit log for starting impersonation
      const auditStart = await pool.query(
        `SELECT "action", "target_id" FROM "platform_audit_logs" WHERE "target_id" = $1 AND "action" = 'USER_IMPERSONATION_STARTED'`,
        [targetUserId]
      );
      expect(auditStart.rows.length).toBeGreaterThan(0);

      // 4. Stop Impersonation
      const stopRes = await app.request("/api/ops/stop-impersonating", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          cookie: staffCookie,
        },
        body: JSON.stringify({ targetUserId }),
      });
      expect(stopRes.status).toBe(200);
      const stopData = await stopRes.json();
      expect(stopData.status).toBe("ok");
      expect(stopData.stopped).toBe(true);

      // Verify audit log for ending impersonation
      const auditEnd = await pool.query(
        `SELECT "action", "target_id" FROM "platform_audit_logs" WHERE "target_id" = $1 AND "action" = 'USER_IMPERSONATION_ENDED'`,
        [targetUserId]
      );
      expect(auditEnd.rows.length).toBeGreaterThan(0);
    });
  });
});
