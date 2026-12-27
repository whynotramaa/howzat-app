import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { type ReactNode, useState } from "react";
import { useAppInfo } from "../../app/info";
import { choosePlace, useMe } from "../../app/session";
import { signOut } from "../../data/auth";
import type { Academy } from "../../data/gen/db";
import type { Me, ProfileChange } from "../../data/gen/identity";
import { queryClient, read, refresh, send, useSave } from "../../data/queries";
import { clock } from "../../lib/format";
import { currencyChoices, currencyHere, zoneChoices, zoneHere } from "../../lib/zones";
import { t } from "../../strings.en";
import { autoCrest, Crest, initialsOf } from "../../ui/brand";
import { Button, Check, Chips, LinkButton, SelectField, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Icon, type IconName } from "../../ui/icon";
import { Banner, Fold, List, Row } from "../../ui/layout";
import { Way } from "../../ui/way";
import { CrestMaker } from "../academy/crest-maker";
import { TryDemo } from "../academy/demo";
import { ClaimForm, InviteCode, JoinForm } from "../entry/links";
import { CodeEntry } from "../entry/parts";
import { roles } from "./roles";

type Step =
  | "name"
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

export const pick = (values: string[], words: Record<string, string>) =>
  values.map((value) => ({ value, label: words[value] ?? value }));

const needsGuardian = (me: Me) => me.minor && me.consent !== "granted";

function firstStep(me: Me): Step {
  const { step } = me.onboarding as Draft;
  if (!me.person?.birth_date) return "name";
  if (needsGuardian(me) && (me.onboarded || me.read_only || step === "wait")) return "wait";
  return step && step in steps ? step : "side";
}

function pathOf(me: Me, step: Step): Step[] {
  if (step === "academy" || step === "batch") return ["name", "side", "academy", "batch"];
  if (step === "coach") return ["name", "side", "coach"];
  if (me.minor) return ["name", "side", "details", "guardian", "join"];
  return ["name", "side", "details", "join"];
}

const standsFor: Partial<Record<Step, Step>> = { wait: "guardian", claim: "join" };

function Choice({
  icon,
  title,
  help,
  onPick,
}: {
  icon: IconName;
  title: string;
  help: string;
  onPick: () => void;
}) {
  return (
    <button type="button" className="hz-choice" onClick={onPick}>
      <span className="hz-tile">
        <Icon name={icon} />
      </span>
      <span className="hz-grow">
        <span className="type-label block">{title}</span>
        <span className="type-callout text-muted block">{help}</span>
      </span>
      <span className="hz-faint">
        <Icon name="ChevronRight" />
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
    <Form busy={busy} onSave={() => void go("side", values)}>
      <TextField
        label={t.onboarding.name}
        help={t.onboarding.nameHelp}
        autoComplete="name"
        required
        maxLength={80}
        {...bind("name")}
      />
      <TextField
        label={t.onboarding.born}
        help={t.onboarding.bornHelp}
        type="date"
        autoComplete="bday"
        max={new Date().toISOString().slice(0, 10)}
        required
        {...bind("birth_date")}
      />
    </Form>
  );
}

function SideStep({ draft, go }: StepProps) {
  const info = useAppInfo();
  const open = info.data?.sports.filter((s) => s.enabled).map((s) => s.id) ?? [];
  const [chosen, setChosen] = useState(draft.sport);
  const sport = chosen ?? open[0] ?? "cricket";
  return (
    <>
      <div>
        <div className="hz-label mb-2">{t.onboarding.sport}</div>
        <Chips
          label={t.onboarding.sport}
          options={pick(open, t.sports)}
          value={sport}
          onChange={setChosen}
        />
      </div>
      <div className="hz-col gap-3">
        <div className="hz-label">{t.onboarding.side}</div>
        <Choice
          icon="Shield"
          title={t.onboarding.run}
          help={t.onboarding.runHelp}
          onPick={() => void go("academy", { sport })}
        />
        <Choice
          icon="Whistle"
          title={t.onboarding.coach}
          help={t.onboarding.coachHelp}
          onPick={() => void go("coach", { sport })}
        />
        <Choice
          icon="Jersey"
          title={t.onboarding.play}
          help={t.onboarding.playHelp}
          onPick={() => void go("details", { sport })}
        />
      </div>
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
    <Form
      busy={busy}
      disabled={!main}
      label={main ? label : t.onboarding.pickRole}
      onSave={() => onSave(main, extra)}
    >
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
    { after: () => void go(needsGuardian(me) ? "guardian" : "join") },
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
    <Form
      busy={busy || ask.isPending}
      label={t.onboarding.guardianSend}
      onSave={() => ask.mutate()}
    >
      <TextField label={t.onboarding.guardianName} required {...bind("guardian_name")} />
      <TextField
        label={t.onboarding.guardianEmail}
        type="email"
        help={t.onboarding.guardianEmailHelp}
        required
        {...bind("guardian_email")}
      />
    </Form>
  );
}

