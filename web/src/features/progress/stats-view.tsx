import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import type { Stat as StatOf } from "../../data/gen/engine";
import type { State } from "../../data/gen/form";
import type { Honour, PersonStats } from "../../data/gen/stats";
import { read } from "../../data/queries";
import { fullDate, shortDay } from "../../lib/format";
import { t } from "../../strings.en";
import { Award } from "../../ui/brand";
import { BarChart } from "../../ui/charts";
import { SelectField } from "../../ui/controls";
import { Card, Empty, List, Loaded, Row, Section, Stat } from "../../ui/layout";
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
        <BarChart
          label={t.form.chart(oldest.map((m) => m.text).join(", "))}
          first={t.form.earlier}
          last={t.form.latest}
          bars={oldest.map((m, i) => ({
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
            <Award />
            <b>{badge.label}</b>
            {fullDate(badge.at)}
          </button>
        ))}
      </div>
      <Sheet title={open?.label ?? ""} open={Boolean(open)} onClose={() => setOpen(undefined)}>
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
            {groupsOf(s.stats).map((group) => (
              <Section key={group} title={group}>
                <Card>
                  <div className="grid grid-cols-3 gap-x-3 gap-y-5">
                    {s.stats
                      .filter((stat) => stat.group === group)
                      .map((stat) => (
                        <Stat
                          key={stat.key}
                          label={stat.label}
                          value={stat.text || t.common.unknownDash}
                        />
                      ))}
                  </div>
                </Card>
              </Section>
            ))}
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
