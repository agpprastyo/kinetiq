import { toSafeUserMessage } from "./api";

export interface LoginErrorShape {
  code?: string;
  status?: number;
  message?: string;
}

const GENERIC_LOGIN_ERROR = "Unable to sign in right now. Please try again.";
const SERVICE_UNAVAILABLE_ERROR =
  "Authentication service is currently unavailable. Please try again in a moment.";

/**
 * Maps sign-in errors to safe user-facing messages so 5xx/network failures
 * are not masked as "Invalid email or password.".
 */
export function getLoginErrorMessage(
  error: LoginErrorShape | null | undefined,
): string {
  if (!error) return GENERIC_LOGIN_ERROR;

  const code = (error.code || "").toUpperCase();
  const message = (error.message || "").trim();
  const status = error.status;

  if (status === 429 || code === "TOO_MANY_REQUESTS") {
    return "Too many sign-in attempts. Please wait a few seconds and try again.";
  }

  if (typeof status === "number" && (status >= 500 || status === 0)) {
    return SERVICE_UNAVAILABLE_ERROR;
  }

  if (
    /failed to fetch|networkerror|err_connection_refused|bad gateway|service unavailable|gateway timeout/i.test(
      message,
    )
  ) {
    return SERVICE_UNAVAILABLE_ERROR;
  }

  if (
    code === "INVALID_EMAIL_OR_PASSWORD" ||
    status === 401 ||
    (status === 400 && /invalid/i.test(message))
  ) {
    return "Invalid email or password.";
  }

  if (message) {
    return toSafeUserMessage(new Error(message), GENERIC_LOGIN_ERROR);
  }

  return GENERIC_LOGIN_ERROR;
}
