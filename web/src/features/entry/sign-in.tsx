import { useQuery } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { type FormEvent, type ReactNode, useState } from "react";
import { useAsk } from "../../app/params";
import { savedTheme, useTheme } from "../../app/session";
import {
  askReset,
  markSignedIn,
  resetPassword,
  signIn,
  signInWithGoogle,
  signUp,
} from "../../data/auth";
import { ApiError, forgetToken } from "../../data/client";
import type { AppInfo } from "../../data/gen/api";
import { explain } from "../../data/problems";
import { queryClient, read, useSave } from "../../data/queries";
import { phone } from "../../lib/phone";
import { t } from "../../strings.en";
import { Logo } from "../../ui/brand";
import { Button, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Banner, Page } from "../../ui/layout";

const shortest = 10;

function say(error: unknown): string {
  if (!(error instanceof ApiError)) return explain(error);
  if (error.status === 429) return t.entry.slowDown;
  if (error.code === "EMAIL_NOT_VERIFIED") return t.entry.unverified;
  if (error.code.startsWith("USER_ALREADY_EXISTS")) return t.entry.taken;
  if (error.code === "INVALID_TOKEN") return t.entry.resetBroken;
  if (error.status === 401) return t.entry.wrong;
  return error.message || t.problems.unknown;
}

function Gate({ title, children }: { title: string; children: ReactNode }) {
  useTheme(savedTheme());
  return (
    <div className="hz-shell bare">
      <Page
        title={title}
        sky="pitch"
        heading={
          <div className="hz-col items-center text-center gap-5 pt-12 pb-6">
            <Logo size={60} name="under" />
            <h1 className="hz-h type-title-xl max-w-[14ch]">{title}</h1>
          </div>
        }
      >
        {children}
      </Page>
    </div>
  );
}

function Agreement() {
  return (
    <p className="type-caption text-muted text-center m-0">
      {t.entry.agree}{" "}
      <Link to="/terms" className="hz-link">
        {t.entry.terms}
      </Link>{" "}
      {t.entry.and}{" "}
      <Link to="/privacy" className="hz-link">
        {t.entry.privacy}
      </Link>
    </p>
  );
}

export function useAppInfo() {
  return useQuery({ ...read<AppInfo>("/app", true), staleTime: Number.POSITIVE_INFINITY });
}

function useArrive() {
  const navigate = useNavigate();
  const next = useAsk("next");
  return async () => {
    forgetToken();
    await markSignedIn();
    queryClient.removeQueries({ queryKey: ["me"] });
    await navigate({ to: next.startsWith("/") && !next.startsWith("//") ? next : "/" });
  };
}

