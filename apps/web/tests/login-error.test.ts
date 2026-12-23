import { describe, expect, it } from "bun:test";
import { getLoginErrorMessage } from "../src/lib/login-error";

describe("getLoginErrorMessage (Refs #170)", () => {
  it("reports service unavailability for 5xx and network errors instead of invalid credentials", () => {
    expect(getLoginErrorMessage({ status: 502 })).toBe(
      "Authentication service is currently unavailable. Please try again in a moment.",
    );
    expect(getLoginErrorMessage({ status: 503, message: "Service Unavailable" })).toBe(
      "Authentication service is currently unavailable. Please try again in a moment.",
    );
    expect(getLoginErrorMessage({ status: 0, message: "Failed to fetch" })).toBe(
      "Authentication service is currently unavailable. Please try again in a moment.",
    );
    expect(getLoginErrorMessage({ message: "Bad Gateway" })).not.toContain("Invalid email");
  });

  it("reports invalid credentials for 401 or INVALID_EMAIL_OR_PASSWORD", () => {
    expect(getLoginErrorMessage({ status: 401, code: "INVALID_EMAIL_OR_PASSWORD" })).toBe(
      "Invalid email or password.",
    );
    expect(getLoginErrorMessage({ status: 400, message: "Invalid email or password" })).toBe(
      "Invalid email or password.",
    );
  });

  it("reports rate limiting on 429", () => {
    expect(getLoginErrorMessage({ status: 429 })).toContain("Too many sign-in attempts");
  });

  it("falls back to generic message when error has no status or message", () => {
    expect(getLoginErrorMessage(undefined)).toBe("Unable to sign in right now. Please try again.");
    expect(getLoginErrorMessage({})).toBe("Unable to sign in right now. Please try again.");
  });
});
