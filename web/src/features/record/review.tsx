import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAcademy } from "../../app/session";
import type { ListReviewNotesRow } from "../../data/gen/db";
import type { Review } from "../../data/gen/notes";
import type { Candidate, Skill } from "../../data/gen/tags";
import { read, send, useSave } from "../../data/queries";
import { ago, firstName } from "../../lib/format";
import { t } from "../../strings.en";
import { Button, Chips, Switch, TextArea } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import { Badge, Banner, Card, Empty, Loaded, Page } from "../../ui/layout";
import { Confirm, Sheet } from "../../ui/overlay";
import { ClipButton, savedClip } from "../notes/clip";
import { DirectionBadge, useSkills } from "../notes/note-card";

type Tag = { skill: string; direction: string };

const directions: { key: string; icon: IconName; look: string }[] = [
  { key: "needs_work", icon: "ArrowDownRight", look: "bg-warn-soft text-warn" },
  { key: "improving", icon: "TrendingUp", look: "bg-accent-soft text-accent" },
  { key: "good", icon: "Check", look: "bg-good-soft text-good" },
];

const working = ["recorded", "uploaded", "transcribing"];
const failed = ["upload_failed", "transcription_failed"];

export function Tagger({
  skills,
  value,
  onChange,
}: {
  skills: Skill[];
  value: Tag;
  onChange: (tag: Tag) => void;
}) {
  const areas = [...new Set(skills.map((s) => s.area))];
  const [area, setArea] = useState(
    skills.find((s) => s.key === value.skill)?.area ?? areas[0] ?? "",
  );
  return (
    <div className="hz-col gap-4">
      <Chips
        label={t.review.area}
        value={area}
        onChange={setArea}
        options={areas.map((a) => ({ value: a, label: a }))}
      />
      <Chips
        label={t.review.skill}
        value={value.skill}
        onChange={(skill) => onChange({ ...value, skill })}
        options={skills
          .filter((s) => s.area === area)
          .map((s) => ({ value: s.key, label: s.label }))}
      />
      <fieldset className="grid grid-cols-3 gap-2 border-0 p-0 m-0" aria-label={t.review.how}>
        {directions.map(({ key, icon, look }) => (
          <button
            key={key}
            type="button"
            className={`hz-key x min-h-20 content-center gap-1 ${value.direction === key ? look : ""}`}
            aria-pressed={value.direction === key}
            onClick={() => onChange({ ...value, direction: key })}
          >
            <Icon name={icon} />
            {t.notes.directions[key]}
          </button>
        ))}
      </fieldset>
    </div>
  );
}

function Editor({
  note,
  skills,
  start,
  busy,
  onSave,
}: {
  note: ListReviewNotesRow;
  skills: Skill[];
  start: Tag;
  busy: boolean;
  onSave: (review: Review) => void;
}) {
  const [tag, setTag] = useState(start);
  const [transcript, setTranscript] = useState(note.transcript);
  const [personal, setPersonal] = useState(note.is_private);
  return (
    <div className="hz-col gap-4">
      <Tagger skills={skills} value={tag} onChange={setTag} />
      <TextArea
        label={t.review.words}
        help={t.review.wordsHelp}
        rows={3}
        maxLength={1000}
        value={transcript}
        onChange={setTranscript}
      />
      <Switch
        label={t.record.private}
        help={t.record.privateHelp}
        checked={personal}
        onChange={setPersonal}
      />
      <Button
        kind="primary"
        full
        busy={busy}
        disabled={!tag.skill || !tag.direction}
        onClick={() => onSave({ ...tag, transcript, private: personal })}
      >
        {personal ? t.review.keep : t.review.share}
      </Button>
    </div>
  );
}

