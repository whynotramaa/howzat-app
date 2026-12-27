import { useQuery } from "@tanstack/react-query";
import { understand } from "../../data/answers";
import type { Shared } from "../../data/gen/notes";
import type { Skill } from "../../data/gen/tags";
import { pages, read } from "../../data/queries";
import { ago } from "../../lib/format";
import { t } from "../../strings.en";
import { Button } from "../../ui/controls";
import type { IconName } from "../../ui/icon";
import { Badge, Card } from "../../ui/layout";
import { buzz } from "../../ui/motion";
import { ClipButton, savedClip } from "./clip";

const looks: Record<string, { tone: "warn" | "info" | "good"; icon: IconName }> = {
  needs_work: { tone: "warn", icon: "TriangleAlert" },
  improving: { tone: "info", icon: "TrendingUp" },
  good: { tone: "good", icon: "CircleCheck" },
};

export const sharedNotes = (path: string) =>
  pages<Shared>(path, (last) => ({ before: last.recorded_at, before_id: last.id }));

export function DirectionBadge({ direction }: { direction: string }) {
  const look = looks[direction];
  if (!look) return null;
  return (
    <Badge tone={look.tone} icon={look.icon}>
      {t.notes.directions[direction]}
    </Badge>
  );
}

export function useSkills(sport: string) {
  return useQuery({ ...read<Skill[]>(`/skills/${sport}`), staleTime: Number.POSITIVE_INFINITY });
}

export function SkillName({ sport, skill }: { sport: string; skill: string }) {
  const skills = useSkills(sport);
  return skill
    ? (skills.data?.find((s) => s.key === skill)?.label ?? t.common.unknownDash)
    : t.notes.general;
}

export function NoteCard({ note }: { note: Shared }) {
  const read = Boolean(note.understood_at);
  return (
    <Card>
      <div className="hz-row hz-between gap-2">
        <h3 className="hz-h type-title hz-trunc">
          <SkillName sport={note.sport} skill={note.skill} />
        </h3>
        <DirectionBadge direction={note.direction} />
      </div>
      {note.transcript && <p className="type-body-lg my-3 wrap-anywhere">{note.transcript}</p>}
      <div className="hz-row gap-2 mt-3 flex-wrap">
        <span className="hz-grow type-callout text-muted">
          {t.notes.from(note.coach, ago(note.recorded_at))}
        </span>
        {note.has_audio && (
          <ClipButton load={savedClip(`/notes/${note.id}/audio`)} ms={note.duration_ms} />
        )}
        <Button
          size="sm"
          kind={read ? "quiet" : "primary"}
          icon={read ? "Check" : undefined}
          disabled={read}
          onClick={() => {
            buzz(10);
            void understand(note.id);
          }}
        >
          {read ? t.notes.understood : t.notes.gotIt}
        </Button>
      </div>
    </Card>
  );
}
