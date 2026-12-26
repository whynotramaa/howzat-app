import { Link } from "@tanstack/react-router";
import type { Fixture, Summary, Team } from "../../data/gen/tournaments";
import { clock, fullDate } from "../../lib/format";
import { t } from "../../strings.en";
import { Crest } from "../../ui/brand";
import { Badge } from "../../ui/layout";
import { crestOf, StatusBadge, TeamFace } from "../matches/bits";

export type Teams = Map<string, Team>;

export function StageBadge({ status }: { status: string }) {
  const tone = { draft: "draft", live: "live", scheduled: "info" }[status] ?? "plain";
  return (
    <Badge tone={tone as "draft" | "live" | "info" | "plain"}>
      {t.cup.stages[status] ?? status}
    </Badge>
  );
}

export const datesOf = ({ starts_on, ends_on }: Pick<Summary, "starts_on" | "ends_on">) =>
  starts_on === ends_on ? fullDate(starts_on) : `${fullDate(starts_on)} - ${fullDate(ends_on)}`;

export function slotName(teams: Teams, team: string, from: string): string {
  const known = teams.get(team);
  if (known) return known.name;
  const [kind, first = 0, second = 0] = from.split(":");
  if (kind === "winner") return t.cup.winnerOf(Number(first), Number(second));
  if (kind === "rank") return t.cup.rankOf(Number(first), Number(second));
  return t.cup.toCome;
}

export const TeamName = ({ team }: { team?: Team }) => (
  <span className="hz-row gap-2 min-w-0">
    <Crest name={team?.name ?? ""} crest={crestOf(team?.crest)} size="sm" />
    <span className="hz-trunc">{team?.name}</span>
  </span>
);

export const linkOf = ({ match_id, match_token }: Fixture) =>
  match_id ? `/matches/${match_id}` : match_token && `/m/${match_token}`;

const hasPlay = (f: Fixture) => Boolean(f.home_score || f.away_score);

export function FixtureCard({
  fixture: f,
  teams,
  zone,
}: {
  fixture: Fixture;
  teams: Teams;
  zone: string;
}) {
  const scored = hasPlay(f);
  const face = (team: string, from: string, score: string) => {
    const known = teams.get(team);
    return known ? (
      <TeamFace
        name={known.name}
        crest={crestOf(known.crest)}
        score={scored ? score : ""}
        lead={f.winner === team}
      />
    ) : (
      <span className="text-muted min-h-9 content-center">{slotName(teams, team, from)}</span>
    );
  };
  const inside = (
    <>
      <div className="hz-row hz-between mb-3 type-callout text-muted">
        <span className="hz-trunc">
          {[f.starts_at && clock(f.starts_at, zone), f.ground, f.group > 0 && t.cup.group(f.group)]
            .filter(Boolean)
            .join(", ")}
        </span>
        {f.status && f.status !== "draft" && <StatusBadge status={f.status} />}
      </div>
      <div className="hz-col gap-2">
        {face(f.home, f.home_from, f.home_score)}
        {face(f.away, f.away_from, f.away_score)}
      </div>
      {(f.summary || f.live_status) && (
        <p className="type-callout text-muted mt-3 mb-0">{f.summary || f.live_status}</p>
      )}
    </>
  );
  const to = linkOf(f);
  return to ? (
    <Link to={to} className="hz-card tap">
      {inside}
    </Link>
  ) : (
    <div className="hz-card">{inside}</div>
  );
}

function Slot({ f, home, teams }: { f: Fixture; home: boolean; teams: Teams }) {
  const team = home ? f.home : f.away;
  const bye = f.outcome === "bye" && !home;
  return (
    <p className={f.winner && f.winner === team ? "w" : ""}>
      {teams.has(team) ? (
        <TeamName team={teams.get(team)} />
      ) : (
        <span>{bye ? t.cup.bye : slotName(teams, team, home ? f.home_from : f.away_from)}</span>
      )}
      {hasPlay(f) && <span className="hz-num">{home ? f.home_score : f.away_score}</span>}
    </p>
  );
}

export function Bracket({ fixtures, teams }: { fixtures: Fixture[]; teams: Teams }) {
  const rounds = Object.values(Object.groupBy(fixtures, (f) => f.round)) as Fixture[][];
  return (
    <section className="hz-scroll" aria-label={t.cup.bracket}>
      <div className="hz-bracket" style={{ "--rounds": rounds.length } as React.CSSProperties}>
        {rounds.map((round) => (
          <div className="r" key={round[0]?.round}>
            {round.map((f) => {
              const to = linkOf(f);
              const slots = (
                <>
                  <Slot f={f} home teams={teams} />
                  <Slot f={f} home={false} teams={teams} />
                </>
              );
              return (
                <div className="c" key={f.id}>
                  {to ? (
                    <Link to={to} className="g">
                      {slots}
                    </Link>
                  ) : (
                    <div className="g">{slots}</div>
                  )}
                </div>
              );
            })}
          </div>
        ))}
      </div>
    </section>
  );
}