function WaitStep({ me, go }: StepProps) {
  const email = me.person?.guardian_email ?? "";
  if (me.consent === "granted")
    return (
      <>
        <Banner tone="good" icon="CircleCheck">
          {t.onboarding.waitYes(me.person?.guardian_name ?? "")}
        </Banner>
        <Button kind="primary" size="lg" full onClick={() => void go("join")}>
          {t.common.next}
        </Button>
      </>
    );
  return (
    <>
      {me.consent === "withdrawn" && (
        <Banner tone="warn" icon="CircleAlert">
          {t.onboarding.waitNo}
        </Banner>
      )}
      <CodeEntry
        email={email}
        check={async (code) => {
          await send("POST", "/me/consent/code", { code });
          await go("join");
        }}
        resend={async () => {
          await send("POST", "/me/consent");
          await refresh("/me");
        }}
        help={t.onboarding.waitElse}
      />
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
  const finish = () => void go("ready", { onboarded: true });
  return (
    <>
      <JoinForm onSent={finish} />
      <span className="hz-orline">{t.onboarding.orElse}</span>
      <Choice
        icon="Tag"
        title={t.entry.claimTitle}
        help={t.entry.claimHelp}
        onPick={() => void go("claim")}
      />
      <Choice
        icon="Trophy"
        title={t.onboarding.solo}
        help={t.onboarding.soloHelp}
        onPick={finish}
      />
    </>
  );
}

const ClaimStep = ({ go }: StepProps) => (
  <ClaimForm onDone={() => void go("ready", { onboarded: true })} />
);

const CoachStep = ({ draft, go }: StepProps) => (
  <>
    <InviteCode onDone={() => void go("ready", { onboarded: true })} />
    <span className="hz-orline">{t.onboarding.noInvite}</span>
    <Choice
      icon="Shield"
      title={t.onboarding.run}
      help={t.onboarding.runHelp}
      onPick={() => void go("academy")}
    />
    <TryDemo sport={draft.sport ?? "cricket"} />
  </>
);

function AcademyStep({ draft, go, busy }: StepProps) {
  const { values, set, bind } = useForm({
    name: "",
    city: "",
    currency: currencyHere(),
    timezone: zoneHere(),
    crest: autoCrest("Howzat"),
  });
  const save = useSave(
    () => send<Academy>("POST", "/academies", { ...values, sport: draft.sport ?? "cricket" }),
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
    <>
      <Form
        busy={busy || save.isPending}
        label={t.onboarding.createAcademy}
        onSave={() => save.mutate()}
      >
        <TextField
          label={t.onboarding.academyName}
          help={t.onboarding.academyNameHelp}
          required
          maxLength={60}
          value={values.name}
          onChange={rename}
        />
        <TextField label={t.onboarding.city} required maxLength={60} {...bind("city")} />
        <SelectField
          label={t.onboarding.timezone}
          help={t.onboarding.timezoneHelp(clock(new Date().toISOString(), values.timezone))}
          options={zoneChoices(values.timezone)}
          {...bind("timezone")}
        />
        <SelectField
          label={t.onboarding.currency}
          help={t.onboarding.currencyHelp}
          options={currencyChoices()}
          {...bind("currency")}
        />
        <Fold
          title={
            <span className="hz-row">
              <Crest name={values.name} crest={values.crest} size="md" />
              <span>
                <span className="type-label block">{t.crest.title}</span>
                <span className="type-callout text-muted block">{t.onboarding.crestHelp}</span>
              </span>
            </span>
          }
        >
          <CrestMaker name={values.name} {...bind("crest")} crest={values.crest} />
        </Fold>
      </Form>
      <span className="hz-orline">{t.onboarding.justLooking}</span>
      <TryDemo sport={draft.sport ?? "cricket"} />
    </>
  );
}

function BatchStep({ draft, go, busy }: StepProps) {
  const [name, setName] = useState("");
  const finish = () => void go("ready", { onboarded: true });
  const save = useSave(() => send("POST", `/academies/${draft.academy}/batches`, { name }), {
    after: finish,
  });
  return (
    <div className="hz-col gap-3">
      <Form
        busy={busy || save.isPending}
        label={t.onboarding.batchAdd}
        disabled={!name.trim()}
        onSave={() => save.mutate()}
      >
        <TextField
          label={t.onboarding.batchName}
          placeholder={t.onboarding.batchExample}
          required
          value={name}
          onChange={setName}
        />
      </Form>
      <Button kind="quiet" full onClick={finish}>
        {t.onboarding.batchLater}
      </Button>
    </div>
  );
}

const nextUp = [
  { to: "/academy/students", icon: "Users", ...t.onboarding.nextStudents },
  { to: "/academy/coaches", icon: "Whistle", ...t.onboarding.nextCoaches },
  { to: "/academy/timetable", icon: "Calendar", ...t.onboarding.nextTimetable },
] satisfies { to: string; icon: IconName; title: string; help: string }[];

const ReadyStep = () => (
  <>
    <List>
      {nextUp.map(({ to, icon, title, help }) => (
        <Row
          key={to}
          to={to}
          lead={
            <span className="hz-tile">
              <Icon name={icon} />
            </span>
          }
          title={title}
          sub={help}
        />
      ))}
    </List>
    <LinkButton to="/" kind="primary" size="lg" full>
      {t.onboarding.toToday}
    </LinkButton>
  </>
);

type Words = string | ((me: Me) => string);

const steps: Record<
  Step,
  { title: Words; help: Words; view: (props: StepProps) => ReactNode; from?: Step }
> = {
  name: { title: t.onboarding.nameTitle, help: t.onboarding.nameLead, view: NameStep },
  side: {
    title: (me) => t.onboarding.sideTitle(me.person?.name.split(" ")[0] ?? ""),
    help: t.onboarding.sideLead,
    view: SideStep,
    from: "name",
  },
  details: {
    title: t.onboarding.detailsTitle,
    help: t.onboarding.detailsLead,
    view: DetailsStep,
    from: "side",
  },
  guardian: {
    title: t.onboarding.guardianTitle,
    help: t.onboarding.guardianHelp,
    view: GuardianStep,
    from: "details",
  },
  wait: {
    title: t.onboarding.waitTitle,
    help: (me) =>
      t.onboarding.waitHelp(me.person?.guardian_name ?? "", me.person?.guardian_email ?? ""),
    view: WaitStep,
  },
  join: {
    title: t.onboarding.joinTitle,
    help: t.onboarding.joinLead,
    view: JoinStep,
    from: "details",
  },
  claim: {
    title: t.onboarding.claimTitle,
    help: t.onboarding.claimLead,
    view: ClaimStep,
    from: "join",
  },
  coach: {
    title: t.onboarding.coachTitle,
    help: t.onboarding.coachLead,
    view: CoachStep,
    from: "side",
  },
  academy: {
    title: t.onboarding.academyTitle,
    help: t.onboarding.academyLead,
    view: AcademyStep,
    from: "side",
  },
  batch: { title: t.onboarding.batchTitle, help: t.onboarding.batchLead, view: BatchStep },
  ready: { title: t.onboarding.readyTitle, help: t.onboarding.readyLead, view: ReadyStep },
};

const wording = (words: Words, me: Me) => (typeof words === "string" ? words : words(me));

export function Welcome() {
  const me = useMe();
  const draft = me.onboarding as Draft;
  const step = firstStep(me);
  const navigate = useNavigate();
  useQuery({ ...read<Me>("/me"), refetchInterval: step === "wait" ? 10_000 : false });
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
  const { title, help, view: View, from } = steps[step];
  const path = pathOf(me, step);
  const at = path.indexOf(standsFor[step] ?? step) + 1;
  return (
    <Way
      id={step}
      title={wording(title, me)}
      help={wording(help, me)}
      at={at || undefined}
      of={path.length}
      onBack={from && (() => void go(from))}
      end={
        step !== "ready" && (
          <Button
            size="sm"
            kind="quiet"
            onClick={() => void signOut().then(() => navigate({ to: "/start" }))}
          >
            {t.onboarding.signOut}
          </Button>
        )
      }
    >
      <View me={me} draft={draft} go={go} busy={save.isPending} />
    </Way>
  );
}
