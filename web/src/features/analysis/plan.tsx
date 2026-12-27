import { useQuery } from "@tanstack/react-query";
import type { MatchPlan } from "../../data/gen/analysis";
import type { PlanNote } from "../../data/gen/engine";
import { read } from "../../data/queries";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Icon } from "../../ui/icon";
import { Empty, Loaded } from "../../ui/layout";
import { ZoneWheel } from "../matches/zones";
import { Block } from "./person-view";

function Note({ note }: { note: PlanNote }) {
  return (
    <div className="hz-note">
      {note.zone > 0 ? (
        <span className="mini" aria-hidden="true">
          <ZoneWheel value={note.zone} label={note.title} bare />
        </span>
      ) : (
        <span className="hz-avs">
          {note.people.map((id) => (
            <Avatar key={id} id={id} size="sm" />
          ))}
        </span>
      )}
      <b className="wrap-anywhere">{note.title}</b>
      <small>{note.text}</small>
    </div>
  );
}

function Notes({ title, notes }: { title: string; notes: PlanNote[] }) {
  if (notes.length === 0) return null;
  return (
    <Block title={title}>
      <div className="hz-col gap-5">
        {notes.map((note) => (
          <Note key={`${note.key}${note.people.join()}`} note={note} />
        ))}
      </div>
    </Block>
  );
}

export function PlanView({ match }: { match: string }) {
  const plan = useQuery(read<MatchPlan>(`/matches/${match}/plan`));
  return (
    <Loaded from={plan}>
      {(p) =>
        [p.batting, p.bowling, p.field, p.rivals].every((notes) => notes.length === 0) ? (
          <Empty icon="Clipboard" title={t.analysis.noPlan}>
            {t.analysis.noPlanHelp}
          </Empty>
        ) : (
          <>
            <p className="hz-row gap-2 text-muted type-callout m-0">
              <Icon name="Lock" size={18} />
              {t.analysis.planFrom(p.matches)}
            </p>
            <Notes title={t.analysis.batting} notes={p.batting} />
            <Notes title={t.analysis.bowling} notes={p.bowling} />
            <Notes title={t.analysis.fielding} notes={p.field} />
            <Notes title={t.analysis.rivals} notes={p.rivals} />
          </>
        )
      }
    </Loaded>
  );
}