function Account({ fresh }: { fresh: boolean }) {
  const info = useAppInfo();
  const next = useAsk("next");
  const googleFailed = useAsk("problem") === "google";
  const arrive = useArrive();
  const [sentTo, setSentTo] = useState("");
  const { values, bind } = useForm({ email: "", password: "" });
  const enter = useSave(
    async () => {
      if (!fresh) return signIn(values.email, values.password);
      const { token } = await signUp(values.email, values.password);
      if (!token) setSentTo(values.email);
      return token;
    },
    { quiet: true, after: (out) => out && void arrive() },
  );
  const google = useSave(() => signInWithGoogle(next || "/"), { quiet: true });
  const submit = (event: FormEvent) => {
    event.preventDefault();
    enter.mutate();
  };
  if (sentTo)
    return (
      <Gate title={t.entry.checkMail}>
        <p className="text-center">{t.entry.verifyHelp(sentTo)}</p>
      </Gate>
    );
  const problem = enter.error ?? google.error;
  return (
    <Gate title={t.entry.welcome}>
      {(problem || googleFailed) && (
        <Banner tone="bad" icon="CircleAlert">
          {problem ? say(problem) : t.entry.googleFailed}
        </Banner>
      )}
      {info.data?.google && !phone && (
        <>
          <Button
            kind="primary"
            size="lg"
            full
            busy={google.isPending}
            onClick={() => google.mutate()}
          >
            {t.entry.google}
          </Button>
          <p className="type-callout text-muted text-center m-0">{t.entry.orEmail}</p>
        </>
      )}
      <form className="hz-col gap-4" onSubmit={submit}>
        <TextField
          label={t.entry.email}
          type="email"
          autoComplete="email"
          required
          {...bind("email")}
        />
        <TextField
          label={t.entry.password}
          type="password"
          autoComplete={fresh ? "new-password" : "current-password"}
          help={fresh ? t.entry.passwordHelp : undefined}
          minLength={fresh ? shortest : undefined}
          required
          {...bind("password")}
        />
        <Button
          type="submit"
          size="lg"
          full
          kind={info.data?.google && !phone ? "plain" : "primary"}
          busy={enter.isPending}
        >
          {fresh ? t.entry.signUp : t.entry.signIn}
        </Button>
      </form>
      <div className="hz-col items-center gap-0">
        {!fresh && (
          <Link to="/forgot" className="hz-link min-h-12 flex items-center">
            {t.entry.forgot}
          </Link>
        )}
        <span className="hz-row gap-2 min-h-12">
          {fresh ? t.entry.haveAccount : t.entry.newHere}
          <Link
            to={fresh ? "/sign-in" : "/sign-up"}
            search={next ? { next } : {}}
            className="hz-link"
          >
            {fresh ? t.entry.signIn : t.entry.signUp}
          </Link>
        </span>
        {phone?.canMove() && (
          <Button kind="quiet" onClick={() => phone?.move()}>
            {t.entry.changeServer}
          </Button>
        )}
      </div>
      {fresh && <Agreement />}
    </Gate>
  );
}

export const SignIn = () => <Account fresh={false} />;
export const SignUp = () => <Account fresh />;

export function Forgot() {
  const info = useAppInfo();
  const [email, setEmail] = useState("");
  const ask = useSave(() => askReset(email), { quiet: true });
  return (
    <Gate title={t.entry.resetTitle}>
      {ask.isSuccess ? (
        <p className="text-center">{t.entry.resetSent(email)}</p>
      ) : info.data && !info.data.email ? (
        <Banner icon="Info">{t.entry.noMail}</Banner>
      ) : (
        <form
          className="hz-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();
            ask.mutate();
          }}
        >
          {ask.error && (
            <Banner tone="bad" icon="CircleAlert">
              {say(ask.error)}
            </Banner>
          )}
          <TextField
            label={t.entry.email}
            type="email"
            required
            value={email}
            onChange={setEmail}
          />
          <Button type="submit" kind="primary" size="lg" full busy={ask.isPending}>
            {t.entry.resetSend}
          </Button>
        </form>
      )}
      <Link to="/sign-in" className="hz-link min-h-12 flex items-center justify-center">
        {t.entry.signIn}
      </Link>
    </Gate>
  );
}

export function Reset() {
  const token = useAsk("token");
  const [password, setPassword] = useState("");
  const save = useSave(() => resetPassword(token, password), { quiet: true });
  return (
    <Gate title={t.entry.resetNew}>
      {save.isSuccess || !token ? (
        <>
          <p className="text-center">{save.isSuccess ? t.entry.resetDone : t.entry.resetBroken}</p>
          <Link to="/sign-in" className="hz-link min-h-12 flex items-center justify-center">
            {t.entry.signIn}
          </Link>
        </>
      ) : (
        <form
          className="hz-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();
            save.mutate();
          }}
        >
          {save.error && (
            <Banner tone="bad" icon="CircleAlert">
              {say(save.error)}
            </Banner>
          )}
          <TextField
            label={t.entry.password}
            type="password"
            autoComplete="new-password"
            minLength={shortest}
            help={t.entry.passwordHelp}
            required
            value={password}
            onChange={setPassword}
          />
          <Button type="submit" kind="primary" size="lg" full busy={save.isPending}>
            {t.entry.resetSave}
          </Button>
        </form>
      )}
    </Gate>
  );
}
