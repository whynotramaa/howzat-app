import { useQuery } from "@tanstack/react-query";
import { useMe, usePlace, useSport } from "../../app/session";
import { answerMatch, answerSession } from "../../data/answers";
import type { Shared } from "../../data/gen/notes";
import type { SessionView } from "../../data/gen/schedule";
import type { PersonStats } from "../../data/gen/stats";
import { read } from "../../data/queries";
import { clock, firstName, isoDay, shortDay } from "../../lib/format";
import { t } from "../../strings.en";
import { IconLink, LinkButton } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Banner, Card, Empty, Loaded, More, Page, Section, Skeleton } from "../../ui/layout";
import { isOver, type MatchRow, MatchTicket } from "../matches/bits";
import { NoteCard } from "../notes/note-card";
import { FormLine } from "../progress/form-line";
import { LivingCard } from "../progress/living-card";
import { AnswerButtons } from "../schedule/answer";
import { useSessions } from "../schedule/use-sessions";
import { PushOffer } from "../settings/push";
import { Unsynced } from "../settings/sync";

function SessionTicket({
  session,
  academy,
  zone,
}: {
  session: SessionView;
  academy: string;
  zone: string;
}) {
  return (
    <div className="hz-ticket">
      <div className="top">
        <div className="hz-row hz-between items-start">
          <div className="min-w-0">
            <span className="type-callout text-muted">{shortDay(session.starts_at, zone)}</span>
            <h2 className="hz-h type-title-lg hz-trunc">{session.title}</h2>
            <span className="text-muted">
              {[session.batch_name, session.ground_name].filter(Boolean).join(", ")}
            </span>
          </div>
          <b className="type-score-sm">{clock(session.starts_at, zone)}</b>
        </div>
      </div>
      <div className="bot">
        <AnswerButtons
          answer={session.answer}
          onAnswer={(answer) => answerSession(academy, session.id, answer)}
        />
      </div>
    </div>
  );
}

const soon = (at: string) => new Date(at).getTime() > Date.now() - 60 * 60 * 1000;

function NextUp() {
  const { academy } = usePlace();
  const zone = academy?.timezone ?? "";
  const matches = useQuery(read<MatchRow[]>("/matches"));
  const sessions = useSessions(academy?.id, zone, isoDay(new Date(), zone), 14);
  if (matches.isPending || (academy && sessions.isPending)) return <Skeleton rows={2} />;
  const live = matches.data?.find((m) => m.status === "live" || m.status === "paused");
  if (live) return <MatchTicket match={live} />;
  const match = matches.data?.find((m) => !isOver(m.status) && m.starts_at && soon(m.starts_at));
  const session = sessions.data?.find((s) => s.status !== "cancelled" && soon(s.starts_at));
  if (match && (!session || match.starts_at < session.starts_at))
    return (
      <MatchTicket match={match}>
        <AnswerButtons answer={match.answer} onAnswer={(a) => answerMatch(match.id, a)} />
      </MatchTicket>
    );
  if (session && academy)
    return <SessionTicket session={session} academy={academy.id} zone={zone} />;
  return (
    <Card>
      <Empty
        icon="Calendar"
        title={t.home.nothing}
        action={
          academy ? undefined : (
            <LinkButton to="/matches/new" kind="primary" icon="Plus">
              {t.match.newFriendly}
            </LinkButton>
          )
        }
      >
        {academy ? t.home.nothingHelp : t.home.soloHelp}
      </Empty>
    </Card>
  );
}

export function PlayerHome() {
  const me = useMe();
  const { academy } = usePlace();
  const sport = useSport();
  const notes = useQuery(read<Shared[]>("/me/notes"));
  const stats = useQuery(read<PersonStats>(`/me/stats/${sport}`));
  const latest = notes.data?.[0];
  const answered = useSessions(academy?.id, academy?.timezone ?? "", isoDay(new Date()), 14);
  const name = me.person?.name ?? "";
  return (
    <Page
      title={t.nav.home}
      sky="ember"
      heading={
        <div className="hz-row hz-between mb-5">
          <h1 className="hz-h type-title-xl hz-trunc">{t.home.hello(firstName(name))}</h1>
          <IconLink icon="Settings" label={t.nav.settings} to="/settings" />
        </div>
      }
    >
      <Unsynced />
      {me.joining.map((ask) => (
        <Banner key={ask.id} icon="Clock">
          {t.home.waiting(ask.academy_name)}
        </Banner>
      ))}
      <NextUp />
      {answered.data?.some((s) => s.answer) && <PushOffer reason={t.push.afterAnswer} />}
      {latest && (
        <Section title={t.home.latestNote} action={<More to="/notes">{t.common.seeAll}</More>}>
          <NoteCard note={latest} />
        </Section>
      )}
      <Loaded from={stats}>
        {(s) => (
          <>
            <FormLine form={s.form} />
            <Section title={t.card.title} action={<More to="/progress">{t.home.allStats}</More>}>
              {s.card.matches === 0 ? (
                <Empty icon="CircleUser" title={t.card.locked(s.card.needed)}>
                  {t.card.empty}
                </Empty>
              ) : (
                <LivingCard
                  card={s.card}
                  holder={{
                    id: me.person?.id ?? "",
                    name,
                    minor: me.minor,
                    role: s.role,
                    academy: academy?.name,
                    crest: academy?.crest,
                  }}
                />
              )}
            </Section>
          </>
        )}
      </Loaded>
      {academy && (
        <More to="/schedule">
          <Icon name="Calendar" />
          <span className="ml-2">{t.home.fullSchedule}</span>
        </More>
      )}
    </Page>
  );
}