function ReviewCard({ note }: { note: ListReviewNotesRow }) {
  const { path } = useAcademy();
  const skills = useSkills(note.sport);
  const [open, setOpen] = useState<"" | "edit" | "delete">("");
  const at = `${path}/notes/${note.id}`;
  const again = { refresh: [`${path}/notes`, `${path}/alerts`], after: () => setOpen("") };
  const confirm = useSave((review: Review) => send("POST", `${at}/confirm`, review), again);
  const retry = useSave(() => send("POST", `${at}/retry`), again);
  const remove = useSave(() => send("DELETE", at), again);
  const candidates = (note.candidates ?? []) as Candidate[];
  const best = candidates[0];
  const [picked, setPicked] = useState<Tag>();
  const tag = picked ?? (note.skill ? note : best) ?? { skill: "", direction: "" };
  const label = (key: string) => skills.data?.find((s) => s.key === key)?.label ?? key;
  const share = (personal: boolean) =>
    confirm.mutate({
      skill: tag.skill,
      direction: tag.direction,
      transcript: note.transcript,
      private: personal,
    });
  const busy = working.includes(note.status);
  const ready = !busy && Boolean(tag.skill && tag.direction);
  return (
    <Card>
      <div className="hz-row hz-between gap-2">
        <b className="hz-grow hz-trunc">{note.names || note.batch}</b>
        {note.has_audio && (
          <ClipButton load={savedClip(`/notes/${note.id}/audio`)} ms={note.duration_ms} />
        )}
      </div>
      <span className="type-callout text-muted">{ago(note.recorded_at)}</span>
      {busy && (
        <p className="hz-row gap-2 my-3" role="status">
          <span className="hz-spin" />
          {t.review.working[note.status]}
        </p>
      )}
      {failed.includes(note.status) && (
        <div className="my-3">
          <Banner
            tone="warn"
            icon="TriangleAlert"
            action={
              <Button size="sm" busy={retry.isPending} onClick={() => retry.mutate()}>
                {t.common.tryAgain}
              </Button>
            }
          >
            {t.review.failed}
          </Banner>
        </div>
      )}
      {note.transcript && (
        <div className="my-4">
          <div className="hz-label mb-2">{t.review.heard}</div>
          <blockquote className="hz-quote wrap-anywhere">{note.transcript}</blockquote>
        </div>
      )}
      {!busy && tag.skill && <div className="hz-label">{t.review.about}</div>}
      {!busy && tag.skill && (
        <div className="hz-row gap-2 mt-1 mb-3 flex-wrap">
          <b className="hz-h type-title">{label(tag.skill)}</b>
          <DirectionBadge direction={tag.direction} />
          {note.is_private && (
            <Badge tone="draft" icon="Lock">
              {t.review.private}
            </Badge>
          )}
        </div>
      )}
      {!busy && candidates.length > 1 && (
        <>
          <div className="hz-label mb-2">{t.review.maybe}</div>
          <Chips
            label={t.review.maybe}
            value={tag.skill}
            onChange={(skill) => setPicked(candidates.find((c) => c.skill === skill))}
            options={candidates.map((c) => ({ value: c.skill, label: label(c.skill) }))}
          />
        </>
      )}
      <div className="hz-col gap-1 mt-4">
        {ready && (
          <Button
            kind="primary"
            full
            icon={note.is_private ? "Lock" : "Send"}
            busy={confirm.isPending}
            onClick={() => share(note.is_private)}
          >
            {note.is_private
              ? t.review.keep
              : t.review.shareWith(
                  note.names && !note.names.includes(",") ? firstName(note.names) : note.batch,
                )}
          </Button>
        )}
        <div className="hz-row hz-between hz-wrap gap-0">
          <Button kind={ready ? "quiet" : "primary"} size="sm" onClick={() => setOpen("edit")}>
            {tag.skill ? t.common.edit : t.review.pick}
          </Button>
          {ready && !note.is_private && (
            <Button kind="quiet" size="sm" onClick={() => share(true)}>
              {t.review.keep}
            </Button>
          )}
          <Button kind="quiet" size="sm" onClick={() => setOpen("delete")}>
            {t.common.delete}
          </Button>
        </div>
      </div>
      <Sheet title={t.review.tag} open={open === "edit"} onClose={() => setOpen("")}>
        {skills.data && (
          <Editor
            note={note}
            skills={skills.data}
            start={tag}
            busy={confirm.isPending}
            onSave={(review) => confirm.mutate(review)}
          />
        )}
      </Sheet>
      <Confirm
        open={open === "delete"}
        onClose={() => setOpen("")}
        title={t.review.deleteTitle}
        yes={t.common.delete}
        danger
        busy={remove.isPending}
        onYes={() => remove.mutate()}
      >
        {t.review.deleteHelp}
      </Confirm>
    </Card>
  );
}

export function ReviewNotes() {
  const { path } = useAcademy();
  const notes = useQuery({
    ...read<ListReviewNotesRow[]>(`${path}/notes`),
    refetchInterval: (query) =>
      query.state.data?.some((n) => working.includes(n.status)) ? 4000 : false,
  });
  return (
    <Page title={t.review.title} help={t.help.review} back="/record">
      <Loaded from={notes}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="CircleCheck" title={t.review.empty}>
              {t.review.emptyHelp}
            </Empty>
          ) : (
            rows.map((note) => <ReviewCard key={note.id} note={note} />)
          )
        }
      </Loaded>
    </Page>
  );
}
