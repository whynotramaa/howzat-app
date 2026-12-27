import { useQuery } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { type ReactNode, useEffect, useState } from "react";
import { useAsk } from "../../app/params";
import { savedTheme, useTheme } from "../../app/session";
import { confirmEmail, markSignedIn, sendCode, signInWithGoogle } from "../../data/auth";
import { ApiError, forgetToken } from "../../data/client";
import type { AppInfo } from "../../data/gen/api";
import { explain } from "../../data/problems";
import { queryClient, read, useSave } from "../../data/queries";
import { phone } from "../../lib/phone";
import { t } from "../../strings.en";
import { Button, CodeField } from "../../ui/controls";
import { Banner } from "../../ui/layout";

export const shortest = 10;
const resendAfter = 30;

const known: Record<string, string> = {
  INVALID_OTP: t.code.wrong,
  OTP_EXPIRED: t.code.expired,
  TOO_MANY_ATTEMPTS: t.code.tooMany,
  INVALID_EMAIL: t.entry.badEmail,
  INVALID_EMAIL_OR_PASSWORD: t.entry.wrong,
  PASSWORD_TOO_SHORT: t.entry.shortPassword,
  USER_ALREADY_EXISTS: t.entry.taken,
  USER_ALREADY_EXISTS_USE_ANOTHER_EMAIL: t.entry.taken,
};

export function say(error: unknown): string {
  if (!(error instanceof ApiError)) return explain(error);
  if (error.status === 429) return t.entry.slowDown;
  return known[error.code] ?? (error.message || t.problems.unknown);
}

export const unconfirmed = (error: unknown) =>
  error instanceof ApiError && error.code === "EMAIL_NOT_VERIFIED";

export const Trouble = ({ error }: { error: unknown }) =>
  error ? (
    <Banner tone="bad" icon="CircleAlert">
      {typeof error === "string" ? error : say(error)}
    </Banner>
  ) : null;

export function useAppInfo() {
  return useQuery({ ...read<AppInfo>("/app", true), staleTime: Number.POSITIVE_INFINITY });
}

export function useNext() {
  const next = useAsk("next");
  return next.startsWith("/") && !next.startsWith("//") ? next : "/";
}

export function useArrive() {
  const navigate = useNavigate();
  const next = useNext();
  return async () => {
    forgetToken();
    await markSignedIn();
    queryClient.removeQueries({ queryKey: ["me"] });
    await navigate({ to: next, replace: true });
  };
}

export function Outside({ children }: { children: ReactNode }) {
  useTheme(savedTheme());
  return <div className="hz-shell bare">{children}</div>;
}

export function Agreement() {
  return (
    <p className="type-caption text-muted m-0">
      {t.entry.agree}{" "}
      <Link to="/terms" className="hz-link">
        {t.entry.terms}
      </Link>{" "}
      {t.entry.and}{" "}
      <Link to="/privacy" className="hz-link">
        {t.entry.privacy}
      </Link>
      .
    </p>
  );
}

export function GoogleWay({ label }: { label: string }) {
  const info = useAppInfo();
  const next = useNext();
  const failed = useAsk("problem") === "google";
  const google = useSave(() => signInWithGoogle(next), { quiet: true });
  if (!info.data?.google || phone) return null;
  return (
    <>
      <Trouble error={google.error ?? (failed && t.entry.googleFailed)} />
      <Button size="lg" full busy={google.isPending} onClick={() => google.mutate()}>
        {label}
      </Button>
      <span className="hz-orline">{t.entry.orEmail}</span>
    </>
  );
}

export function CodeEntry({
  email,
  check,
  resend,
  help = t.code.spam,
}: {
  email: string;
  check: (code: string) => Promise<unknown>;
  resend: () => Promise<unknown>;
  help?: ReactNode;
}) {
  const [code, setCode] = useState("");
  const [wait, setWait] = useState(resendAfter);
  const checking = useSave(check, { quiet: true });
  const again = useSave(resend, {
    quiet: true,
    done: t.code.sentAgain(email),
    after: () => {
      setCode("");
      checking.reset();
      setWait(resendAfter);
    },
  });
  const waiting = wait > 0;
  useEffect(() => {
    if (!waiting) return;
    const timer = setInterval(() => setWait((left) => left - 1), 1000);
    return () => clearInterval(timer);
  }, [waiting]);
  const type = (next: string) => {
    setCode(next);
    checking.reset();
    if (next.length === 6) checking.mutate(next);
  };
  const problem = checking.error ?? again.error;
  return (
    <div className="hz-col gap-4">
      <CodeField label={t.code.label} digits bad={Boolean(problem)} value={code} onChange={type} />
      <Trouble error={problem} />
      <Button
        kind="primary"
        size="lg"
        full
        disabled={code.length < 6}
        busy={checking.isPending}
        onClick={() => checking.mutate(code)}
      >
        {t.code.check}
      </Button>
      <Button full disabled={waiting} busy={again.isPending} onClick={() => again.mutate()}>
        {waiting ? t.code.againIn(wait) : t.code.again}
      </Button>
      <p className="type-callout text-muted m-0">{help}</p>
    </div>
  );
}

export function ConfirmEmail({ email }: { email: string }) {
  const arrive = useArrive();
  return (
    <CodeEntry
      email={email}
      check={async (code) => {
        await confirmEmail(email, code);
        await arrive();
      }}
      resend={() => sendCode(email)}
    />
  );
}
