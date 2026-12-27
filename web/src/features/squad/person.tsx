import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { lazy, Suspense, useState } from "react";
import { useVoice } from "../../app/info";
import { useAsk, useParam } from "../../app/params";
import { useAcademy, usePlace } from "../../app/session";
import type { ClaimCode, PaperConsent, StudentView } from "../../data/gen/academy";
import type { Goal, GoalInput } from "../../data/gen/progress";
import type { PersonStats } from "../../data/gen/stats";
import { read, send, useSave } from "../../data/queries";
import { ago, fullDate, isoDay } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, LinkButton, SelectField, Tabs, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Badge, Banner, Card, Empty, Loaded, Page, Paged, Skeleton } from "../../ui/layout";
import { type Action, Confirm, MenuButton, Sheet } from "../../ui/overlay";
import { ClipButton, savedClip } from "../notes/clip";
import { DirectionBadge, SkillName, sharedNotes } from "../notes/note-card";
import { AttendanceView } from "../progress/attendance-view";
import { GoalsView } from "../progress/goals-view";
import { StatsView } from "../progress/stats-view";
import { type Subject, student } from "../progress/subject";
import { TrendView } from "../progress/trend-view";
import { useCanTalkTo } from "../record/use-coaching";

const AnalysisView = lazy(() =>
  import("../analysis/person-view").then((m) => ({ default: m.AnalysisView })),
);

type Tab = "stats" | "analysis" | "notes" | "attendance" | "goals";

function StaffNotes({ path }: { path: string }) {
  const notes = useInfiniteQuery(sharedNotes(path));
  return (
    <Paged from={notes}>
      {(rows) =>
        rows.length === 0 ? (
          <Empty icon="Mic" title={t.notes.empty} />
        ) : (
          rows.map((note) => (
            <Card key={note.id}>
              <div className="hz-row hz-between gap-2">
                <h3 className="hz-h type-title hz-trunc">
                  <SkillName sport={note.sport} skill={note.skill} />
                </h3>
                <DirectionBadge direction={note.direction} />
              </div>
              {note.transcript && <p className="my-3 wrap-anywhere">{note.transcript}</p>}
              <div className="hz-row gap-2 mt-3 flex-wrap">
                <span className="hz-grow type-callout text-muted">
                  {t.notes.from(note.coach, ago(note.recorded_at))}
                </span>
                {note.private ? (
                  <Badge tone="draft" icon="Lock">
                    {t.review.private}
                  </Badge>
                ) : (
                  note.understood_at && (
                    <Badge tone="good" icon="Check">
                      {t.notes.understood}
                    </Badge>
                  )
                )}
                {note.has_audio && (
                  <ClipButton load={savedClip(`/notes/${note.id}/audio`)} ms={note.duration_ms} />
                )}
              </div>
            </Card>
          ))
        )
      }
    </Paged>
  );
}

function GoalForm({ subject, onDone }: { subject: Subject; onDone: () => void }) {
  const stats = useQuery(read<PersonStats>(subject.stats));
  const { values, bind } = useForm({ title: "", stat_key: "", target: "", due_on: "" });
  const save = useSave(
    () => {
      const input: GoalInput = {
        title: values.title,
        stat_key: values.stat_key,
        due_on: values.due_on,
        target: Number(values.target) || 0,
      };
      return send("POST", subject.goals, input);
    },
    { refresh: [subject.goals], done: t.goals.added, after: onDone },
  );
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <TextField
        label={t.goals.name}
        placeholder={t.goals.example}
        required
        maxLength={120}
        {...bind("title")}
      />
      <SelectField
        label={t.goals.measure}
        help={t.goals.measureHelp}
        options={[
          { value: "", label: t.goals.noMeasure },
          ...(stats.data?.stats.map((s) => ({ value: s.key, label: `${s.label}, ${s.group}` })) ??
            []),
        ]}
        {...bind("stat_key")}
      />
      {values.stat_key && (
        <TextField
          label={t.goals.target}
          type="number"
          inputMode="decimal"
          min="0"
          step="any"
          required
          {...bind("target")}
        />
      )}
      <TextField label={t.goals.due} type="date" min={isoDay(new Date())} {...bind("due_on")} />
      <Button type="submit" kind="primary" full busy={save.isPending}>
        {t.goals.add}
      </Button>
    </form>
  );
}

