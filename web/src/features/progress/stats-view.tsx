import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import type { Stat as StatOf } from "../../data/gen/engine";
import type { State } from "../../data/gen/form";
import type { Honour, PersonStats } from "../../data/gen/stats";
import { read } from "../../data/queries";
import { fullDate, shortDay } from "../../lib/format";
import { t } from "../../strings.en";
import { FormChart } from "../../ui/charts";
import { Chips, SelectField } from "../../ui/controls";
import { Insight } from "../../ui/insights";
import { Card, Empty, List, Loaded, Row, Section, Stat } from "../../ui/layout";
import { Medal } from "../../ui/medal";
import { Sheet } from "../../ui/overlay";
import type { Subject } from "./subject";

function Form({ form, mine }: { form: State; mine: boolean }) {
  if (form.matches.length === 0) return null;
  const oldest = [...form.matches].reverse();
  const recent = Math.min(5, oldest.length);
  const said =
    form.status === "measured" && !mine
      ? t.form.measured(form.label, form.recent, form.before)
      : form.status === "not_enough"
        ? t.form.notEnough(form.needed - form.played)
        : form.label;
  return (
    <Section title={t.form.title}>
      <Card>
        <p className={`m-0 mb-3 ${form.dip ? "text-warn font-semibold" : "text-muted"}`}>{said}</p>
        <FormChart
          label={t.form.chart(oldest.map((m) => m.text).join(", "))}
          first={t.form.earlier}
          last={t.form.latest}
          marks={oldest.map((m, i) => ({
            key: m.match_id,
            value: m.value,
            text: m.text,
            title: m.title,
            recent: i >= oldest.length - recent,
          }))}
        />
      </Card>
    </Section>
  );
}

function Badges({ badges }: { badges: Honour[] }) {
  const [open, setOpen] = useState<Honour>();
  if (badges.length === 0) return null;
  return (
    <Section title={t.stats.badges}>
      <div className="flex flex-wrap gap-4">
        {badges.map((badge) => (
          <button key={badge.key} type="button" className="hz-award" onClick={() => setOpen(badge)}>
            <Medal kind={badge.key} />
            <b>{badge.label}</b>
            {fullDate(badge.at)}
          </button>
        ))}
      </div>
      <Sheet title={open?.label ?? ""} open={Boolean(open)} onClose={() => setOpen(undefined)}>
        {open && (
          <div className="hz-award big pop mx-auto mb-5">
            <Medal kind={open.key} />
          </div>
        )}
        {open && (
          <List>
            <Row to={`/matches/${open.match_id}`} title={open.match} sub={fullDate(open.at)} />
          </List>
        )}
      </Sheet>
    </Section>
  );
}

export const groupsOf = (stats: StatOf[]) => [...new Set(stats.map((s) => s.group))];

const career = "Career";
const bowling = "Bowling";

function Numbers({ stats }: { stats: PersonStats }) {
  const groups = groupsOf(stats.stats).filter((group) => group !== career);
  const first = stats.role === "bowler" && groups.includes(bowling) ? bowling : (groups[0] ?? "");
  const [part, setPart] = useState(first);
  const show = (list: StatOf[]) =>
    list.map((stat) => (
      <Stat key={stat.key} label={stat.label} value={stat.text || t.common.unknownDash} />
    ));
  const cells = (group: string) => {
    const list = stats.stats.filter((stat) => stat.group === group);
    const more = list.slice(3);
    return (
      <Card>
        {more.length > 0 && <div className="hz-stats lead">{show(list.slice(0, 3))}</div>}
        <div className="hz-stats">{show(more.length > 0 ? more : list)}</div>
      </Card>
    );
  };
  const drawn = (group: string) =>
    stats.charts
      .filter((chart) => chart.group === group)
      .map((chart) => <Insight key={chart.key} chart={chart} />);
  return (
    <>
      {drawn(career)}
      {cells(career)}
      <Chips
        even
        label={t.insights.part}
        value={part}
        onChange={setPart}
        options={groups.map((group) => ({ value: group, label: group }))}
      />
      {cells(part)}
      {drawn(part)}
    </>
  );
}

export function StatsView({ subject }: { subject: Subject }) {
  const [scope, setScope] = useState("career");
  const stats = useQuery(read<PersonStats>(`${subject.stats}?scope=${scope}`));
  return (
    <Loaded from={stats}>
      {(s) =>
        s.scopes.length === 0 ? (
          <Empty icon="ChartBar" title={t.stats.empty}>
            {t.stats.emptyHelp}
          </Empty>
        ) : (
          <>
            <SelectField
              label={t.stats.show}
              value={scope}
              onChange={setScope}
              options={s.scopes.map((x) => ({
                value: x.key,
                label: `${x.label} (${t.count.matches(x.matches)})`,
              }))}
            />
            <Form form={s.form} mine={subject.mine} />
            <Numbers stats={s} />
            {s.bests.length > 0 && (
              <Section title={t.stats.bests}>
                <List>
                  {s.bests.map((best) => (
                    <Row
                      key={best.key}
                      to={`/matches/${best.match_id}`}
                      title={best.label}
                      sub={`${best.match}, ${fullDate(best.at)}`}
                      end={<b className="type-figure-lg">{best.value}</b>}
                    />
                  ))}
                </List>
              </Section>
            )}
            <Badges badges={s.badges} />
            {s.matches.length > 0 && (
              <Section title={t.stats.matches}>
                <List>
                  {s.matches.map((m) => (
                    <Row
                      key={m.match_id}
                      to={`/matches/${m.match_id}`}
                      title={m.title}
                      sub={`${shortDay(m.played_at)}, ${t.match.kinds[m.kind]}`}
                      end={<span className="type-figure">{m.text}</span>}
                    />
                  ))}
                </List>
              </Section>
            )}
          </>
        )
      }
    </Loaded>
  );
}
