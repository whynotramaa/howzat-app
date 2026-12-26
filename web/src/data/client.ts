import type { ErrorResponse } from "./gen/api";

export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    readonly details: Record<string, unknown> = {},
  ) {
    super(message);
  }
}

export class Unreachable extends Error {
  constructor(readonly retryAfter = 0) {
    super("unreachable");
  }
}

type Token = { value: string; expires: number };

const root = "/api/v1";
const spare = 60_000;
let token: Token | undefined;
let asking: Promise<Token | undefined> | undefined;
let viewAs = "";

export function setViewAs(ticket: string) {
  viewAs = ticket;
}

export function forgetToken() {
  token = undefined;
}

async function reach(path: string, init: RequestInit): Promise<Response> {
  let response: Response;
  try {
    response = await fetch(path, init);
  } catch (error) {
    if (init.signal?.aborted) throw error;
    throw new Unreachable();
  }
  const asleep = !response.headers.get("Content-Type")?.startsWith("application/json");
  if (response.status >= 502 || (response.status === 409 && asleep))
    throw new Unreachable(Number(response.headers.get("Retry-After")) || 0);
  return response;
}

async function askToken(): Promise<Token | undefined> {
  const response = await reach("/api/auth/token", { credentials: "same-origin" });
  if (response.status === 401) return undefined;
  if (!response.ok) throw await problem(response);
  const { token: value } = (await response.json()) as { token: string };
  const claims = JSON.parse(
    atob((value.split(".")[1] ?? "").replace(/-/g, "+").replace(/_/g, "/")),
  ) as {
    exp: number;
    iat: number;
  };
  return { value, expires: Date.now() + (claims.exp - claims.iat) * 1000 };
}

async function accessToken(): Promise<string | undefined> {
  if (token && token.expires - spare > Date.now()) return token.value;
  asking ??= askToken().finally(() => {
    asking = undefined;
  });
  token = await asking;
  return token?.value;
}

async function problem(response: Response): Promise<ApiError> {
  try {
    const { error } = (await response.json()) as ErrorResponse;
    return new ApiError(response.status, error.code, error.message, error.details);
  } catch {
    return new ApiError(response.status, "unknown", "Something went wrong. Try again.");
  }
}

export type Call = {
  method?: string;
  body?: unknown;
  key?: string;
  open?: boolean;
  signal?: AbortSignal;
};

export async function call(path: string, options: Call = {}): Promise<Response> {
  const headers = new Headers();
  if (!options.open) {
    const value = await accessToken();
    if (!value) throw new ApiError(401, "sign_in", "Sign in to carry on.");
    headers.set("Authorization", `Bearer ${value}`);
    if (viewAs) headers.set("X-View-As", viewAs);
  }
  if (options.key) headers.set("Idempotency-Key", options.key);
  let body: BodyInit | undefined;
  if (options.body instanceof Blob) {
    body = options.body;
    if (options.body.type) headers.set("Content-Type", options.body.type);
  } else if (options.body !== undefined) {
    body = JSON.stringify(options.body);
    headers.set("Content-Type", "application/json");
  }
  const response = await reach(root + path, {
    method: options.method ?? "GET",
    headers,
    body,
    signal: options.signal,
  });
  if (response.ok) return response;
  if (response.status === 401) forgetToken();
  throw await problem(response);
}

export async function request<T>(path: string, options?: Call): Promise<T> {
  const response = await call(path, options);
  return (response.status === 204 ? undefined : await response.json()) as T;
}

export async function download(path: string, name: string, options?: Call) {
  const blob = await (await call(path, options)).blob();
  const link = document.createElement("a");
  link.href = URL.createObjectURL(blob);
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 60_000);
}
