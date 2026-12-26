import { useNavigate } from "@tanstack/react-router";
import { type ReactNode, useState } from "react";
import { choosePlace, useMe } from "../../app/session";
import { signOut } from "../../data/auth";
import type { Academy } from "../../data/gen/db";
import type { Me, ProfileChange } from "../../data/gen/identity";
import { queryClient, send, useSave } from "../../data/queries";
import { t } from "../../strings.en";
import { autoCrest, initialsOf } from "../../ui/brand";
import { Button, Check, Chips, LinkButton, SelectField, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Icon, type IconName } from "../../ui/icon";
import { Banner, Page } from "../../ui/layout";
import { CrestMaker } from "../academy/crest-maker";
import { TryDemo } from "../academy/demo";
import { ClaimForm, JoinForm } from "../entry/links";
import { useAppInfo } from "../entry/sign-in";
import { roles } from "./roles";

type Step =
  | "name"
  | "sport"
  | "side"
  | "details"
  | "guardian"
  | "wait"
  | "join"
  | "claim"
  | "coach"
  | "academy"
  | "batch"
  | "ready";

type Draft = { step?: Step; sport?: string; academy?: string };

const sportIcons: Record<string, IconName> = {
  cricket: "Ball",
  football: "Football",
  basketball: "Basketball",
  volleyball: "Volleyball",
};

const currencies = ["INR", "USD", "GBP", "EUR", "AED", "AUD", "ZAR", "LKR", "BDT", "PKR", "NPR"];

export const pick = (values: string[], words: Record<string, string>) =>
  values.map((value) => ({ value, label: words[value] ?? value }));

function firstStep(me: Me): Step {
  const { step } = me.onboarding as Draft;
  if (!me.person?.birth_date) return "name";
  if (me.minor && me.consent !== "granted" && (me.onboarded || me.read_only || step === "wait"))
    return "wait";
  return step ?? "sport";
}

const progress: Partial<Record<Step, number>> = {
  name: 1,
  sport: 2,
  side: 3,
  details: 4,
  coach: 4,
  guardian: 5,
  academy: 5,
  join: 6,
  batch: 6,
};

function Dots({ step }: { step: Step }) {
  const at = progress[step];
  if (!at) return null;
  return (
    <div className="hz-steps" aria-hidden="true">
      {[1, 2, 3, 4, 5, 6].map((i) => (
        <i key={i} className={i <= at ? "on" : ""} />
      ))}
    </div>
  );
}

function Choice({
  icon,
  title,
  help,
  disabled,
  onPick,
}: {
  icon: IconName;
  title: string;
  help?: string;
  disabled?: boolean;
  onPick: () => void;
}) {
  return (
    <button type="button" className="hz-choice" disabled={disabled} onClick={onPick}>
      <Icon name={icon} />
      <span className="hz-grow">
        <span className="type-label block">{title}</span>
        {help && <span className="type-callout text-muted block">{help}</span>}
      </span>
    </button>
  );
}

function Form({
  children,
  busy,
  onSave,
  label = t.common.next,
  disabled,
}: {
  children: ReactNode;
  busy: boolean;
  disabled?: boolean;
  label?: string;
  onSave: () => void;
}) {
  return (
    <form
      className="hz-col gap-5"
      onSubmit={(event) => {
        event.preventDefault();
        onSave();
      }}
    >
      {children}
      <Button type="submit" kind="primary" size="lg" full busy={busy} disabled={disabled}>
        {label}
      </Button>
    </form>
  );
}

type StepProps = {
  me: Me;
  draft: Draft;
  go: (step: Step, change?: ProfileChange & Draft) => Promise<void>;
  busy: boolean;
};

function NameStep({ me, go, busy }: StepProps) {
  const { values, bind } = useForm({
    name: me.person?.name ?? "",
    birth_date: me.person?.birth_date ?? "",
  });
  return (
    <Form busy={busy} onSave={() => void go("sport", values)}>
      <TextField
        label={t.onboarding.name}
        autoComplete="name"
        required
        maxLength={80}
        {...bind("name")}
      />
      <TextField
        label={t.onboarding.born}
        help={t.onboarding.bornHelp}
        type="date"
        required
        {...bind("birth_date")}
      />
    </Form>
  );
}

