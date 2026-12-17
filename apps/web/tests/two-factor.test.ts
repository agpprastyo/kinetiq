import { describe, expect, it } from "bun:test";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { getTwoFactorErrorMessage } from "../src/lib/two-factor";

describe("getTwoFactorErrorMessage", () => {
  it("reports incorrect password only for INVALID_PASSWORD errors", () => {
    expect(
      getTwoFactorErrorMessage("disable", {
        code: "INVALID_PASSWORD",
        status: 400,
        message: "Invalid password",
      })
    ).toBe("Incorrect password. Could not turn off 2-Step Verification.");

    expect(
      getTwoFactorErrorMessage("enable", {
        code: "INVALID_PASSWORD",
        status: 400,
        message: "Invalid password",
      })
    ).toBe("Incorrect password. Unable to start 2-Step Verification.");
  });

  it("does not mislabel rate-limit, session expiry, origin, or server errors as incorrect password", () => {
    const rateLimited = getTwoFactorErrorMessage("disable", {
      code: "TOO_MANY_REQUESTS",
      status: 429,
      message: "Too many requests",
    });
    expect(rateLimited).toContain("Too many attempts");
    expect(rateLimited).not.toContain("Incorrect password");

    const expired = getTwoFactorErrorMessage("disable", {
      code: "UNAUTHORIZED",
      status: 401,
      message: "Unauthorized",
    });
    expect(expired).toContain("session has expired");
    expect(expired).not.toContain("Incorrect password");

    const blocked = getTwoFactorErrorMessage("disable", {
      code: "INVALID_ORIGIN",
      status: 403,
      message: "Invalid origin",
    });
    expect(blocked).toContain("security policy");
    expect(blocked).not.toContain("Incorrect password");

    const serverErr = getTwoFactorErrorMessage("disable", {
      status: 500,
      message: "Internal Server Error",
    });
    expect(serverErr).toContain("temporarily unavailable");
    expect(serverErr).not.toContain("Incorrect password");
  });

  it("maps TOTP verification and missing credential account errors accurately", () => {
    expect(
      getTwoFactorErrorMessage("verify", {
        code: "INVALID_CODE",
        status: 400,
      })
    ).toContain("Invalid 6-digit code");

    expect(
      getTwoFactorErrorMessage("disable", {
        code: "CREDENTIAL_ACCOUNT_NOT_FOUND",
        status: 400,
      })
    ).toContain("does not have a password configured");
  });
});

describe("/app/profile 2FA form wiring", () => {
  const profileSource = readFileSync(
    resolve(import.meta.dir, "../src/routes/app/profile/+page.svelte"),
    "utf8"
  );

  it("routes two-factor errors through getTwoFactorErrorMessage instead of hardcoding incorrect password", () => {
    expect(profileSource).toContain('getTwoFactorErrorMessage("disable", res.error)');
    expect(profileSource).toContain('getTwoFactorErrorMessage("enable", res.error)');
    expect(profileSource).toContain('getTwoFactorErrorMessage("verify", res.error)');
  });

  it("isolates enable/disable password fields with distinct names and visibility toggles", () => {
    expect(profileSource).toContain('id="enable2faPwd"');
    expect(profileSource).toContain('name="enable2faPassword"');
    expect(profileSource).toContain('id="disable2faPwd"');
    expect(profileSource).toContain('name="disable2faPassword"');
    expect(profileSource).toContain("bind:value={disable2faPassword}");
    expect(profileSource).toContain("authClient.twoFactor.disable({\n        password: disable2faPassword,");
    expect(profileSource).toContain("showDisable2faPassword");
  });
});
