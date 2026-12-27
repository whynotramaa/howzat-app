import { Database } from "bun:sqlite";
import { mkdirSync } from "node:fs";
import { join } from "node:path";
import { betterAuth } from "better-auth";
import { emailOTP, jwt } from "better-auth/plugins";
import { config } from "./config";
import { sendEmail } from "./email";

const codeMinutes = 10;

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
    onExistingUserSignUp: ({ user }) =>
      sendEmail({
        to: user.email,
        subject: `You already have a ${config.name} account`,
        body: "Someone tried to create an account with this address. If it was you, open the app and choose Sign in. If you've forgotten your password, you can set a new one there.",
      }),
  },
  emailVerification: {
    sendOnSignUp: false,
    sendOnSignIn: false,
    autoSignInAfterVerification: true,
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
    },
  },
  advanced: {
    useSecureCookies: config.url.startsWith("https://"),
    ipAddress: { ipAddressHeaders: ["x-forwarded-for"] },
  },
  plugins: [
    emailOTP({
      disableSignUp: true,
      sendVerificationOnSignUp: config.emailReady,
      expiresIn: codeMinutes * 60,
      allowedAttempts: 5,
      storeOTP: "hashed",
      rateLimit: { window: 60, max: 6 },
      sendVerificationOTP: ({ email, otp, type }) =>
        sendEmail({
          to: email,
          subject: `${otp} is your ${config.name} code`,
          body: `${type === "forget-password" ? "Type this code in the app to set a new password." : "Type this code in the app to confirm your email."} It works for ${codeMinutes} minutes. If you didn't ask for it, ignore this email.`,
          code: otp,
        }),
    }),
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