function SportStep({ go }: StepProps) {
  const info = useAppInfo();
  return (
    <>
      {info.data?.sports.map(({ id, enabled }) => (
        <Choice
          key={id}
          icon={sportIcons[id] ?? "Ball"}
          title={t.sports[id] ?? id}
          help={enabled ? undefined : t.onboarding.soon}
          disabled={!enabled}
          onPick={() => void go("side", { sport: id })}
        />
      ))}
    </>
  );
}

function SideStep({ go }: StepProps) {
  return (
    <>
      <Choice
        icon="Jersey"
        title={t.onboarding.play}
        help={t.onboarding.playHelp}
        onPick={() => void go("details")}
      />
      <Choice
        icon="Whistle"
        title={t.onboarding.coach}
        help={t.onboarding.coachHelp}
        onPick={() => void go("coach")}
      />
    </>
  );
}

export function PlayerDetails({
  sport,
  role,
  attributes,
  busy,
  label,
  onSave,
}: {
  sport: string;
  role: string;
  attributes: Record<string, string>;
  busy: boolean;
  label?: string;
  onSave: (role: string, attributes: Record<string, string>) => void;
}) {
  const [main, setMain] = useState(role);
  const [extra, setExtra] = useState(attributes);
  const put = (key: string) => (value: string) => setExtra({ ...extra, [key]: value });
  const hands = [
    { value: "right", label: t.onboarding.right },
    { value: "left", label: t.onboarding.left },
  ];
  const choices = pick(roles[sport] ?? [], t.roles);
  const field = (title: string, control: ReactNode) => (
    <div>
      <div className="hz-label mb-2">{title}</div>
      {control}
    </div>
  );
  return (
    <Form busy={busy} disabled={!main} label={label} onSave={() => onSave(main, extra)}>
      {field(
        t.onboarding.role,
        <Chips label={t.onboarding.role} options={choices} value={main} onChange={setMain} />,
      )}
      {sport === "cricket" && (
        <>
          {field(
            t.onboarding.batting,
            <Chips
              label={t.onboarding.batting}
              options={hands}
              value={extra.batting}
              onChange={put("batting")}
            />,
          )}
          {field(
            t.onboarding.bowling,
            <Chips
              label={t.onboarding.bowling}
              options={[
                { value: "pace", label: t.onboarding.pace },
                { value: "spin", label: t.onboarding.spin },
                { value: "none", label: t.onboarding.noBowling },
              ]}
              value={extra.bowling}
              onChange={put("bowling")}
            />,
          )}
          <Check
            label={t.onboarding.keeps}
            checked={extra.keeps === "yes"}
            onChange={(on) => put("keeps")(on ? "yes" : "no")}
          />
        </>
      )}
      {sport === "football" && (
        <>
          {field(
            t.onboarding.foot,
            <Chips
              label={t.onboarding.foot}
              options={[...hands, { value: "both", label: t.onboarding.both }]}
              value={extra.foot}
              onChange={put("foot")}
            />,
          )}
          {field(
            t.onboarding.second,
            <Chips
              label={t.onboarding.second}
              options={choices.filter((c) => c.value !== main)}
              value={extra.second}
              onChange={put("second")}
            />,
          )}
        </>
      )}
    </Form>
  );
}

function DetailsStep({ me, draft, go, busy }: StepProps) {
  const sport = draft.sport ?? "cricket";
  const saved = me.sports.find((s) => s.sport === sport);
  const save = useSave(
    (input: { role: string; attributes: Record<string, string> }) =>
      send("PUT", `/me/sports/${sport}`, input),
    { after: () => void go(me.minor && me.consent !== "granted" ? "guardian" : "join") },
  );
  return (
    <PlayerDetails
      sport={sport}
      role={saved?.role ?? ""}
      attributes={(saved?.attributes ?? {}) as Record<string, string>}
      busy={busy || save.isPending}
      onSave={(role, attributes) => save.mutate({ role, attributes })}
    />
  );
}

