import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { useVoice } from "../../app/info";
import { useAcademy, useMe, usePlace } from "../../app/session";
import type { ListReviewNotesRow } from "../../data/gen/db";
import type { RegisterView, SessionView } from "../../data/gen/schedule";
import { read } from "../../data/queries";
import { clock, firstName, isoDay, longDay } from "../../lib/format";
import { t } from "../../strings.en";
import { IconLink, LinkButton } from "../../ui/controls";
import { Empty, List, Loaded, Page, Row, Tile } from "../../ui/layout";
import { Week } from "../../ui/week";
import { comingMatches, MatchCard, type MatchRow } from "../matches/bits";
import { SessionRow } from "../schedule/session-row";
import { useSessions } from "../schedule/use-sessions";
import { Unsynced } from "../settings/sync";
import { Alerts } from "./alerts";

type Event = { at: string; session?: SessionView; match?: MatchRow };

function useDayOf(sessions: SessionView[] = [], matches: MatchRow[] = [], zone: string) {
  const days = new Map<string, Event[]>();
  const put = (event: Event) => {
    const day = isoDay(new Date(event.at), zone);
    days.set(
      day,
      [...(days.get(day) ?? []), event].sort((a, b) => a.at.localeCompare(b.at)),
    );
  };
  for (const session of sessions) put({ at: session.starts_at, session });
  for (const match of matches) if (match.starts_at) put({ at: match.starts_at, match });
  return days;
}

function ReviewRow() {
  const { path } = useAcademy();
  const notes = useQuery(read<ListReviewNotesRow[]>(`${path}/notes`));
  const waiting = notes.data?.length ?? 0;
  if (waiting === 0) return null;
  return (
    <List>
      <Row
        lead={<Tile name="Mic" />}
        title={t.notes.toReview(waiting)}
        sub={t.notes.reviewHelp}
        to="/notes/review"
      />
    </List>
  );
}

export function Today() {
  const me = useMe();
  const { side } = usePlace();
  const voice = useVoice();
  const { id, path, timezone } = useAcademy();
  const client = useQueryClient();
  const today = isoDay(new Date(), timezone);
  const [day, setDay] = useState(today);
  const sessions = useSessions(id, timezone, today, 14);
  const matches = useQuery(comingMatches(`${path}/matches`));
  const days = useDayOf(sessions.data, matches.data, timezone);
  const live = matches.data?.filter((m) => m.status === "live" || m.status === "paused") ?? [];
  const events = (days.get(day) ?? []).filter((e) => !e.match || !live.includes(e.match));
  const next = sessions.data?.find(
    (s) => s.status !== "cancelled" && isoDay(new Date(s.starts_at), timezone) > day,
  );
  const soon = (days.get(today) ?? []).flatMap((e) => (e.session ? [e.session.id] : [])).join();

  useEffect(() => {
    for (const session of soon.split(",").filter(Boolean))
      void client.prefetchQuery(read<RegisterView>(`${path}/sessions/${session}/attendance`));
  }, [soon, path, client]);

  return (
    <Page
      title={t.nav.today}
      sky="ocean"
      heading={
        <div className="hz-row hz-between mb-5">
          <div className="min-w-0">
            <span className="type-callout text-muted">{longDay(new Date(), timezone)}</span>
            <h1 className="hz-h type-title-xl hz-trunc">
              {t.home.hello(firstName(me.person?.name ?? ""))}
            </h1>
          </div>
          <div className="hz-row gap-2 shrink-0">
            {side === "head" && (
              <IconLink icon="Inbox" label={t.nav.inbox} to="/inbox" dot={me.unread > 0} />
            )}
            <IconLink icon="Settings" label={t.nav.settings} to="/settings" />
          </div>
        </div>
      }
    >
      <Unsynced />
      {live.map((match) => (
        <MatchCard key={match.id} match={match} />
      ))}
      <Week
        label={t.schedule.pickDay}
        first={today}
        days={14}
        value={day}
        onChange={setDay}
        busy={(d) => days.has(d)}
      />
      <Loaded from={sessions} rows={3}>
        {() =>
          events.length === 0 ? (
            <Empty
              icon="Calendar"
              title={day === today ? t.home.freeToday : t.home.freeDay}
              action={
                <LinkButton to="/schedule/new" icon="Plus">
                  {t.schedule.add}
                </LinkButton>
              }
            >
              {next
                ? t.home.nextUp(
                    next.title || t.schedule.training,
                    longDay(next.starts_at, timezone),
                    clock(next.starts_at, timezone),
                  )
                : t.home.freeHelp}
            </Empty>
          ) : (
            <div className="hz-col">
              {events.map(({ session, match }) =>
                session ? (
                  <List key={session.id}>
                    <SessionRow session={session} zone={timezone} staff />
                  </List>
                ) : (
                  match && <MatchCard key={match.id} match={match} />
                ),
              )}
            </div>
          )
        }
      </Loaded>
      {voice && <ReviewRow />}
      <Alerts />
    </Page>
  );
}
