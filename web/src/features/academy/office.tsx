import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useAcademy, usePlace } from "../../app/session";
import { call, download, request } from "../../data/client";
import type { AcademyChange, AnnouncementInput } from "../../data/gen/academy";
import type { Academy, ListAuditRow } from "../../data/gen/db";
import { read, send, useSave } from "../../data/queries";
import { addDays, dateAndTime, isoDay } from "../../lib/format";
import { t } from "../../strings.en";
import { contrast, crestColors } from "../../ui/brand";
import { Button, ManyChips, Stepper, Switch, TextArea, TextField } from "../../ui/controls";
import { FileDrop } from "../../ui/file";
import { useForm } from "../../ui/form";
import { Empty, List, Loaded, Page, Row, Section } from "../../ui/layout";
import { useBatches } from "../schedule/session-form";
import { CrestMaker } from "./crest-maker";

const accents = crestColors.map(([main]) => main).filter((c) => contrast(c, "#FFFFFF") >= 4.5);
const keptFor = 180;

function BrandForm({ academy }: { academy: Academy }) {
  const { path, crest, has_logo } = useAcademy();
  const { values, set, bind } = useForm<AcademyChange>({
    name: academy.name,
    city: academy.city,
    timezone: academy.timezone,
    accent: academy.accent,
    crest,
    audio_days: academy.audio_days,
    fee_reminders: academy.fee_reminders,
  });
  const save = useSave(() => send("PATCH", path, values), {
    refresh: [path, "/me"],
    done: t.common.saved,
  });
  const logo = useSave((file: File) => call(`${path}/logo`, { method: "PUT", body: file }), {
    refresh: [path, "/me"],
    done: t.branding.logoDone,
  });
  const reminders = bind("fee_reminders");
  return (
    <form
      className="hz-col gap-5"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <TextField label={t.onboarding.academyName} required maxLength={60} {...bind("name")} />
      <TextField label={t.onboarding.city} required maxLength={60} {...bind("city")} />
      <TextField label={t.branding.timezone} required {...bind("timezone")} />
      <CrestMaker
        name={values.name}
        crest={values.crest}
        onChange={(next) => set({ crest: next })}
      />
      <div>
        <div className="hz-label mb-2">{t.branding.accent}</div>
        <div className="flex flex-wrap gap-3" role="radiogroup" aria-label={t.branding.accent}>
          <button
            type="button"
            className="hz-chip"
            role="radio"
            aria-checked={values.accent === ""}
            onClick={() => set({ accent: "" })}
          >
            {t.branding.usual}
          </button>
          {accents.map((color) => (
            <button
              key={color}
              type="button"
              className="hz-sw"
              role="radio"
              aria-checked={values.accent.toUpperCase() === color}
              aria-label={color}
              style={{ "--c": color } as React.CSSProperties}
              onClick={() => set({ accent: color })}
            />
          ))}
        </div>
        <p className="type-callout text-muted mb-0">{t.branding.accentHelp}</p>
      </div>
      <Section title={t.branding.logo}>
        <FileDrop
          accept="image/png,image/jpeg"
          title={has_logo ? t.branding.logoChange : t.branding.logoAdd}
          help={t.branding.logoHelp}
          pick={t.imports.pick}
          busy={logo.isPending}
          onFile={(file) => logo.mutate(file)}
        />
      </Section>
      <Section title={t.branding.records}>
        <div className="hz-row hz-between gap-3">
          <span>{t.branding.audio}</span>
          <Stepper
            label={t.branding.audio}
            min={10}
            max={keptFor}
            step={10}
            {...bind("audio_days")}
          />
        </div>
        <Switch
          label={t.branding.reminders}
          help={t.branding.remindersHelp}
          checked={reminders.value}
          onChange={reminders.onChange}
        />
      </Section>
      <Button type="submit" kind="primary" size="lg" full busy={save.isPending}>
        {t.common.save}
      </Button>
    </form>
  );
}

