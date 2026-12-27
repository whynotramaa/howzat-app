import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useVoice } from "../../app/info";
import { useAsk, useParam } from "../../app/params";
import { useAcademy } from "../../app/session";
import { download } from "../../data/client";
import type { StudentRow } from "../../data/gen/academy";
import type { ListReportsRow } from "../../data/gen/db";
import type { Transcript } from "../../data/gen/notes";
import type { Rating as RatingOf, Report, ReportsInput } from "../../data/gen/progress";
import { read, send, useSave } from "../../data/queries";
import { addDays, fullDate, isoDay } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import {
  Button,
  Chips,
  IconButton,
  Rating,
  SelectField,
  Tabs,
  TextArea,
  TextField,
} from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Badge, Banner, Card, Empty, List, Loaded, Page, Row, Section } from "../../ui/layout";
import { Confirm, Sheet } from "../../ui/overlay";
import { useSkills } from "../notes/note-card";
import { Talk } from "../record/talk";
import { pickFrom, useBatches } from "../schedule/session-form";
import { ReportBody } from "./content";

const mostRatings = 8;

function NewReports({ person, onDone }: { person: string; onDone: (ids: string[]) => void }) {
  const { path, timezone } = useAcademy();
  const batches = useBatches();
  const people = useQuery(read<StudentRow[]>(`${path}/people`));
  const today = isoDay(new Date(), timezone);
  const { values, bind } = useForm({
    person,
    batch_id: "",
    from_day: addDays(today, -90),
    to_day: today,
  });
  const make = useSave(
    () => {
      const input: ReportsInput = {
        people: values.batch_id ? [] : [values.person],
        batch_id: values.batch_id,
        from_day: values.from_day,
        to_day: values.to_day,
      };
      return send<{ ids: string[] }>("POST", `${path}/reports`, input);
    },
    { refresh: [`${path}/reports`], after: ({ ids }) => onDone(ids) },
  );
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        make.mutate();
      }}
    >
      <SelectField
        label={t.reports.forBatch}
        options={pickFrom(batches.data, t.reports.onePlayer)}
        {...bind("batch_id")}
      />
      {!values.batch_id && (
        <SelectField
          label={t.reports.player}
          options={pickFrom(people.data, t.reports.choose)}
          {...bind("person")}
        />
      )}
      <div className="hz-grid2">
        <TextField label={t.reports.from} type="date" required {...bind("from_day")} />
        <TextField label={t.reports.to} type="date" required {...bind("to_day")} />
      </div>
      <Button
        type="submit"
        kind="primary"
        full
        busy={make.isPending}
        disabled={!values.batch_id && !values.person}
      >
        {t.reports.make}
      </Button>
    </form>
  );
}

export function ReportCards() {
  const { path } = useAcademy();
  const navigate = useNavigate();
  const person = useAsk("person");
  const [adding, setAdding] = useState(false);
  const reports = useQuery(read<ListReportsRow[]>(`${path}/reports?person=${person}`));
  return (
    <Page
      title={t.reports.title}
      help={t.help.cards}
      back
      actions={
        <Button kind="primary" size="sm" icon="Plus" onClick={() => setAdding(true)}>
          {t.reports.add}
        </Button>
      }
    >
      <Loaded from={reports}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty
              icon="FileText"
              title={t.reports.empty}
              action={
                <Button kind="primary" onClick={() => setAdding(true)}>
                  {t.reports.make}
                </Button>
              }
            >
              {t.reports.emptyHelp}
            </Empty>
          ) : (
            <List>
              {rows.map((r) => (
                <Row
                  key={r.id}
                  to={`/report-cards/${r.id}`}
                  lead={<Avatar id={r.person_id} />}
                  title={r.name}
                  sub={t.reports.period(fullDate(r.from_day), fullDate(r.to_day))}
                  end={
                    r.version > 0 ? (
                      <Badge tone="good" icon="Check">
                        {t.reports.published}
                      </Badge>
                    ) : (
                      <Badge tone="draft">{t.match.status.draft}</Badge>
                    )
                  }
                />
              ))}
            </List>
          )
        }
      </Loaded>
      <Sheet title={t.reports.add} open={adding} onClose={() => setAdding(false)}>
        <NewReports
          person={person}
          onDone={(ids) => {
            setAdding(false);
            if (ids.length === 1) void navigate({ to: `/report-cards/${ids[0]}` });
          }}
        />
      </Sheet>
    </Page>
  );
}