function GuardianStep({ me, go, busy }: StepProps) {
  const { values, bind } = useForm({
    guardian_name: me.person?.guardian_name ?? "",
    guardian_email: me.person?.guardian_email ?? "",
  });
  const ask = useSave(async () => {
    await send("PATCH", "/me", values);
    await send("POST", "/me/consent");
    await go("wait");
  });
  return (
    <Form busy={busy || ask.isPending} onSave={() => ask.mutate()}>
      <p className="m-0">{t.onboarding.guardianHelp}</p>
      <TextField label={t.onboarding.guardianName} required {...bind("guardian_name")} />
      <TextField
        label={t.onboarding.guardianEmail}
        type="email"
        required
        {...bind("guardian_email")}
      />
    </Form>
  );
}

function WaitStep({ me, go }: StepProps) {
  const resend = useSave(() => send("POST", "/me/consent"), {
    done: t.onboarding.resent,
    refresh: ["/me"],
  });
  const check = useSave(async () => undefined, { refresh: ["/me"] });
  if (me.consent === "granted")
    return (
      <Button kind="primary" size="lg" full onClick={() => void go("join")}>
        {t.common.next}
      </Button>
    );
  return (
    <>
      <p className="type-body-lg m-0">{t.onboarding.waitHelp(me.person?.guardian_email ?? "")}</p>
      {me.consent === "withdrawn" && (
        <Banner tone="warn" icon="CircleAlert">
          {t.onboarding.waitNo}
        </Banner>
      )}
      <Button kind="primary" size="lg" full icon="RefreshCw" onClick={() => check.mutate()}>
        {t.onboarding.check}
      </Button>
      <Button size="lg" full icon="Send" busy={resend.isPending} onClick={() => resend.mutate()}>
        {t.onboarding.resend}
      </Button>
      <Button kind="quiet" full onClick={() => void go("guardian")}>
        {t.onboarding.fixGuardian}
      </Button>
      <Button kind="quiet" full onClick={() => void go("claim")}>
        {t.entry.claimTitle}
      </Button>
    </>
  );
}

function JoinStep({ go }: StepProps) {
  const [joining, setJoining] = useState(false);
  const finish = () => void go("ready", { onboarded: true });
  if (joining) return <JoinForm onSent={finish} />;
  return (
    <>
      <Choice
        icon="Qr"
        title={t.entry.joinTitle}
        help={t.entry.joinHelp}
        onPick={() => setJoining(true)}
      />
      <Choice
        icon="Tag"
        title={t.entry.claimTitle}
        help={t.entry.claimHelp}
        onPick={() => void go("claim")}
      />
      <Choice icon="Trophy" title={t.onboarding.solo} onPick={finish} />
    </>
  );
}

const ClaimStep = ({ go }: StepProps) => (
  <ClaimForm onDone={() => void go("ready", { onboarded: true })} />
);

function CoachStep({ draft, go }: StepProps) {
  return (
    <>
      <Choice
        icon="Shield"
        title={t.onboarding.createAcademy}
        help={t.onboarding.createHelp}
        onPick={() => void go("academy")}
      />
      <TryDemo sport={draft.sport ?? "cricket"} />
      <div className="hz-choice">
        <Icon name="Mail" />
        <span className="hz-grow">
          <span className="type-label block">{t.onboarding.joinCoach}</span>
          <span className="type-callout text-muted block">{t.onboarding.joinCoachHelp}</span>
        </span>
      </div>
    </>
  );
}

function AcademyStep({ draft, go, busy }: StepProps) {
  const { values, set, bind } = useForm({
    name: "",
    city: "",
    currency: "INR",
    crest: autoCrest("Howzat"),
  });
  const save = useSave(
    () =>
      send<Academy>("POST", "/academies", {
        ...values,
        sport: draft.sport ?? "cricket",
        timezone: Intl.DateTimeFormat().resolvedOptions().timeZone,
      }),
    {
      after: (academy) => {
        choosePlace(`${academy.id}/head`);
        void go("batch", { academy: academy.id });
      },
    },
  );
  const rename = (name: string) =>
    set({
      name,
      crest: { ...values.crest, text: values.crest.motif === "none" ? initialsOf(name) : "" },
    });
  return (
    <Form busy={busy || save.isPending} onSave={() => save.mutate()}>
      <TextField
        label={t.onboarding.academyName}
        required
        maxLength={60}
        value={values.name}
        onChange={rename}
      />
      <TextField label={t.onboarding.city} {...bind("city")} />
      <SelectField
        label={t.onboarding.currency}
        options={currencies.map((value) => ({ value, label: value }))}
        {...bind("currency")}
      />
      <CrestMaker name={values.name} {...bind("crest")} crest={values.crest} />
    </Form>
  );
}

