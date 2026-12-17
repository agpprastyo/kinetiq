import { afterAll, describe, expect, it } from "bun:test";
import { createOTP } from "@better-auth/utils/otp";
import app from "./index";
import { auth, pool } from "./auth";

const TEST_ORIGIN = "http://localhost:3000";
const createdEmails: string[] = [];

function base32Decode(str: string): string {
  const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567";
  let bits = "";
  for (const ch of str.replace(/=+$/, "").toUpperCase()) {
    const val = alphabet.indexOf(ch);
    if (val >= 0) bits += val.toString(2).padStart(5, "0");
  }
  const bytes: number[] = [];
  for (let i = 0; i + 8 <= bits.length; i += 8) {
    bytes.push(parseInt(bits.slice(i, i + 8), 2));
  }
  return Buffer.from(bytes).toString("utf8");
}

function mergeCookies(jar: Map<string, string>, headers: Headers) {
  for (const sc of headers.getSetCookie()) {
    const [pair] = sc.split(";");
    const eq = pair.indexOf("=");
    if (eq > 0) {
      const k = pair.slice(0, eq).trim();
      const v = pair.slice(eq + 1).trim();
      if (v === "") jar.delete(k);
      else jar.set(k, v);
    }
  }
}

function cookieHeader(jar: Map<string, string>): string {
  return [...jar.entries()].map(([k, v]) => `${k}=${v}`).join("; ");
}

async function enableAndVerifyTotp(jar: Map<string, string>, password: string): Promise<string> {
  const enableRes = await app.request("/api/auth/two-factor/enable", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      origin: TEST_ORIGIN,
      cookie: cookieHeader(jar),
    },
    body: JSON.stringify({ password }),
  });
  expect(enableRes.status).toBe(200);
  mergeCookies(jar, enableRes.headers);
  const enableBody = await enableRes.json();
  expect(enableBody.totpURI).toBeTruthy();

  const b32Secret = new URL(enableBody.totpURI).searchParams.get("secret")!;
  const rawSecret = base32Decode(b32Secret);
  const code = await createOTP(rawSecret, { digits: 6, period: 30 }).totp();

  const verifyRes = await app.request("/api/auth/two-factor/verify-totp", {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      origin: TEST_ORIGIN,
      cookie: cookieHeader(jar),
    },
    body: JSON.stringify({ code }),
  });
  expect(verifyRes.status).toBe(200);
  mergeCookies(jar, verifyRes.headers);

  return rawSecret;
}

