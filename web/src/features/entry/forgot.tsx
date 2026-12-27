import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useAppInfo } from "../../app/info";
import { askReset, checkReset, resetPassword, signIn } from "../../data/auth";
import { useSave } from "../../data/queries";
import { t } from "../../strings.en";
import { Button, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Banner } from "../../ui/layout";
import { Way } from "../../ui/way";
import { CodeEntry, Outside, shortest, Trouble, useArrive } from "./parts";

type Stage = "email" | "code" | "password";

const order: Stage[] = ["email", "code", "password"];

export function Forgot() {
  const navigate = useNavigate();
  const info = useAppInfo();
  const arrive = useArrive();
  const [stage, setStage] = useState<Stage>("email");
  const { values, set, bind } = useForm({ email: "", code: "", password: "" });
  const ask = useSave(() => askReset(values.email), {
    quiet: true,
    after: () => setStage("code"),
  });
  const save = useSave(
    async () => {
      await resetPassword(values.email, values.code, values.password);
      await signIn(values.email, values.password);
      await arrive();
    },
    { quiet: true },
  );
  const views = {
    email: (
      <form
        className="hz-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          ask.mutate();
        }}
      >
        <TextField
          label={t.entry.email}
          type="email"
          autoComplete="email"
          required
          {...bind("email")}
        />
        <Trouble error={ask.error} />
        <Button type="submit" kind="primary" size="lg" full busy={ask.isPending}>
          {t.entry.sendCode}
        </Button>
      </form>
    ),
    code: (
      <CodeEntry
        email={values.email}
        check={async (code) => {
          await checkReset(values.email, code);
          set({ code });
          setStage("password");
        }}
        resend={() => askReset(values.email)}
        help={t.entry.resetNoCode}
      />
    ),
    password: (
      <form
        className="hz-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          save.mutate();
        }}
      >
        <TextField
          label={t.entry.newPassword}
          type="password"
          autoComplete="new-password"
          minLength={shortest}
          help={t.entry.passwordHelp}
          required
          {...bind("password")}
        />
        <Trouble error={save.error} />
        <Button type="submit" kind="primary" size="lg" full busy={save.isPending}>
          {t.entry.resetSave}
        </Button>
      </form>
    ),
  };
  const words = {
    email: [t.entry.resetTitle, t.entry.resetHelp],
    code: [t.entry.confirmTitle, t.entry.resetSent(values.email)],
    password: [t.entry.resetNew, t.entry.resetNewHelp],
  } satisfies Record<Stage, [string, string]>;
  const [title, help] = words[stage];
  const at = order.indexOf(stage);
  const before = order[at - 1];
  return (
    <Outside>
      <Way
        id={stage}
        at={at + 1}
        of={order.length}
        title={title}
        help={help}
        onBack={() => (before ? setStage(before) : void navigate({ to: "/sign-in" }))}
      >
        {info.data && !info.data.email ? (
          <Banner icon="Info">{t.entry.noMail}</Banner>
        ) : (
          views[stage]
        )}
      </Way>
    </Outside>
  );
}
