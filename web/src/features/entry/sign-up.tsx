import { Link, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useAppInfo } from "../../app/info";
import { useAsk } from "../../app/params";
import { signUp } from "../../data/auth";
import { ApiError } from "../../data/client";
import { useSave } from "../../data/queries";
import { t } from "../../strings.en";
import { Button, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Confirm } from "../../ui/overlay";
import { Way } from "../../ui/way";
import { Agreement, ConfirmEmail, GoogleWay, Outside, shortest, Trouble, useArrive } from "./parts";

const alreadyThere = (error: unknown) =>
  error instanceof ApiError && error.code.startsWith("USER_ALREADY_EXISTS");

export function SignUp() {
  const navigate = useNavigate();
  const info = useAppInfo();
  const next = useAsk("next");
  const search = next ? { next } : {};
  const arrive = useArrive();
  const [confirming, setConfirming] = useState(false);
  const [found, setFound] = useState(false);
  const { values, set, bind } = useForm({ email: "", password: "" });
  const make = useSave(
    async () => {
      try {
        const { token } = await signUp(values.email, values.password);
        if (token) await arrive();
        else setConfirming(true);
      } catch (error) {
        if (!alreadyThere(error)) throw error;
        setFound(true);
      }
    },
    { quiet: true },
  );
  const known = (
    <Confirm
      open={found}
      onClose={() => {
        setFound(false);
        setConfirming(false);
        set({ email: "", password: "" });
      }}
      title={t.entry.knownTitle}
      yes={t.entry.knownGo}
      no={t.entry.knownAnother}
      onYes={() => void navigate({ to: "/sign-in", search, state: { email: values.email } })}
    >
      {t.entry.knownHelp(values.email)}
    </Confirm>
  );
  const steps = info.data?.email ? { of: 2 } : {};
  if (confirming)
    return (
      <Outside>
        <Way
          id="confirm"
          at={2}
          {...steps}
          title={t.entry.confirmTitle}
          help={t.entry.confirmHelp(values.email)}
          onBack={() => setConfirming(false)}
        >
          <ConfirmEmail
            email={values.email}
            onConfirmed={(isNew) => (isNew ? arrive() : setFound(true))}
          />
          <Link to="/sign-in" search={search} className="hz-link min-h-12 flex items-center">
            {t.entry.maybeAccount}
          </Link>
        </Way>
        {known}
      </Outside>
    );
  return (
    <Outside>
      <Way
        id="account"
        at={1}
        {...steps}
        title={t.entry.newTitle}
        help={info.data?.email ? t.entry.newHelp : t.entry.newHelpNoMail}
        onBack={() => void navigate({ to: "/start", search })}
      >
        <GoogleWay label={t.entry.googleUp} />
        <form
          className="hz-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();
            make.mutate();
          }}
        >
          <TextField
            label={t.entry.email}
            help={info.data?.email ? t.entry.emailHelp : undefined}
            type="email"
            autoComplete="email"
            required
            {...bind("email")}
          />
          <TextField
            label={t.entry.newPassword}
            type="password"
            autoComplete="new-password"
            help={
              values.password.length >= shortest
                ? t.entry.passwordGood
                : t.entry.passwordLeft(shortest - values.password.length)
            }
            minLength={shortest}
            required
            {...bind("password")}
          />
          <Trouble error={make.error} />
          <Button type="submit" kind="primary" size="lg" full busy={make.isPending}>
            {info.data?.email ? t.entry.sendCode : t.entry.signUp}
          </Button>
          <Agreement />
        </form>
        <Link to="/sign-in" search={search} className="hz-link min-h-12 flex items-center">
          {t.entry.haveAccount}
        </Link>
      </Way>
      {known}
    </Outside>
  );
}