describe("Two-Factor Authentication Disable Flow", () => {
  afterAll(async () => {
    if (createdEmails.length > 0) {
      await pool.query(`DELETE FROM "user" WHERE "email" = ANY($1::text[])`, [createdEmails]);
    }
  });

  it("turns off 2FA with correct password and rejects wrong password after full 2FA sign-in", async () => {
    const email = `tfa_disable_${Date.now()}@example.com`;
    const password = "CorrectPassword123!";
    createdEmails.push(email);

    const jar = new Map<string, string>();
    const signUpRes = await app.request("/api/auth/sign-up/email", {
      method: "POST",
      headers: { "Content-Type": "application/json", origin: TEST_ORIGIN },
      body: JSON.stringify({ email, password, name: "2FA Test User" }),
    });
    expect(signUpRes.status).toBe(200);
    mergeCookies(jar, signUpRes.headers);

    const rawSecret = await enableAndVerifyTotp(jar, password);

    // Sign out and sign back in through the 2FA challenge to simulate returning to /app/profile
    const signOutRes = await app.request("/api/auth/sign-out", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        origin: TEST_ORIGIN,
        cookie: cookieHeader(jar),
      },
      body: JSON.stringify({}),
    });
    expect(signOutRes.status).toBe(200);
    mergeCookies(jar, signOutRes.headers);

    const signInRes = await app.request("/api/auth/sign-in/email", {
      method: "POST",
      headers: { "Content-Type": "application/json", origin: TEST_ORIGIN },
      body: JSON.stringify({ email, password }),
    });
    expect(signInRes.status).toBe(200);
    mergeCookies(jar, signInRes.headers);
    const signInData = await signInRes.json();
    expect(signInData.twoFactorRedirect).toBe(true);

    const challengeCode = await createOTP(rawSecret, { digits: 6, period: 30 }).totp();
    const challengeRes = await app.request("/api/auth/two-factor/verify-totp", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        origin: TEST_ORIGIN,
        cookie: cookieHeader(jar),
      },
      body: JSON.stringify({ code: challengeCode }),
    });
    expect(challengeRes.status).toBe(200);
    mergeCookies(jar, challengeRes.headers);

    // Wrong password must fail and leave 2FA active
    const wrongDisableRes = await app.request("/api/auth/two-factor/disable", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        origin: TEST_ORIGIN,
        cookie: cookieHeader(jar),
      },
      body: JSON.stringify({ password: "WrongPassword123!" }),
    });
    expect(wrongDisableRes.status).toBe(400);
    const wrongDisableBody = await wrongDisableRes.json();
    expect(wrongDisableBody.code).toBe("INVALID_PASSWORD");

    const preDisableDb = await pool.query(
      `SELECT "twoFactorEnabled" FROM "user" WHERE "email" = $1`,
      [email]
    );
    expect(preDisableDb.rows[0].twoFactorEnabled).toBe(true);

    // Correct password must succeed and clear twoFactorEnabled + twoFactor table row
    const okDisableRes = await app.request("/api/auth/two-factor/disable", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        origin: TEST_ORIGIN,
        cookie: cookieHeader(jar),
      },
      body: JSON.stringify({ password }),
    });
    expect(okDisableRes.status).toBe(200);
    mergeCookies(jar, okDisableRes.headers);
    const okDisableBody = await okDisableRes.json();
    expect(okDisableBody.status).toBe(true);

    const postDisableDb = await pool.query(
      `SELECT u."id", u."twoFactorEnabled", (SELECT COUNT(*)::int FROM "twoFactor" tf WHERE tf."userId" = u."id") AS tf_count
       FROM "user" u WHERE u."email" = $1`,
      [email]
    );
    expect(postDisableDb.rows[0].twoFactorEnabled).toBe(false);
    expect(postDisableDb.rows[0].tf_count).toBe(0);

    // Session remains valid and updated after disabling 2FA
    const sessionRes = await app.request("/api/auth/get-session", {
      headers: { origin: TEST_ORIGIN, cookie: cookieHeader(jar) },
    });
    expect(sessionRes.status).toBe(200);
    const sessionBody = await sessionRes.json();
    expect(sessionBody.user.twoFactorEnabled).toBe(false);
  });

  it("supports initial-setup superadmin accounts (auth.api.signUpEmail) turning off 2FA", async () => {
    const email = `setup_admin_2fa_${Date.now()}@example.com`;
    const password = "SetupMasterPassword123!";
    createdEmails.push(email);

    // Mirrors createPgSetupStore.initialize() in setup-store.ts
    const { headers, response } = await auth.api.signUpEmail({
      body: { name: "Initial Setup Admin", email, password },
      returnHeaders: true,
    });
    await pool.query(
      `UPDATE "user" SET "isPlatformStaff" = TRUE, "staffRole" = 'superadmin', "emailVerified" = TRUE WHERE "id" = $1`,
      [response.user.id]
    );

    const jar = new Map<string, string>();
    mergeCookies(jar, headers);

    await enableAndVerifyTotp(jar, password);

    const failRes = await app.request("/api/auth/two-factor/disable", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        origin: TEST_ORIGIN,
        cookie: cookieHeader(jar),
      },
      body: JSON.stringify({ password: "IncorrectSetupPassword!" }),
    });
    expect(failRes.status).toBe(400);
    expect((await failRes.json()).code).toBe("INVALID_PASSWORD");

    const passRes = await app.request("/api/auth/two-factor/disable", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        origin: TEST_ORIGIN,
        cookie: cookieHeader(jar),
      },
      body: JSON.stringify({ password }),
    });
    expect(passRes.status).toBe(200);
    expect((await passRes.json()).status).toBe(true);
  });

  it("verifies against the updated password after changePassword when disabling 2FA", async () => {
    const email = `tfa_pwd_change_${Date.now()}@example.com`;
    const initialPassword = "InitialPassword123!";
    const updatedPassword = "UpdatedPassword456!";
    createdEmails.push(email);

    const jar = new Map<string, string>();
    const signUpRes = await app.request("/api/auth/sign-up/email", {
      method: "POST",
      headers: { "Content-Type": "application/json", origin: TEST_ORIGIN },
      body: JSON.stringify({ email, password: initialPassword, name: "Pwd Change User" }),
    });
    expect(signUpRes.status).toBe(200);
    mergeCookies(jar, signUpRes.headers);

    await enableAndVerifyTotp(jar, initialPassword);

    const changeRes = await app.request("/api/auth/change-password", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        origin: TEST_ORIGIN,
        cookie: cookieHeader(jar),
      },
      body: JSON.stringify({
        currentPassword: initialPassword,
        newPassword: updatedPassword,
        revokeOtherSessions: true,
      }),
    });
    expect(changeRes.status).toBe(200);
    mergeCookies(jar, changeRes.headers);

    // Old password must be rejected
    const oldPwdDisable = await app.request("/api/auth/two-factor/disable", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        origin: TEST_ORIGIN,
        cookie: cookieHeader(jar),
      },
      body: JSON.stringify({ password: initialPassword }),
    });
    expect(oldPwdDisable.status).toBe(400);
    expect((await oldPwdDisable.json()).code).toBe("INVALID_PASSWORD");

    // New password must succeed
    const newPwdDisable = await app.request("/api/auth/two-factor/disable", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        origin: TEST_ORIGIN,
        cookie: cookieHeader(jar),
      },
      body: JSON.stringify({ password: updatedPassword }),
    });
    expect(newPwdDisable.status).toBe(200);
    expect((await newPwdDisable.json()).status).toBe(true);
  });
});
