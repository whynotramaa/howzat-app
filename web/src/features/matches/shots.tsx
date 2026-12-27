import { useState } from "react";
import type { CricketInnings } from "../../data/gen/engine";
import { t } from "../../strings.en";
import { SelectField } from "../../ui/controls";
import { Ground } from "../../ui/insights";
import { Card, Section } from "../../ui/layout";

const all = "all";

export function ShotMap({
  innings,
  names,
}: {
  innings: CricketInnings;
  names: (id: string) => string;
}) {
  const [who, setWho] = useState(all);
  const { shots } = innings;
  const batters = [...new Set(shots.map((s) => s.batter))];
  const bowlers = [...new Set(shots.map((s) => s.bowler))];
  const chosen = shots.filter((s) => who === all || s.batter === who || s.bowler === who);
  const parts = t.zones.map((label, i) => {
    const here = chosen.filter((s) => s.zone === i + 1);
    const runs = here.reduce((sum, s) => sum + s.runs, 0);
    return { label, value: runs, of: 0, text: String(runs), note: t.count.shots(here.length) };
  });
  return (
    <Section title={t.match.wheel}>
      <Card>
        <SelectField
          label={t.insights.show}
          value={who}
          onChange={setWho}
          options={[
            { value: all, label: t.insights.everyone },
            ...batters.map((id) => ({ value: id, label: t.match.shotsBy(names(id)) })),
            ...bowlers.map((id) => ({ value: id, label: t.match.shotsOff(names(id)) })),
          ]}
        />
        <Ground key={who} label={t.match.wheel} parts={parts} against={bowlers.includes(who)} />
      </Card>
    </Section>
  );
}