function BatchStep({ draft, go, busy }: StepProps) {
  const [name, setName] = useState("");
  const finish = () => void go("ready", { onboarded: true });
  const save = useSave(() => send("POST", `/academies/${draft.academy}/batches`, { name }), {
    after: finish,
  });
  return (
    <Form busy={busy || save.isPending} onSave={() => save.mutate()}>
      <TextField
        label={t.onboarding.batchName}
        placeholder={t.onboarding.batchExample}
        required
        value={name}
        onChange={setName}
      />
      <Button kind="quiet" onClick={finish}>
        {t.common.skip}
      </Button>
    </Form>
  );
}

function ReadyStep({ draft }: StepProps) {
  return (
    <>
      {draft.academy && (
        <>
          <LinkButton to="/academy/coaches" size="lg" full icon="UserPlus">
            {t.onboarding.inviteCoaches}
          </LinkButton>
          <LinkButton to="/academy/students" size="lg" full icon="Users">
            {t.onboarding.addStudents}
          </LinkButton>
        </>
      )}
      <LinkButton to="/" kind="primary" size="lg" full>
        {t.onboarding.toToday}
      </LinkButton>
    </>
  );
}

const steps: Record<Step, { title: string; view: (props: StepProps) => ReactNode; from?: Step }> = {
  name: { title: t.onboarding.nameTitle, view: NameStep },
  sport: { title: t.onboarding.sportTitle, view: SportStep, from: "name" },
  side: { title: t.onboarding.sideTitle, view: SideStep, from: "sport" },
  details: { title: t.onboarding.detailsTitle, view: DetailsStep, from: "side" },
  guardian: { title: t.onboarding.guardianTitle, view: GuardianStep, from: "details" },
  wait: { title: t.onboarding.waitTitle, view: WaitStep },
  join: { title: t.onboarding.joinTitle, view: JoinStep, from: "details" },
  claim: { title: t.entry.claimTitle, view: ClaimStep, from: "join" },
  coach: { title: t.onboarding.coachTitle, view: CoachStep, from: "side" },
  academy: { title: t.onboarding.academyTitle, view: AcademyStep, from: "coach" },
  batch: { title: t.onboarding.batchTitle, view: BatchStep },
  ready: { title: t.onboarding.readyTitle, view: ReadyStep },
};

export function Welcome() {
  const me = useMe();
  const draft = me.onboarding as Draft;
  const step = firstStep(me);
  const navigate = useNavigate();
  const save = useSave((change: ProfileChange) => send<Me>("PATCH", "/me", change));
  const go = async (next: Step, change: ProfileChange & Draft = {}) => {
    const { step: _, sport, academy, ...profile } = change;
    const onboarding = {
      ...draft,
      ...(sport && { sport }),
      ...(academy && { academy }),
      step: next,
    };
    queryClient.setQueryData(["me"], await save.mutateAsync({ ...profile, onboarding }));
    if (next === "ready" && !onboarding.academy) await navigate({ to: "/" });
  };
  const { title, view: View, from } = steps[step];
  return (
    <Page
      title={title}
      sky="ocean"
      heading={
        <div className="hz-col gap-5 mb-6">
          <div className="hz-row hz-between min-h-12">
            {from ? (
              <Button size="sm" icon="ChevronLeft" onClick={() => void go(from)}>
                {t.common.back}
              </Button>
            ) : (
              <span />
            )}
            <Button
              size="sm"
              kind="quiet"
              onClick={() => void signOut().then(() => navigate({ to: "/sign-in" }))}
            >
              {t.onboarding.signOut}
            </Button>
          </div>
          <Dots step={step} />
          <h1 className="hz-h type-title-xl">{title}</h1>
        </div>
      }
    >
      <View key={step} me={me} draft={draft} go={go} busy={save.isPending} />
    </Page>
  );
}