function CoachGoals({ subject }: { subject: Subject }) {
  const { path } = useAcademy();
  const [adding, setAdding] = useState(false);
  const again = { refresh: [subject.goals] };
  const finish = useSave(
    (goal: Goal) => send("PUT", `${path}/goals/${goal.id}`, { done: !goal.done_at }),
    again,
  );
  const remove = useSave((goal: Goal) => send("DELETE", `${path}/goals/${goal.id}`), again);
  return (
    <>
      <Button icon="Plus" onClick={() => setAdding(true)}>
        {t.goals.add}
      </Button>
      <GoalsView
        path={subject.goals}
        extra={(goal) => (
          <div className="hz-actions mt-4">
            <Button busy={finish.isPending} onClick={() => finish.mutate(goal)}>
              {goal.done_at ? t.goals.reopen : t.goals.finish}
            </Button>
            <Button busy={remove.isPending} onClick={() => remove.mutate(goal)}>
              {t.common.remove}
            </Button>
          </div>
        )}
      />
      <Sheet title={t.goals.add} open={adding} onClose={() => setAdding(false)}>
        <GoalForm subject={subject} onDone={() => setAdding(false)} />
      </Sheet>
    </>
  );
}

function ClaimSheet({ path, open, onClose }: { path: string; open: boolean; onClose: () => void }) {
  const claim = useSave(() => send<ClaimCode>("POST", `${path}/claim-code`));
  return (
    <Sheet title={t.person.claim} open={open} onClose={onClose}>
      <div className="hz-col gap-4">
        <p className="m-0">{t.person.claimHelp}</p>
        {claim.data ? (
          <>
            <output className="hz-code text-center">{claim.data.code}</output>
            <p className="type-callout text-muted text-center m-0">
              {t.person.claimUntil(fullDate(claim.data.expires_at))}
            </p>
          </>
        ) : (
          <Button kind="primary" full busy={claim.isPending} onClick={() => claim.mutate()}>
            {t.person.claimMake}
          </Button>
        )}
      </div>
    </Sheet>
  );
}

function ConsentSheet({
  path,
  person,
  open,
  onClose,
}: {
  path: string;
  person: StudentView;
  open: boolean;
  onClose: () => void;
}) {
  const { values, bind } = useForm({
    guardian: person.guardian_name,
    signed_on: isoDay(new Date()),
  });
  const save = useSave(
    (granted: boolean) => {
      const input: PaperConsent = { ...values, granted };
      return send("PUT", `${path}/consent`, input);
    },
    { refresh: [path], done: t.common.saved, after: onClose },
  );
  return (
    <Sheet title={t.person.paper} open={open} onClose={onClose}>
      <form
        className="hz-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          save.mutate(true);
        }}
      >
        <p className="m-0">{t.person.paperHelp}</p>
        <TextField label={t.onboarding.guardianName} required {...bind("guardian")} />
        <TextField label={t.person.signedOn} type="date" required {...bind("signed_on")} />
        <Button type="submit" kind="primary" full busy={save.isPending}>
          {t.person.paperSave}
        </Button>
        {person.consent === "granted" && (
          <Button kind="danger" full busy={save.isPending} onClick={() => save.mutate(false)}>
            {t.person.withdraw}
          </Button>
        )}
      </form>
    </Sheet>
  );
}

