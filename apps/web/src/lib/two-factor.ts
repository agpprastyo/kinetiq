import { toSafeUserMessage } from "./api";

export type TwoFactorAction = "enable" | "verify" | "disable";

export interface TwoFactorErrorShape {
  code?: string;
  status?: number;
  message?: string;
}

const DEFAULT_FALLBACK: Record<TwoFactorAction, string> = {
  enable: "Unable to start 2-Step Verification right now.",
  verify: "Unable to verify the 6-digit code.",
  disable: "Unable to turn off 2-Step Verification right now.",
};

const PASSWORD_ERROR_MESSAGE: Record<TwoFactorAction, string> = {
  enable: "Incorrect password. Unable to start 2-Step Verification.",
  verify: "Invalid 6-digit code. Please check your authenticator app and try again.",
  disable: "Incorrect password. Could not turn off 2-Step Verification.",
};

/**
 * Maps Better Auth two-factor client error responses to accurate user-facing messages
 * instead of masking rate-limit, session, or server errors as invalid password errors.
 */
export function getTwoFactorErrorMessage(
  action: TwoFactorAction,
  error: TwoFactorErrorShape | null | undefined
): string {
  if (!error) return DEFAULT_FALLBACK[action];

  const code = (error.code || "").toUpperCase();
  const message = (error.message || "").trim();
  const status = error.status;

  if (
    code === "INVALID_PASSWORD" ||
    (status === 400 && /invalid password/i.test(message))
  ) {
    return PASSWORD_ERROR_MESSAGE[action];
  }

  if (
    code === "INVALID_CODE" ||
    code === "INVALID_TWO_FACTOR_COOKIE" ||
    (action === "verify" && status === 401)
  ) {
    return "Invalid 6-digit code. Please check your authenticator app and try again.";
  }

  if (status === 429 || code === "TOO_MANY_REQUESTS") {
    return "Too many attempts. Please wait a few seconds and try again.";
  }

  if (status === 401 || code === "UNAUTHORIZED") {
    return "Your session has expired. Please sign in again.";
  }

  if (status === 403 || /origin/i.test(code)) {
    return "Request blocked by security policy. Please reload the page and try again.";
  }

  if (code === "CREDENTIAL_ACCOUNT_NOT_FOUND") {
    return "This account does not have a password configured. Set a password or contact support.";
  }

  if (code === "TOTP_ALREADY_ENABLED") {
    return "2-Step Verification is already enabled on your account.";
  }

  if (typeof status === "number" && status >= 500) {
    return "Service is temporarily unavailable. Please try again in a moment.";
  }

  if (message) {
    return toSafeUserMessage(new Error(message), DEFAULT_FALLBACK[action]);
  }

  return DEFAULT_FALLBACK[action];
}
