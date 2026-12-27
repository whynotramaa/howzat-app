import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { choosePlace, placesOf, useMe, usePlace } from "../../app/session";
import { signOut } from "../../data/auth";
import { download } from "../../data/client";
import type { Settings as Alerts } from "../../data/gen/inbox";
import { sync } from "../../data/outbox";
import { queryClient, read, send, useSave } from "../../data/queries";
import { useStore } from "../../lib/store";
import { t } from "../../strings.en";
import { Avatar, Crest, Logo } from "../../ui/brand";
import { Button, HoldButton, Segmented, Switch, TextArea, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Icon } from "../../ui/icon";
import { Banner, List, Loaded, Page, Row, Section } from "../../ui/layout";
import { Confirm, Sheet } from "../../ui/overlay";
import { ClaimForm } from "../entry/links";
import { PlayerDetails } from "../onboarding/welcome";
import { PushSwitch } from "./push";
import { SyncBadge } from "./sync";

function Places() {
  const me = useMe();
  const here = usePlace();
  const sides = { player: t.nav.asPlayer, coach: t.nav.asCoach, head: t.nav.asHead };
  const places = placesOf(me);
  if (places.length < 2) return null;
  return (
    <Section title={t.nav.switch}>
      <List>
        {places.map((place) => (
          <Row
            key={place.key}
            lead={<Crest name={place.academy?.name ?? t.common.app} crest={place.academy?.crest} />}
            title={place.academy?.name}
            sub={sides[place.side]}
            pressed={place.key === here.key}
            onPick={() => choosePlace(place.key)}
            end={place.key === here.key && <Icon name="Check" />}
          />
        ))}
      </List>
    </Section>
  );
}

function SignOut() {
  const navigate = useNavigate();
  const { waiting, stuck } = useStore(sync);
  const unsent = waiting + stuck;
  const [asking, setAsking] = useState(false);
  const leave = useSave(async () => {
    await signOut();
    choosePlace("");
    await navigate({ to: "/sign-in" });
  });
  return (
    <>
      <Button
        full
        icon="LogOut"
        busy={leave.isPending}
        onClick={() => (unsent > 0 ? setAsking(true) : leave.mutate())}
      >
        {t.settings.signOut}
      </Button>
      <Confirm
        open={asking}
        onClose={() => setAsking(false)}
        title={t.settings.unsyncedTitle(unsent)}
        yes={t.settings.signOutAnyway}
        danger
        busy={leave.isPending}
        onYes={() => leave.mutate()}
      >
        {t.settings.unsyncedHelp}
      </Confirm>
    </>
  );
}

export function Settings() {
  const me = useMe();
  const theme = useSave((value: string) => send("PATCH", "/me", { theme: value }), {
    refresh: ["/me"],
  });
  const pickTheme = (value: string) => {
    queryClient.setQueryData(["me"], { ...me, theme: value });
    theme.mutate(value);
  };
  return (
    <Page title={t.nav.settings} back="/">
      <List>
        <Row
          lead={<Avatar id={me.person?.id ?? me.user_id} />}
          title={me.person?.name}
          sub={t.settings.profile}
          to="/settings/profile"
        />
      </List>
      <Places />
      <Section title={t.settings.look}>
        <Segmented
          label={t.settings.look}
          value={me.theme}
          onChange={pickTheme}
          options={[
            { value: "", label: t.settings.auto },
            { value: "light", label: t.settings.light },
            { value: "dark", label: t.settings.dark },
          ]}
        />
      </Section>
      <List>
        <Row
          lead={<Icon name="AlarmClock" />}
          title={t.settings.notifications}
          to="/settings/notifications"
        />
        <Row
          lead={<Icon name="CloudUpload" />}
          title={t.settings.sync}
          end={<SyncBadge />}
          to="/settings/sync"
        />
        <Row lead={<Icon name="Lock" />} title={t.settings.data} to="/settings/data" />
        <Row lead={<Icon name="MessageSquare" />} title={t.settings.report} to="/settings/report" />
        <Row lead={<Icon name="Info" />} title={t.settings.about} to="/settings/about" />
        {me.admin && (
          <Row lead={<Icon name="ShieldCheck" />} title={t.settings.admin} to="/admin" />
        )}
      </List>
      <SignOut />
    </Page>
  );
}

