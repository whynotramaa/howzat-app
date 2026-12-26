import { Database } from "bun:sqlite";
import { mkdirSync } from "node:fs";
import { join } from "node:path";
import { betterAuth } from "better-auth";
import { jwt } from "better-auth/plugins";
import { config } from "./config";
import { sendEmail } from "./email";

mkdirSync(config.dataDir, { recursive: true });
const database = new Database(join(config.dataDir, "auth.db"), { create: true });
database.exec("PRAGMA journal_mode = WAL; PRAGMA busy_timeout = 5000; PRAGMA foreign_keys = ON;");

export const auth = betterAuth({
  appName: config.name,
  baseURL: config.url,
  basePath: "/api/auth",
  secret: config.secret,
  trustedOrigins: [config.url],
  database,
  telemetry: { enabled: false },
  emailAndPassword: {
    enabled: true,
    minPasswordLength: 10,
    requireEmailVerification: config.emailReady,
    revokeSessionsOnPasswordReset: true,
    sendResetPassword: ({ user, url }) =>
      sendEmail({
        to: user.email,
        subject: "Reset your password",
        body: `Someone asked to reset the ${config.name} password for this address. If it wasn't you, ignore this email. The link works for 1 hour.`,
        link: url,
      }),
  },
  emailVerification: {
    sendOnSignUp: config.emailReady,
    sendOnSignIn: config.emailReady,
    autoSignInAfterVerification: true,
    sendVerificationEmail: ({ user, url }) =>
      sendEmail({
        to: user.email,
        subject: "Confirm your email",
        body: `Confirm this address to finish setting up ${config.name}.`,
        link: url,
      }),
  },
  socialProviders: config.google ? { google: config.google } : {},
  session: { expiresIn: 60 * 60 * 24 * 60, updateAge: 60 * 60 * 24 },
  rateLimit: {
    enabled: true,
    window: 60,
    max: 100,
    customRules: {
      "/sign-in/*": { window: 60, max: 10 },
      "/sign-up/*": { window: 60, max: 5 },
      "/request-password-reset": { window: 60, max: 3 },
    },
  },
  advanced: {
    useSecureCookies: config.url.startsWith("https://"),
    ipAddress: { ipAddressHeaders: ["x-forwarded-for"] },
  },
  plugins: [
    jwt({
      jwks: { keyPairConfig: { alg: "EdDSA", crv: "Ed25519" } },
      jwt: {
        issuer: config.url,
        audience: config.url,
        expirationTime: "15m",
        definePayload: () => ({}),
      },
    }),
  ],
});
