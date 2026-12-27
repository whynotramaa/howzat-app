import { useQuery } from "@tanstack/react-query";
import type { Holiday } from "../../data/gen/db";
import type { SessionView } from "../../data/gen/schedule";
import { read } from "../../data/queries";
import { clock, isoDay, shortDay } from "../../lib/format";
import { t } from "../../strings.en";
import { minutes, shortLabels } from "../../ui/week-grid";
import type { MatchRow } from "../matches/bits";
import { useSessions } from "./use-sessions";

const midnight = 24 * 60;
const matchLasts = 120;
const shortest = 30;

export type Entry = {
  id: string;
  day: string;
  from: number;
  to: number;
  name: string;
  label: string;
  spoken: string;
  hue: number;
  faded: boolean;
  done: boolean;
  over: boolean;
  session?: SessionView;
  match?: MatchRow;
};

export type Plan = { academy?: string; zone: string; matches: MatchRow[]; staff: boolean };

export function useAgenda({ academy, zone, matches }: Plan, first: string, days: number) {
  const sessions = useSessions(academy, zone, first, days);
  const holidays = useQuery({
    ...read<Holiday[]>(`/academies/${academy}/holidays`),
    enabled: Boolean(academy),
  });
  const own = sessions.data ?? [];
  const names = [...new Set(own.map((s) => s.batch_name))].sort();
  const short = shortLabels(names);
  const now = new Date();
  const minuteOf = (at: string) => minutes(clock(at, zone));
  const entries: Entry[] = own.map((s) => {
    const from = minuteOf(s.starts_at);
    const to = minuteOf(s.ends_at);
    return {
      id: s.id,
      day: isoDay(new Date(s.starts_at), zone),
      from,
      to: Math.max(to > from ? to : midnight, from + shortest),
      name: s.batch_name,
      label: short.get(s.batch_name) ?? "",
      spoken: [s.batch_name, shortDay(s.starts_at, zone), clock(s.starts_at, zone)].join(", "),
      hue: names.indexOf(s.batch_name),
      faded: s.status === "cancelled",
      done: Boolean(s.attendance_at),
      over: new Date(s.ends_at) < now,
      session: s,
    };
  });
  for (const m of matches) {
    if (!m.starts_at) continue;
    const from = minuteOf(m.starts_at);
    entries.push({
      id: m.id,
      day: isoDay(new Date(m.starts_at), zone),
      from,
      to: Math.min(from + matchLasts, midnight),
      name: t.nav.matches,
      label: t.schedule.matchShort,
      spoken: [m.title || t.match.one, shortDay(m.starts_at, zone)].join(", "),
      hue: -1,
      faded: m.status === "cancelled",
      done: false,
      over: new Date(m.starts_at) < now,
      match: m,
    });
  }
  const played = entries.some((e) => e.match);
  return {
    entries: entries.toSorted((a, b) => a.day.localeCompare(b.day) || a.from - b.from),
    names: played ? [...names, t.nav.matches] : names,
    off: (day: string) => holidays.data?.find((h) => h.day === day)?.name,
  };
}
