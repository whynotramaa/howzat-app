import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { usePlace } from "../../app/session";
import { answerSession } from "../../data/answers";
import type { Holiday } from "../../data/gen/db";
import type { SessionView } from "../../data/gen/schedule";
import { read } from "../../data/queries";
import { addDays, isoDay, longDay } from "../../lib/format";
import { t } from "../../strings.en";
import { Button, LinkButton, Segmented } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Empty, List, Loaded, Page, Row, Section } from "../../ui/layout";
import { MatchCard, type MatchRow } from "../matches/bits";
import { AnswerButtons } from "./answer";
import { MonthPlan, WeekPlan } from "./calendar";
import { SessionRow } from "./session-row";
import { useSessions } from "./use-sessions";

const step = 14;
const viewKey = "howzat-schedule";
type Look = "week" | "month" | "list";
const looks: Look[] = ["week", "month", "list"];

function Answerable({
  session,
  academy,
  zone,
}: {
  session: SessionView;
  academy: string;
  zone: string;
}) {
  const open = session.status !== "cancelled" && new Date(session.starts_at) > new Date();
  return (
    <div className="hz-list">
      <SessionRow session={session} zone={zone} staff={false} />
      {open && (
        <div className="px-4 pb-4">
          <AnswerButtons
            answer={session.answer}
            onAnswer={(answer) => answerSession(academy, session.id, answer)}
          />
        </div>
      )}
      {session.cancel_reason && (
        <p className="type-callout text-muted px-4 pb-4 m-0">{session.cancel_reason}</p>
      )}
    </div>
  );
}

export function Schedule() {
  const { academy, side } = usePlace();
  const zone = academy?.timezone ?? "";
  const [days, setDays] = useState(step);
  const [look, setLook] = useState<Look>(
    () => looks.find((look) => look === localStorage.getItem(viewKey)) ?? "week",
  );
  const show = (next: Look) => {
    localStorage.setItem(viewKey, next);
    setLook(next);
  };
  const today = isoDay(new Date(), zone);
  const last = addDays(today, days);
  const staff = side !== "player";
  const path = `/academies/${academy?.id}`;
  const sessions = useSessions(academy?.id, zone, today, days);
  const matches = useQuery(read<MatchRow[]>(academy ? `${path}/matches` : "/matches"));
  const holidays = useQuery({ ...read<Holiday[]>(`${path}/holidays`), enabled: Boolean(academy) });
  const plan = { academy: academy?.id, zone, matches: matches.data ?? [], staff };
  const inside = (day: string) => day >= today && day < last;
  const byDay = new Map<string, { sessions: SessionView[]; matches: MatchRow[]; off: string }>();
  const at = (day: string) => {
    const found = byDay.get(day) ?? { sessions: [], matches: [], off: "" };
    byDay.set(day, found);
    return found;
  };
  for (const s of sessions.data ?? []) at(isoDay(new Date(s.starts_at), zone)).sessions.push(s);
  for (const m of matches.data ?? []) {
    const day = m.starts_at && isoDay(new Date(m.starts_at), zone);
    if (day && inside(day)) at(day).matches.push(m);
  }
  for (const h of holidays.data ?? []) if (inside(h.day)) at(h.day).off = h.name;
  const order = [...byDay.keys()].sort();
  return (
    <Page
      title={t.nav.schedule}
      back="/"
      actions={
        staff && (
          <>
            <LinkButton to="/plans" size="sm">
              {t.plans.short}
            </LinkButton>
            <LinkButton to="/schedule/new" kind="primary" size="sm" icon="Plus">
              {t.common.add}
            </LinkButton>
          </>
        )
      }
    >
      <Segmented
        label={t.schedule.view}
        value={look}
        onChange={show}
        options={[
          { value: "week", label: t.schedule.asWeek },
          { value: "month", label: t.schedule.asMonth },
          { value: "list", label: t.schedule.asList },
        ]}
      />
      <Loaded<unknown> from={academy ? sessions : matches}>
        {() =>
          look === "week" ? (
            <WeekPlan {...plan} />
          ) : look === "month" ? (
            <MonthPlan {...plan} />
          ) : (
            <>
              {order.length === 0 && <Empty icon="Calendar" title={t.schedule.empty} />}
              {order.map((day) => (
                <Section key={day} title={longDay(day)}>
                  {at(day).off && (
                    <List>
                      <Row
                        lead={<Icon name="Sun" />}
                        title={at(day).off}
                        sub={t.schedule.holiday}
                      />
                    </List>
                  )}
                  {at(day).sessions.map((session) =>
                    staff || !academy ? (
                      <List key={session.id}>
                        <SessionRow session={session} zone={zone} staff />
                      </List>
                    ) : (
                      <Answerable
                        key={session.id}
                        session={session}
                        academy={academy.id}
                        zone={zone}
                      />
                    ),
                  )}
                  {at(day).matches.map((match) => (
                    <MatchCard key={match.id} match={match} />
                  ))}
                </Section>
              ))}
              {days < 84 && (
                <Button full onClick={() => setDays(days + step)}>
                  {t.schedule.later}
                </Button>
              )}
            </>
          )
        }
      </Loaded>
    </Page>
  );
}
