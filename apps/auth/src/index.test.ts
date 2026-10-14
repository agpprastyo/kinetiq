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
});
