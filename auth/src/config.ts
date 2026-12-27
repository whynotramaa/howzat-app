import { createHash } from "node:crypto";

function need(name: string): string {
  const value = process.env[name]?.trim();
  if (!value) throw new Error(`${name} is required`);
  return value;
}

const secret = need("BETTER_AUTH_SECRET");

const address = (value: string) => value.trim().replace(/\/+$/, "");

export const config = {
  secret,
  internalKey: createHash("sha256").update(`internal:${secret}`).digest("hex"),
  name: process.env.APP_NAME?.trim() || "Howzat",
  url: address(process.env.APP_URL?.trim() || "http://localhost:5173"),
  otherUrls: (process.env.OTHER_APP_URLS ?? "").split(",").map(address).filter(Boolean),
  apiUrl: address(process.env.API_URL?.trim() || "http://127.0.0.1:8080"),
  dataDir: process.env.DATA_DIR?.trim() || "/data",
  port: Number(process.env.AUTH_PORT ?? 3001),
  google:
    process.env.GOOGLE_CLIENT_ID && process.env.GOOGLE_CLIENT_SECRET
      ? {
          clientId: process.env.GOOGLE_CLIENT_ID,
          clientSecret: process.env.GOOGLE_CLIENT_SECRET,
          prompt: "select_account" as const,
        }
      : undefined,
  emailReady: Boolean(process.env.RESEND_API_KEY && process.env.EMAIL_FROM),
};
