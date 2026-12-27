import { useState } from "react";
import type { CricketInnings, CricketPitch, PitchCell, PitchMap } from "../../data/gen/engine";
import { t } from "../../strings.en";
import { SelectField } from "../../ui/controls";
import { Ground } from "../../ui/insights";
import { Card, Section } from "../../ui/layout";
import { PitchHeat } from "../../ui/pitch-map";

const all = "all";
type Names = (id: string) => string;

function Who({
  label,
  everyone,
  ids,
  names,
  value,
  onChange,
}: {
  label: string;
  everyone: string;
  ids: string[];
  names: Names;
  value: string;
  onChange: (id: string) => void;
}) {
  return (
    <SelectField
      label={label}
      value={value}
      onChange={onChange}
      options={[
        { value: all, label: everyone },
        ...ids.map((id) => ({ value: id, label: names(id) })),
      ]}
    />
  );
}

function Wheel({ innings, names }: { innings: CricketInnings; names: Names }) {
  const [who, setWho] = useState(all);
  const { shots } = innings;
  const chosen = shots.filter((s) => who === all || s.batter === who);
  const parts = t.zones.map((label, i) => {
    const here = chosen.filter((s) => s.zone === i + 1);
    const runs = here.reduce((sum, s) => sum + s.runs, 0);
    return { label, value: runs, of: 0, text: String(runs), note: t.count.shots(here.length) };
  });
  return (
    <div className="hz-col gap-4">
      <Who
        label={t.match.batter}
        everyone={t.match.allBatters}
        ids={[...new Set(shots.map((s) => s.batter))]}
        names={names}
        value={who}
        onChange={setWho}
      />
      <Ground key={who} label={t.match.wheel} parts={parts} rays={chosen.filter((s) => s.x > 0)} />
    </div>
  );
}

function mapOf(pitches: CricketPitch[]): PitchMap {
  const cells = new Map<string, PitchCell>();
  for (const { length, line, runs, wicket } of pitches) {
    const key = `${length}/${line}`;
    const cell = cells.get(key) ?? {
      length,
      line,
      balls: 0,
      nets: 0,
      runs: 0,
      dots: 0,
      wickets: 0,
    };
    cells.set(key, {
      ...cell,
      balls: cell.balls + 1,
      runs: cell.runs + runs,
      dots: cell.dots + Number(runs === 0),
      wickets: cell.wickets + Number(wicket),
    });
  }
  return {
    balls: pitches.length,
    nets: 0,
    lead: t.pitch.title,
    cells: [...cells.values()],
    spots: pitches.map((pitch) => ({ ...pitch, nets: false })),
  };
}

function Pitches({ pitches, names }: { pitches: CricketPitch[]; names: Names }) {
  const [who, setWho] = useState(all);
  return (
    <div className="hz-col gap-4">
      <Who
        label={t.match.bowler}
        everyone={t.match.allBowlers}
        ids={[...new Set(pitches.map((p) => p.bowler))]}
        names={names}
        value={who}
        onChange={setWho}
      />
      <PitchHeat map={mapOf(pitches.filter((p) => who === all || p.bowler === who))} bowling />
    </div>
  );
}

export function InningsMaps({
  innings,
  names,
  batting,
  bowling,
}: {
  innings: CricketInnings;
  names: Names;
  batting: string;
  bowling: string;
}) {
  const pitches = innings.pitches ?? [];
  return (
    <>
      <Section title={t.match.wheelOf(batting)}>
        <Card>
          {innings.shots.length > 0 ? (
            <Wheel innings={innings} names={names} />
          ) : (
            <p className="text-muted m-0">{t.match.noShots}</p>
          )}
        </Card>
      </Section>
      <Section title={t.match.pitchOf(bowling)}>
        <Card>
          {pitches.length > 0 ? (
            <Pitches pitches={pitches} names={names} />
          ) : (
            <p className="text-muted m-0">{t.match.noPitches}</p>
          )}
        </Card>
      </Section>
    </>
  );
}
