import { ApiError, forgetToken, setViewAs, Unreachable } from "./client";
import { db, keep, recall } from "./db";
import { forgetDevice } from "./device";
import { closeCache } from "./queries";

type Failure = { message?: string; code?: string };

async function ask<T>(path: string, body: unknown): Promise<T> {
  let response: Response;
  try {
    response = await fetch(`/api/auth${path}`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      credentials: "same-origin",
      body: JSON.stringify(body),
    });
  } catch {
    throw new Unreachable();
  }
  if (response.ok) return (await response.json()) as T;
  if (response.status >= 502)
    throw new Unreachable(Number(response.headers.get("Retry-After")) || 0);
  const failure = (await response.json().catch(() => ({}))) as Failure;
  throw new ApiError(response.status, failure.code ?? "unknown", failure.message ?? "");
}

type Entered = { token: string | null };

const place = (path: string) => new URL(path, window.location.origin).href;

export const signIn = (email: string, password: string) =>
  ask("/sign-in/email", { email, password });

export const signUp = (email: string, password: string) =>
  ask<Entered>("/sign-up/email", { email, password, name: email.split("@")[0] });

export const sendCode = (email: string) =>
  ask("/email-otp/send-verification-otp", { email, type: "email-verification" });

export const confirmEmail = (email: string, otp: string) =>
  ask<Entered>("/email-otp/verify-email", { email, otp });

export async function signInWithGoogle(next: string) {
  const { url } = await ask<{ url: string }>("/sign-in/social", {
    provider: "google",
    callbackURL: place(next),
    errorCallbackURL: place("/sign-in?problem=google"),
  });
  window.location.assign(url);
}

export const askReset = (email: string) => ask("/email-otp/request-password-reset", { email });

export const checkReset = (email: string, otp: string) =>
  ask("/email-otp/check-verification-otp", { email, otp, type: "forget-password" });

export const resetPassword = (email: string, otp: string, password: string) =>
  ask("/email-otp/reset-password", { email, otp, password });

export const markSignedIn = () => keep("signed-in", true);
export const wasSignedIn = () => recall<boolean>("signed-in");

export async function clearPhone() {
  forgetToken();
  setViewAs("");
  closeCache();
  await db.transaction("rw", db.tables, () => Promise.all(db.tables.map((table) => table.clear())));
  forgetDevice();
}

export async function signOut() {
  await ask("/sign-out", {});
  await clearPhone();
}