function Editor({ report, onSaved }: { report: Report; onSaved: () => void }) {
  const { path, sport } = useAcademy();
  const skills = useSkills(sport);
  const [ratings, setRatings] = useState<RatingOf[]>(report.content.ratings);
  const [comment, setComment] = useState(report.content.comment);
  const [talking, setTalking] = useState(false);
  const voice = useVoice();
  const at = `${path}/reports/${report.id}`;
  const save = useSave(() => send("PUT", at, { ratings, comment }), {
    refresh: [at],
    done: t.common.saved,
    after: onSaved,
  });
  const hear = useSave((blob: Blob) => send<Transcript>("POST", `${path}/transcriptions`, blob), {
    after: ({ text }) => {
      setComment([comment, text].filter(Boolean).join(" "));
      setTalking(false);
    },
  });
  const spare = skills.data?.filter((s) => !ratings.some((r) => r.skill === s.key)) ?? [];
  return (
    <>
      <Section title={t.reports.ratings}>
        <p className="type-callout text-muted m-0">{t.reports.ratingsHelp}</p>
        {ratings.map((r) => (
          <Card key={r.skill}>
            <div className="hz-row hz-between">
              <b>{r.label}</b>
              <IconButton
                kind="plain"
                icon="X"
                label={t.common.remove}
                onClick={() => setRatings(ratings.filter((x) => x !== r))}
              />
            </div>
            <Rating
              label={r.label}
              value={r.score}
              onChange={(score) =>
                setRatings(ratings.map((x) => (x.skill === r.skill ? { ...x, score } : x)))
              }
            />
          </Card>
        ))}
        {ratings.length < mostRatings && (
          <Chips
            label={t.reports.addRating}
            value=""
            onChange={(skill) => {
              const picked = spare.find((s) => s.key === skill);
              if (picked) setRatings([...ratings, { skill, label: picked.label, score: 3 }]);
            }}
            options={spare.map((s) => ({ value: s.key, label: s.label }))}
          />
        )}
      </Section>
      <TextArea
        label={t.reports.comment}
        rows={6}
        maxLength={2000}
        value={comment}
        onChange={setComment}
      />
      {voice && (
        <Button icon="Mic" onClick={() => setTalking(true)}>
          {t.reports.speak}
        </Button>
      )}
      <Button kind="primary" full busy={save.isPending} onClick={() => save.mutate()}>
        {t.reports.saveDraft}
      </Button>
      <Sheet title={t.reports.speak} open={talking} onClose={() => setTalking(false)}>
        {hear.isPending ? (
          <p className="hz-row gap-2 justify-center" role="status">
            <span className="hz-spin" />
            {t.review.working.transcribing}
          </p>
        ) : (
          <Talk onClip={({ blob }) => hear.mutate(blob)} />
        )}
      </Sheet>
    </>
  );
}

export function ReportCard() {
  const { path } = useAcademy();
  const navigate = useNavigate();
  const at = `${path}/reports/${useParam("report")}`;
  const [version, setVersion] = useState("");
  const [tab, setTab] = useState<"edit" | "preview">("edit");
  const [asking, setAsking] = useState<"" | "publish" | "delete">("");
  const report = useQuery(read<Report>(`${at}?version=${version || 0}`));
  const publish = useSave(() => send("POST", `${at}/publish`), {
    refresh: [`${path}/reports`],
    done: t.reports.publishDone,
    after: () => setAsking(""),
  });
  const remove = useSave(() => send("DELETE", at), {
    refresh: [`${path}/reports`],
    after: () => void navigate({ to: "/report-cards" }),
  });
  const pdf = useSave(() => download(`${at}/pdf?version=${version || 0}`, "report-card.pdf"));
  return (
    <Page
      title={report.data?.content.player ?? t.reports.one}
      back="/report-cards"
      actions={
        <Button size="sm" icon="FileDown" busy={pdf.isPending} onClick={() => pdf.mutate()}>
          {t.common.pdf}
        </Button>
      }
    >
      <Loaded from={report}>
        {(r) => (
          <>
            {r.versions.length > 0 && (
              <SelectField
                label={t.reports.version}
                value={version}
                onChange={setVersion}
                options={[
                  { value: "", label: t.reports.draft },
                  ...r.versions.map((v) => ({
                    value: String(v.version),
                    label: t.reports.versionOf(v.version, fullDate(v.published_at)),
                  })),
                ]}
              />
            )}
            {version ? (
              <>
                <Banner icon="Lock">{t.reports.frozen}</Banner>
                <ReportBody content={r.content} />
              </>
            ) : (
              <>
                <Tabs
                  label={t.reports.one}
                  value={tab}
                  onChange={setTab}
                  options={[
                    { value: "edit", label: t.common.edit },
                    { value: "preview", label: t.reports.preview },
                  ]}
                />
                {tab === "edit" ? (
                  <Editor key={r.id} report={r} onSaved={() => setTab("preview")} />
                ) : (
                  <>
                    <ReportBody content={r.content} />
                    <Button
                      kind="primary"
                      size="lg"
                      icon="Send"
                      full
                      onClick={() => setAsking("publish")}
                    >
                      {r.versions.length > 0 ? t.reports.publishAgain : t.reports.publish}
                    </Button>
                  </>
                )}
                {r.versions.length === 0 && (
                  <Button kind="quiet" full onClick={() => setAsking("delete")}>
                    {t.reports.remove}
                  </Button>
                )}
              </>
            )}
          </>
        )}
      </Loaded>
      <Confirm
        open={asking === "publish"}
        onClose={() => setAsking("")}
        title={t.reports.publishTitle}
        yes={t.reports.publish}
        busy={publish.isPending}
        onYes={() => publish.mutate()}
      >
        {t.reports.publishHelp}
      </Confirm>
      <Confirm
        open={asking === "delete"}
        onClose={() => setAsking("")}
        title={t.reports.removeTitle}
        yes={t.common.delete}
        danger
        busy={remove.isPending}
        onYes={() => remove.mutate()}
      />
    </Page>
  );
}