export function Person() {
  const id = useParam("person");
  const { side } = usePlace();
  const { path: academy, sport } = useAcademy();
  const path = `${academy}/people/${id}`;
  const person = useQuery(read<StudentView>(path));
  const voice = useVoice();
  const talk = useCanTalkTo(id);
  const [tab, setTab] = useState<Tab>(useAsk("tab") === "analysis" ? "analysis" : "stats");
  const [sheet, setSheet] = useState<"" | "claim" | "consent" | "archive">("");
  const close = () => setSheet("");
  const status = useSave((next: string) => send("PUT", `${path}/status`, { status: next }), {
    refresh: [`${academy}/people`],
    done: t.common.saved,
    after: close,
  });
  const subject = student(academy, id, sport);
  const head = side === "head";
  const p = person.data;
  const actions: Action[] = p
    ? [
        ...(p.claimed
          ? []
          : [{ label: t.person.claim, icon: "Tag" as const, onPick: () => setSheet("claim") }]),
        ...(p.minor
          ? [
              {
                label: t.person.paper,
                icon: "ShieldCheck" as const,
                onPick: () => setSheet("consent"),
              },
            ]
          : []),
        p.status === "active"
          ? {
              label: t.person.archive,
              icon: "Archive" as const,
              danger: true,
              onPick: () => setSheet("archive"),
            }
          : {
              label: t.person.restore,
              icon: "RotateCcw" as const,
              onPick: () => status.mutate("active"),
            },
      ]
    : [];
  return (
    <Page
      title={p?.name ?? t.nav.squad}
      back
      wide
      actions={
        head &&
        p && (
          <>
            <LinkButton to={`/academy/students/${id}`} size="sm" icon="Pencil">
              {t.common.edit}
            </LinkButton>
            <MenuButton label={t.person.more} actions={actions} />
          </>
        )
      }
      heading={null}
    >
      <Loaded from={person}>
        {(who) => (
          <>
            <div className="hz-row gap-4">
              <Avatar id={who.id} size="lg" />
              <div className="min-w-0">
                <h1 className="hz-h type-title-lg wrap-anywhere">{who.name}</h1>
                <span className="text-muted">
                  {[t.roles[who.role], who.age && t.squad.age(who.age)].filter(Boolean).join(", ")}
                </span>
              </div>
            </div>
            {who.status !== "active" && <Banner icon="Archive">{t.person.archived}</Banner>}
            {who.minor && who.consent !== "granted" && (
              <Banner tone="warn" icon="ShieldCheck">
                {t.person.noConsent}
              </Banner>
            )}
            {talk && (
              <LinkButton to={`/record?person=${id}`} kind="primary" icon="Mic" full>
                {t.nav.record}
              </LinkButton>
            )}
            <Tabs
              label={who.name}
              value={tab}
              onChange={setTab}
              options={[
                { value: "stats", label: t.progress.stats },
                { value: "analysis", label: t.analysis.title },
                ...(voice ? [{ value: "notes" as const, label: t.progress.notes }] : []),
                { value: "attendance", label: t.attendance.title },
                { value: "goals", label: t.progress.goals },
              ]}
            />
            {tab === "stats" && <StatsView subject={subject} />}
            {tab === "analysis" && (
              <Suspense fallback={<Skeleton />}>
                <AnalysisView path={`${path}/analysis`} person={id} player={who} />
              </Suspense>
            )}
            {tab === "notes" && (
              <>
                <TrendView path={`${path}/tags`} sport={sport} />
                <StaffNotes path={`${path}/notes`} />
              </>
            )}
            {tab === "attendance" && <AttendanceView path={subject.attendance} />}
            {tab === "goals" && <CoachGoals subject={subject} />}
            <LinkButton to={`/report-cards?person=${id}`} icon="FileText" full>
              {t.reports.title}
            </LinkButton>
            {head && (
              <LinkButton to={`/academy/fees?person=${id}`} icon="Receipt" full>
                {t.fees.title}
              </LinkButton>
            )}
            <ClaimSheet path={path} open={sheet === "claim"} onClose={close} />
            <ConsentSheet path={path} person={who} open={sheet === "consent"} onClose={close} />
          </>
        )}
      </Loaded>
      <Confirm
        open={sheet === "archive"}
        onClose={close}
        title={t.person.archiveTitle(p?.name ?? "")}
        yes={t.person.archive}
        danger
        busy={status.isPending}
        onYes={() => status.mutate("archived")}
      >
        {t.person.archiveHelp}
      </Confirm>
    </Page>
  );
}
