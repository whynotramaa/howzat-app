import { queryOptions } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { Crest as CrestSpec } from "../../data/gen/api";
import type { ListAcademyMatchesRow, ListMyMatchesRow } from "../../data/gen/db";
import type { LiveMatch } from "../../data/gen/matches";
import { read } from "../../data/queries";
import { clock, shortDay, shortTitle } from "../../lib/format";
import { wash } from "../../lib/tint";
import { t } from "../../strings.en";
import { Crest } from "../../ui/brand";
import { Badge } from "../../ui/layout";

export type MatchRow = ListAcademyMatchesRow | ListMyMatchesRow;

export const crestOf = (value: unknown) => (value || undefined) as CrestSpec | undefined;

export function StatusBadge({ status }: { status: string }) {
  if (status === "live") return <Badge tone="live">{t.match.status.live}</Badge>;
  if (status === "draft") return <Badge tone="draft">{t.match.status.draft}</Badge>;
  const tone = status === "paused" ? "warn" : status === "ready" ? "info" : "plain";
  return <Badge tone={tone}>{t.match.status[status] ?? status}</Badge>;
}

export function TeamFace({
  name,
  crest,
  score,
  lead,
}: {
  name: string;
  crest?: CrestSpec;
  score?: string;
  lead?: boolean;
}) {
  return (
    <div className="hz-row min-w-0">
      <Crest name={name} crest={crest} size="sm" />
      <span className={`hz-grow hz-trunc${lead ? " font-semibold" : ""}`}>{name}</span>
      {score && <span className="type-figure-lg hz-num">{score}</span>}
    </div>
  );
}

const refreshEvery = 10_000;
const over = ["finished", "confirmed", "abandoned", "walkover", "cancelled"];
export const isOver = (status: string) => over.includes(status);

export function MatchCard({ match }: { match: MatchRow }) {
  const scored = Boolean(match.home_score || match.away_score);
  return (
    <Link to={`/matches/${match.id}`} className="hz-card tap no-underline text-ink">
      <div className="hz-row hz-between mb-3">
        <span className="type-callout text-muted hz-trunc">
          {match.starts_at
            ? `${shortDay(match.starts_at)}, ${clock(match.starts_at)}`
            : t.match.kinds[match.kind]}
        </span>
        <StatusBadge status={match.status} />
      </div>
      <div className="hz-col gap-2">
        <TeamFace
          name={match.home}
          crest={crestOf(match.home_crest)}
          score={scored ? match.home_score : ""}
          lead={match.winner === match.home_id}
        />
        <TeamFace
          name={match.away}
          crest={crestOf(match.away_crest)}
          score={scored ? match.away_score : ""}
          lead={match.winner === match.away_id}
        />
      </div>
      {(match.live_status || match.summary) && (
        <p className="type-callout text-muted mt-3 mb-0">{match.summary || match.live_status}</p>
      )}
    </Link>
  );
}

export const playing = (match: MatchRow) => match.status === "live" || match.status === "paused";

export const comingMatches = (path: string) =>
  queryOptions({
    ...read<MatchRow[]>(path),
    refetchInterval: (query) => query.state.data?.some(playing) && refreshEvery,
  });

function LiveScore({ match }: { match: MatchRow }) {
  return (
    <div className="hz-col gap-2 items-center">
      <StatusBadge status={match.status} />
      <span className="type-score-sm hz-num">{match.home_score || t.common.unknownDash}</span>
      <span className="type-score-sm hz-num">{match.away_score || t.common.unknownDash}</span>
      <span className="type-callout text-muted">{match.live_status}</span>
    </div>
  );
}

function StartTime({ match }: { match: MatchRow }) {
  return (
    <div className="type-callout text-muted">
      {match.starts_at ? shortDay(match.starts_at) : t.match.noDate}
      {match.starts_at && <b className="block type-score-sm text-ink">{clock(match.starts_at)}</b>}
      {t.sports[match.sport]}
    </div>
  );
}

export function MatchTitle({ live, small }: { live: LiveMatch; small?: boolean }) {
  const [home, away] = live.teams;
  return (
    <h1
      className={`hz-h m-0 line-clamp-2 wrap-anywhere ${small ? "type-title-lg" : "type-title-xl"}`}
      aria-label={live.title}
    >
      {shortTitle(live.title, home?.name, away?.name)}
    </h1>
  );
}

export function MatchTicket({ match, children }: { match: MatchRow; children?: ReactNode }) {
  return (
    <div className="hz-ticket">
      <Link
        to={`/matches/${match.id}`}
        className="top hz-score block no-underline text-ink"
        style={wash(crestOf(match.home_crest), crestOf(match.away_crest))}
      >
        <div className="vs mt-0">
          <div className="team">
            <Crest name={match.home} crest={crestOf(match.home_crest)} size="lg" />
            <span className="line-clamp-2 max-w-full wrap-anywhere">{match.home}</span>
          </div>
          {playing(match) ? <LiveScore match={match} /> : <StartTime match={match} />}
          <div className="team">
            <Crest name={match.away} crest={crestOf(match.away_crest)} size="lg" />
            <span className="line-clamp-2 max-w-full wrap-anywhere">{match.away}</span>
          </div>
        </div>
      </Link>
      {children && <div className="bot">{children}</div>}
    </div>
  );
}
