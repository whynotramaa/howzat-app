import { Link, useLocation, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useAsk } from "../../app/params";
import { sendCode, signIn } from "../../data/auth";
import { useSave } from "../../data/queries";
import { t } from "../../strings.en";
import { Logo } from "../../ui/brand";
import { Button, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Way } from "../../ui/way";
import { ConfirmEmail, GoogleWay, Outside, Trouble, unconfirmed, useArrive } from "./parts";

export function SignIn() {
  const navigate = useNavigate();
  const next = useAsk("next");
  const search = next ? { next } : {};
  const arrive = useArrive();
  const [confirming, setConfirming] = useState(false);
  const { values, bind } = useForm({ email: useLocation().state.email ?? "", password: "" });
  const enter = useSave(
    async () => {
      try {
        await signIn(values.email, values.password);
      } catch (error) {
        if (!unconfirmed(error)) throw error;
        await sendCode(values.email);
        setConfirming(true);
        return;
      }
      await arrive();
    },
    { quiet: true },
  );
  if (confirming)
    return (
      <Outside>
        <Way
          id="confirm"
          title={t.entry.confirmTitle}
          help={t.entry.confirmFirst(values.email)}
          onBack={() => setConfirming(false)}
        >
          <ConfirmEmail email={values.email} onConfirmed={() => arrive()} />
        </Way>
      </Outside>
    );
  return (
    <Outside>
      <Way
        id="sign-in"
        title={t.entry.backTitle}
        help={t.entry.backHelp}
        onBack={() => void navigate({ to: "/start", search })}
        lead={
          <div className="mb-5">
            <Logo named />
          </div>
        }
      >
        <GoogleWay label={t.entry.googleIn} />
        <form
          className="hz-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();
            enter.mutate();
          }}
        >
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
            autoComplete="current-password"
            required
            {...bind("password")}
          />
          <Trouble error={enter.error} />
          <Button type="submit" kind="primary" size="lg" full busy={enter.isPending}>
            {t.entry.signIn}
          </Button>
        </form>
        <div className="hz-row hz-between hz-wrap gap-x-4 gap-y-0">
          <Link to="/forgot" className="hz-link min-h-12 flex items-center">
            {t.entry.forgot}
          </Link>
          <Link to="/sign-up" search={search} className="hz-link min-h-12 flex items-center">
            {t.entry.newHere}
          </Link>
        </div>
      </Way>
    </Outside>
  );
}