export function Profile() {
  const me = useMe();
  const { values, bind } = useForm({
    name: me.person?.name ?? "",
    birth_date: me.person?.birth_date ?? "",
    guardian_name: me.person?.guardian_name ?? "",
    guardian_email: me.person?.guardian_email ?? "",
  });
  const [claiming, setClaiming] = useState(false);
  const [sport, setSport] = useState<(typeof me.sports)[number]>();
  const save = useSave(() => send("PATCH", "/me", values), {
    refresh: ["/me"],
    done: t.common.saved,
  });
  const saveSport = useSave(
    (input: { role: string; attributes: Record<string, string> }) =>
      send("PUT", `/me/sports/${sport?.sport}`, input),
    { refresh: ["/me"], done: t.common.saved, after: () => setSport(undefined) },
  );
  return (
    <Page title={t.settings.profile} back="/settings">
      <form
        className="hz-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          save.mutate();
        }}
      >
        <TextField label={t.onboarding.name} required maxLength={80} {...bind("name")} />
        <TextField
          label={t.onboarding.born}
          type="date"
          help={t.onboarding.bornHelp}
          {...bind("birth_date")}
        />
        {me.minor && (
          <>
            <TextField label={t.onboarding.guardianName} {...bind("guardian_name")} />
            <TextField
              label={t.onboarding.guardianEmail}
              type="email"
              {...bind("guardian_email")}
            />
          </>
        )}
        <Button type="submit" kind="primary" full busy={save.isPending}>
          {t.common.save}
        </Button>
      </form>
      {me.sports.length > 0 && (
        <Section title={t.settings.sports}>
          <List>
            {me.sports.map((s) => (
              <Row
                key={s.sport}
                title={t.sports[s.sport]}
                sub={t.roles[s.role] ?? t.common.notSet}
                end={<Icon name="Pencil" />}
                onPick={() => setSport(s)}
              />
            ))}
          </List>
        </Section>
      )}
      <Button full icon="Tag" onClick={() => setClaiming(true)}>
        {t.entry.claimTitle}
      </Button>
      <Button full icon="UserPlus" onClick={() => window.location.assign("/join")}>
        {t.entry.joinTitle}
      </Button>
      <Sheet title={t.entry.claimTitle} open={claiming} onClose={() => setClaiming(false)}>
        <ClaimForm onDone={() => setClaiming(false)} />
      </Sheet>
      <Sheet
        title={t.sports[sport?.sport ?? ""] ?? ""}
        open={Boolean(sport)}
        onClose={() => setSport(undefined)}
      >
        {sport && (
          <PlayerDetails
            sport={sport.sport}
            role={sport.role}
            attributes={(sport.attributes ?? {}) as Record<string, string>}
            busy={saveSport.isPending}
            label={t.common.save}
            onSave={(role, attributes) => saveSport.mutate({ role, attributes })}
          />
        )}
      </Sheet>
    </Page>
  );
}

export function Notifications() {
  const settings = useQuery(read<Alerts>("/me/notification-settings"));
  const mute = useSave(
    (input: { kind: string; muted: boolean }) => send("PUT", "/me/notification-settings", input),
    { refresh: ["/me/notification-settings"] },
  );
  return (
    <Page title={t.settings.notifications} back="/settings">
      <PushSwitch />
      <Loaded from={settings}>
        {({ kinds, muted }) => (
          <Section title={t.settings.kinds}>
            {kinds.map((kind) => (
              <Switch
                key={kind}
                label={t.kinds[kind] ?? kind}
                checked={!muted.includes(kind)}
                disabled={mute.isPending}
                onChange={(on) => mute.mutate({ kind, muted: !on })}
              />
            ))}
          </Section>
        )}
      </Loaded>
      <p className="type-callout text-muted">{t.settings.quiet}</p>
    </Page>
  );
}

export function YourData() {
  const me = useMe();
  const xlsx = useSave(() =>
    download("/me/export?format=xlsx", "howzat-data.xlsx", { method: "POST" }),
  );
  const json = useSave(() => download("/me/export", "howzat-data.json", { method: "POST" }));
  const leave = useSave(() => send("DELETE", "/me"), { refresh: ["/me"] });
  return (
    <Page title={t.settings.data} back="/settings">
      <p className="m-0">{t.settings.dataHelp}</p>
      <Button full icon="FileDown" busy={xlsx.isPending} onClick={() => xlsx.mutate()}>
        {t.settings.excel}
      </Button>
      <Button full icon="FileDown" busy={json.isPending} onClick={() => json.mutate()}>
        {t.settings.json}
      </Button>
      <Section title={t.settings.deleteTitle}>
        <p className="m-0">{t.settings.deleteHelp}</p>
        {me.delete_after ? (
          <Banner tone="warn" icon="Clock">
            {t.nav.leaving}
          </Banner>
        ) : (
          <HoldButton icon="Trash2" busy={leave.isPending} onHold={() => leave.mutate()}>
            {t.settings.deleteHold}
          </HoldButton>
        )}
      </Section>
    </Page>
  );
}

export function Report() {
  const navigate = useNavigate();
  const { waiting, stuck } = useStore(sync);
  const [message, setMessage] = useState("");
  const facts = {
    app_version: __APP_VERSION__,
    device: navigator.userAgent,
    sync_state: `waiting ${waiting}, stuck ${stuck}, ${navigator.onLine ? "online" : "offline"}`,
  };
  const report = useSave(() => send("POST", "/problems", { message, ...facts }), {
    done: t.settings.reportDone,
    after: () => void navigate({ to: "/settings" }),
  });
  return (
    <Page title={t.settings.report} back="/settings">
      <TextArea
        label={t.settings.reportLabel}
        maxLength={2000}
        rows={5}
        value={message}
        onChange={setMessage}
      />
      <div className="type-callout text-muted">
        <p className="mt-0 mb-1">{t.settings.reportSends}</p>
        <p className="m-0 type-figure-sm wrap-anywhere">{Object.values(facts).join("\n")}</p>
      </div>
      <Button
        kind="primary"
        full
        disabled={!message.trim()}
        busy={report.isPending}
        onClick={() => report.mutate()}
      >
        {t.settings.reportSend}
      </Button>
    </Page>
  );
}

export function About() {
  return (
    <Page title={t.settings.about} back="/settings">
      <Logo size={56} name="beside" />
      <p className="m-0 type-figure-sm text-muted">{t.settings.version(__APP_VERSION__)}</p>
      <List>
        <Row title={t.settings.voxnexus} sub={t.settings.voxnexusHelp} />
        <Row title={t.entry.privacy} to="/privacy" />
        <Row title={t.entry.terms} to="/terms" />
      </List>
    </Page>
  );
}
