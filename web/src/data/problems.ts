import { t } from "../strings.en";
import { ApiError, Unreachable } from "./client";

export function explain(error: unknown): string {
  if (error instanceof Unreachable)
    return navigator.onLine ? t.problems.asleep : t.problems.offline;
  if (error instanceof ApiError) return error.message;
  return t.problems.unknown;
}

export const denied = (error: unknown) => error instanceof ApiError && error.status === 403;
export const missing = (error: unknown) => error instanceof ApiError && error.status === 404;
export const signedOut = (error: unknown) => error instanceof ApiError && error.status === 401;
