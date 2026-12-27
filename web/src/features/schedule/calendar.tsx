import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { addDays, clock, dayMonth, isoDay, longDay, monthOf, weekday } from "../../lib/format";
import { t } from "../../strings.en";
import { IconButton } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Card, Empty, List, Row, Section } from "../../ui/layout";
import { Filter, hourName, MonthGrid, minutes, WeekGrid } from "../../ui/week-grid";
import { MatchCard } from "../matches/bits";
import { type Entry, type Plan, useAgenda } from "./agenda";
import { SessionRow } from "./session-row";

const weekdayOf = (day: string) => (new Date(`${day}T00:00:00Z`).getUTCDay() + 6) % 7;
const mondayOf = (day: string) => addDays(day, -weekdayOf(day));
const monthStart = (day: string) => `${day.slice(0, 7)}-01`;

function Span({
  title,
  note,
  before,
  after,
  onMove,
}: {
  title: string;
  note: string;
  before: string;
  after: string;
  onMove: (by: number) => void;
}) {
  return (
    <div className="hz-span">
      <IconButton icon="ChevronLeft" label={before} onClick={() => onMove(-1)} />
      <div>
        <b>{title}</b>
        <span>{note}</span>
      </div>
      <IconButton icon="ChevronRight" label={after} onClick={() => onMove(1)} />
    </div>
  );
}

const tally = (entries: Entry[]) => {
  const on = entries.filter((e) => !e.faded);
  return t.schedule.tally(
    on.filter((e) => e.session).length,
    on.filter((e) => e.match).length,
    on.reduce((sum, e) => sum + (e.session ? e.to - e.from : 0), 0),
  );
};

const Item = ({ entry, zone, staff }: { entry: Entry; zone: string; staff: boolean }) =>
  entry.session ? (
    <List>
      <SessionRow session={entry.session} zone={zone} staff={staff} />
    </List>
  ) : (
    entry.match && <MatchCard match={entry.match} />
  );

export function WeekPlan(plan: Plan) {
  const { zone, staff } = plan;
  const navigate = useNavigate();
  const now = new Date();
  const today = isoDay(now, zone);
  const [first, setFirst] = useState(mondayOf(today));
  const [tapped, setTapped] = useState<string>();
  const [only, setOnly] = useState("");
  const { entries, names, off } = useAgenda(plan, first, 7);
  const days = Array.from({ length: 7 }, (_, i) => addDays(first, i));
  const here = entries.filter((e) => days.includes(e.day));
  const next = here.find((e) => !e.over && !e.faded && (!only || e.name === only));
  const picked = here.find((e) => e.id === tapped) ?? next;
  return (
    <>
      <Card>
        <Span
          title={t.schedule.weekOf(dayMonth(first), dayMonth(addDays(first, 6)))}
          note={tally(here)}
          before={t.schedule.weekBefore}
          after={t.schedule.weekAfter}
          onMove={(by) => {
            setFirst(addDays(first, by * 7));
            setTapped(undefined);
          }}
        />
        {here.length === 0 ? (
          <Empty icon="Calendar" title={t.schedule.weekEmpty} />
        ) : (
          <>
            <WeekGrid
              label={t.nav.schedule}
              heads={days.map((day) => ({
                key: day,
                name: weekday(day),
                date: Number(day.slice(8)),
                today: day === today,
                off: off(day),
                add: staff && day >= today ? t.schedule.addOn(longDay(day)) : undefined,
              }))}
              blocks={here.map((e) => ({
                ...e,
                day: days.indexOf(e.day),
                dim: Boolean(only) && e.name !== only,
              }))}
              value={picked?.id}
              now={minutes(clock(now, zone))}
              onPick={setTapped}
              onAdd={(day, minute) =>
                navigate({
                  to: "/schedule/new",
                  search: { day: days[day], from: hourName(minute) } as never,
                })
              }
            />
            <Filter
              label={t.schedule.filter}
              names={names}
              match={t.nav.matches}
              value={only}
              onChange={setOnly}
            />
          </>
        )}
      </Card>
      {picked && (
        <Section title={picked === next ? t.schedule.nextUp : longDay(picked.day)}>
          <Item entry={picked} zone={zone} staff={staff} />
        </Section>
      )}
    </>
  );
}

export function MonthPlan(plan: Plan) {
  const { zone, staff } = plan;
  const today = isoDay(new Date(), zone);
  const [month, setMonth] = useState(monthStart(today));
  const [day, setDay] = useState(today);
  const [only, setOnly] = useState("");
  const first = mondayOf(month);
  const last = addDays(monthStart(addDays(month, 31)), -1);
  const length = weekdayOf(month) + Number(last.slice(8));
  const cells = Math.ceil(length / 7) * 7;
  const { entries, names, off } = useAgenda(plan, first, cells);
  const days = Array.from({ length: cells }, (_, i) => addDays(first, i));
  const inMonth = entries.filter((e) => e.day.startsWith(month.slice(0, 7)));
  const shown = entries.filter((e) => !only || e.name === only);
  const chosen = shown.filter((e) => e.day === day);
  const holiday = off(day);
  return (
    <>
      <Card>
        <Span
          title={monthOf(month)}
          note={tally(inMonth)}
          before={t.schedule.monthBefore}
          after={t.schedule.monthAfter}
          onMove={(by) => {
            const to = monthStart(by > 0 ? addDays(month, 31) : addDays(month, -1));
            setMonth(to);
            setDay(monthStart(today) === to ? today : to);
          }}
        />
        <MonthGrid
          label={monthOf(month)}
          names={days.slice(0, 7).map((d) => weekday(d))}
          value={day}
          onPick={setDay}
          days={days.map((d) => {
            const own = shown.filter((e) => e.day === d);
            return {
              key: d,
              date: Number(d.slice(8)),
              spoken: `${longDay(d)}, ${tally(own)}`,
              outside: !d.startsWith(month.slice(0, 7)),
              today: d === today,
              off: Boolean(off(d)),
              hues: own.filter((e) => !e.faded).map((e) => e.hue),
            };
          })}
        />
        <Filter
          label={t.schedule.filter}
          names={names}
          match={t.nav.matches}
          value={only}
          onChange={setOnly}
        />
      </Card>
      <Section title={longDay(day)}>
        {holiday && (
          <List>
            <Row lead={<Icon name="Sun" />} title={holiday} sub={t.schedule.holiday} />
          </List>
        )}
        {chosen.map((entry) => (
          <Item key={entry.id} entry={entry} zone={zone} staff={staff} />
        ))}
        {!holiday && chosen.length === 0 && <p className="text-muted m-0">{t.schedule.dayEmpty}</p>}
      </Section>
    </>
  );
}