export function Branding() {
  const { path } = useAcademy();
  const academy = useQuery(read<Academy>(path));
  return (
    <Page title={t.academy.branding} back="/academy">
      <Loaded from={academy}>{(a) => <BrandForm key={a.id} academy={a} />}</Loaded>
    </Page>
  );
}

const sheets = ["students", "attendance", "fees", "stats"] as const;

export function Exports() {
  const { path, timezone } = useAcademy();
  const today = isoDay(new Date(), timezone);
  const { values, bind } = useForm({ from: addDays(today, -365), to: today });
  const make = useSave((kind: (typeof sheets)[number]) =>
    download(`${path}/exports/${kind}?from=${values.from}&to=${values.to}`, `${kind}.xlsx`, {
      method: "POST",
    }),
  );
  return (
    <Page title={t.academy.exports} back="/academy">
      <p className="m-0">{t.exports.help}</p>
      <div className="hz-grid2">
        <TextField label={t.reports.from} type="date" {...bind("from")} />
        <TextField label={t.reports.to} type="date" {...bind("to")} />
      </div>
      {sheets.map((kind) => (
        <Button
          key={kind}
          full
          icon="FileDown"
          busy={make.isPending && make.variables === kind}
          onClick={() => make.mutate(kind)}
        >
          {t.exports.kinds[kind]}
        </Button>
      ))}
    </Page>
  );
}

export function Audit() {
  const { path } = useAcademy();
  const log = useInfiniteQuery({
    queryKey: ["academies", path, "audit-pages"],
    queryFn: ({ pageParam, signal }) =>
      request<ListAuditRow[]>(`${path}/audit?limit=50&before=${pageParam}`, { signal }),
    initialPageParam: "",
    getNextPageParam: (last) => (last.length === 50 ? last.at(-1)?.created_at : undefined),
  });
  const rows = log.data?.pages.flat() ?? [];
  return (
    <Page title={t.academy.audit} back="/academy">
      <Loaded from={log}>
        {() =>
          rows.length === 0 ? (
            <Empty icon="History" title={t.audit.empty}>
              {t.audit.emptyHelp}
            </Empty>
          ) : (
            <List>
              {rows.map((row) => (
                <Row
                  key={row.id}
                  title={t.audit.actions[row.action] ?? row.action.replace(/[._]/g, " ")}
                  sub={`${row.actor_name || t.audit.system}, ${dateAndTime(row.created_at)}`}
                />
              ))}
            </List>
          )
        }
      </Loaded>
      {log.hasNextPage && (
        <Button full busy={log.isFetchingNextPage} onClick={() => void log.fetchNextPage()}>
          {t.inbox.older}
        </Button>
      )}
    </Page>
  );
}

export function Announce() {
  const { side, academy } = usePlace();
  const navigate = useNavigate();
  const batches = useBatches();
  const [all, setAll] = useState(side === "head");
  const { values, bind } = useForm<AnnouncementInput>({ title: "", body: "", batches: [] });
  const path = `/academies/${academy?.id}/announcements`;
  const post = useSave(
    () => send("POST", path, { ...values, batches: all ? [] : values.batches }),
    {
      refresh: [path],
      done: t.announce.done,
      after: () => void navigate({ to: "/announcements" }),
    },
  );
  return (
    <Page title={t.announce.title} back="/announcements">
      <form
        className="hz-col gap-4"
        onSubmit={(event) => {
          event.preventDefault();
          post.mutate();
        }}
      >
        <TextField label={t.schedule.title} required maxLength={120} {...bind("title")} />
        <TextArea label={t.announce.body} rows={5} maxLength={4000} {...bind("body")} />
        {side === "head" && <Switch label={t.announce.everyone} checked={all} onChange={setAll} />}
        {!all && (
          <ManyChips
            label={t.academy.batches}
            options={(batches.data ?? []).map((b) => ({ value: b.id, label: b.name }))}
            {...bind("batches")}
          />
        )}
        <Button
          type="submit"
          kind="primary"
          icon="Send"
          full
          disabled={!all && values.batches.length === 0}
          busy={post.isPending}
        >
          {t.announce.send}
        </Button>
      </form>
    </Page>
  );
}
