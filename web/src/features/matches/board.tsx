import { lazy, type ReactNode, Suspense, useState } from "react";
import type {
  BasketballState,
  CricketBatter,
  CricketInnings,
  CricketState,
  FootballState,
  Moment,
  Player,
  Snapshot,
  Team,
  VolleyballState,
} from "../../data/gen/engine";
import type { LiveMatch } from "../../data/gen/matches";
import { countDown, countUp, useNow } from "../../lib/clock";
import { shortDay, clock as timeOfDay } from "../../lib/format";
import { wash } from "../../lib/tint";
import { t } from "../../strings.en";
import { Crest } from "../../ui/brand";
import { Segmented } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import { Card, Empty, List, Row, Section } from "../../ui/layout";
import { crestOf, StatusBadge } from "./bits";
import { Burst } from "./burst";
import { MarkKey, OverMarks } from "./marks";

const InningsMaps = lazy(() => import("./shots").then((m) => ({ default: m.InningsMaps })));

type Names = (id: string) => string;

const namesIn = (lineups: Team[]): Names => {
  const all = new Map(lineups.flatMap((team) => team.players).map((p) => [p.id, p.name]));
  return (id) => all.get(id) ?? "";
};

function Ticking({ snapshot }: { snapshot: Snapshot }) {
  const { clock } = snapshot.state as FootballState | BasketballState;
  const now = useNow(clock.running);
  if (!clock.open) return null;
  return (
    <span className="hz-num type-figure-lg block">
      {snapshot.sport === "basketball" ? countDown(clock, now) : countUp(clock, now)}
    </span>
  );
}

export function ScoreTop({ live }: { live: LiveMatch }) {
  const { snapshot } = live;
  const [home, away] = live.teams;
  const played = snapshot && snapshot.seq > 0;
  const timed = snapshot && (snapshot.sport === "football" || snapshot.sport === "basketball");
  const side = (at: number) => {
    const team = live.teams[at];
    const detail = played && snapshot.board.teams[at]?.detail;
    return (
      <div className="team">
        <Crest name={team?.name ?? ""} crest={crestOf(team?.crest)} size="lg" />
        <span className="line-clamp-3 max-w-full wrap-anywhere">{team?.name}</span>
        {detail && <span className="hz-mono text-muted text-sm">{detail}</span>}
      </div>
    );
  };
  return (
    <section
      className="hz-score"
      style={wash(crestOf(home?.crest), crestOf(away?.crest))}
      aria-label={t.match.score}
    >
      <Burst snapshot={snapshot} />
      <div className="hz-row hz-between">
        <span className="type-callout text-muted">
          {[t.sports[live.sport], t.match.kinds[live.kind]].join(", ")}
        </span>
        <StatusBadge status={live.status} />
      </div>
      <div className="vs">
        {side(0)}
        <div>
          {played ? (
            <div className={live.sport === "cricket" ? "type-score-sm" : "big"} aria-live="polite">
              <span className="hz-num">{snapshot.board.teams[0]?.score}</span>
              {live.sport === "cricket" ? (
                <span className="block text-muted type-callout">{t.common.versus}</span>
              ) : (
                <i />
              )}
              <span className="hz-num">{snapshot.board.teams[1]?.score}</span>
            </div>
          ) : (
            <span className="type-callout text-muted">
              {live.starts_at ? shortDay(live.starts_at) : t.match.noDate}
              {live.starts_at && (
                <b className="block type-score-sm text-ink">{timeOfDay(live.starts_at)}</b>
              )}
            </span>
          )}
          {played && timed && <Ticking snapshot={snapshot} />}
        </div>
        {side(1)}
      </div>
      {played && (
        <p className="text-center mt-4 mb-0 font-semibold">
          {live.summary || snapshot.board.status}
        </p>
      )}
    </section>
  );
}

export function LiveBoard({ live }: { live: LiveMatch }) {
  const { snapshot } = live;
  if (!snapshot || snapshot.seq === 0) return <Empty icon="Whistle" title={t.match.notStarted} />;
  const names = namesIn(snapshot.state.lineups);
  switch (snapshot.sport) {
    case "cricket":
      return <Cricket state={snapshot.state as CricketState} names={names} />;
    case "football":
      return <Football state={snapshot.state as FootballState} names={names} />;
    case "basketball":
      return <Basketball state={snapshot.state as BasketballState} names={names} />;
    default:
      return <Volleyball state={snapshot.state as VolleyballState} names={names} />;
  }
}

type Column = [head: string, title: string, value: (id: string) => ReactNode];

function Figures({
  title,
  ids,
  names,
  columns,
  sub,
}: {
  title: string;
  ids: string[];
  names: Names;
  columns: Column[];
  sub?: (id: string) => string;
}) {
  return (
    <div className="overflow-x-auto" tabIndex={-1}>
      <table className="hz-table">
        <thead>
          <tr>
            <th scope="col">{title}</th>
            {columns.map(([head, full]) => (
              <th key={head} scope="col" title={full} aria-label={full}>
                {head}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {ids.map((id) => (
            <tr key={id}>
              <td className="nm whitespace-normal wrap-anywhere">
                {names(id)}
                {sub && (
                  <span className="block type-caption text-muted font-normal">{sub(id)}</span>
                )}
              </td>
              {columns.map(([head, , value]) => (
                <td key={head}>{value(id)}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function howOut(batter: CricketBatter, names: Names): string {
  if (!batter.out) return batter.hurt ? t.scoring.wasHurt : t.match.notOut;
  const how = t.scoring.outs[batter.how_out] ?? t.match.outs[batter.how_out] ?? batter.how_out;
  return [
    how,
    batter.fielder && names(batter.fielder),
    batter.bowler && t.match.by(names(batter.bowler)),
  ]
    .filter(Boolean)
    .join(", ");
}

const rate = (runs: number, balls: number, per: number) =>
  balls === 0 ? t.common.unknownDash : ((runs * per) / balls).toFixed(per === 100 ? 0 : 1);

function Innings({
  innings,
  state,
  names,
}: {
  innings: CricketInnings;
  state: CricketState;
  names: Names;
}) {
  const per = state.rules.balls_per_over;
  const over = (balls: number) => `${Math.floor(balls / per)}.${balls % per}`;
  const batters = new Map(innings.batters.map((b) => [b.id, b]));
  const bowlers = new Map(innings.bowlers.map((b) => [b.id, b]));
  const bat = (id: string) => batters.get(id) as CricketBatter;
  const bowl = (id: string) => bowlers.get(id) as CricketInnings["bowlers"][number];
  const field = (id: string) =>
    innings.fielders.find((f) => f.id === id) as CricketInnings["fielders"][number];
  const { extras } = innings;
  const extra = Object.values(extras).reduce((sum, n) => sum + n, 0);
  return (
    <>
      {!innings.closed && innings.this_over.length > 0 && (
        <Card>
          <div className="hz-label mb-2">{t.match.thisOver}</div>
          <OverMarks marks={innings.this_over} balls={per} fresh />
          <MarkKey />
        </Card>
      )}
      <Card>
        <Figures
          title={t.match.batting}
          ids={innings.batters.map((b) => b.id)}
          names={names}
          sub={(id) => howOut(bat(id), names)}
          columns={[
            ["R", t.scoring.runs, (id) => <b>{bat(id).runs}</b>],
            ["B", t.match.balls, (id) => bat(id).balls],
            ["4s", t.match.fours, (id) => bat(id).fours],
            ["6s", t.match.sixes, (id) => bat(id).sixes],
            ["SR", t.match.strikeRate, (id) => rate(bat(id).runs, bat(id).balls, 100)],
          ]}
        />
        <p className="text-muted type-callout mt-3 mb-0">
          {t.match.extras(extra, extras.wides, extras.no_balls, extras.byes, extras.leg_byes)}
        </p>
      </Card>
      <Card>
        <Figures
          title={t.match.bowling}
          ids={innings.bowlers.map((b) => b.id)}
          names={names}
          columns={[
            ["O", t.scoring.overs, (id) => over(bowl(id).balls)],
            ["M", t.match.maidens, (id) => bowl(id).maidens],
            ["R", t.scoring.runs, (id) => bowl(id).runs],
            ["W", t.match.wickets, (id) => <b>{bowl(id).wickets}</b>],
            ["Econ", t.match.economy, (id) => rate(bowl(id).runs, bowl(id).balls, per)],
          ]}
        />
      </Card>
      {innings.falls.length > 0 && (
        <Section title={t.match.falls}>
          <List>
            {innings.falls.map((fall) => (
              <Row
                key={fall.wicket}
                title={names(fall.batter)}
                sub={t.match.over(fall.over)}
                end={<span className="hz-mono">{`${fall.runs}/${fall.wicket}`}</span>}
              />
            ))}
          </List>
        </Section>
      )}
      {innings.fielders.length > 0 && (
        <Card>
          <Figures
            title={t.match.fielding}
            ids={innings.fielders.map((f) => f.id)}
            names={names}
            columns={[
              ["C", t.match.catches, (id) => field(id).catches],
              ["RO", t.match.runOuts, (id) => field(id).run_outs],
              ["St", t.match.stumpings, (id) => field(id).stumpings],
              ["Drop", t.match.dropped, (id) => field(id).dropped],
            ]}
          />
        </Card>
      )}
      <Suspense>
        <InningsMaps
          innings={innings}
          names={names}
          batting={state.lineups[innings.batting]?.name ?? ""}
          bowling={state.lineups[1 - innings.batting]?.name ?? ""}
        />
      </Suspense>
    </>
  );
}

function Cricket({ state, names }: { state: CricketState; names: Names }) {
  const latest = state.innings.length - 1;
  const [chosen, setChosen] = useState<string>();
  const at = chosen === undefined ? latest : Number(chosen);
  const innings = state.innings[at];
  const toss = state.toss;
  const winner = state.lineups.find((team) => team.id === toss?.winner)?.name;
  return (
    <>
      {toss && winner && (
        <p className="text-muted m-0">{t.match.tossLine(winner, toss.decision === "bat")}</p>
      )}
      {latest > 0 && (
        <Segmented
          label={t.match.innings}
          value={String(at)}
          onChange={setChosen}
          options={state.innings.map((x, i) => ({
            value: String(i),
            label: x.super_over
              ? t.match.superOver
              : (state.lineups[x.batting]?.name ?? String(i + 1)),
          }))}
        />
      )}
      {innings && <Innings key={at} innings={innings} state={state} names={names} />}
      {state.subs?.length > 0 && (
        <Section title={t.match.subsTitle}>
          <List>
            {state.subs.map((sub) => (
              <Row
                key={sub.on}
                lead={<Icon name="ArrowLeftRight" />}
                title={t.match.onFor(names(sub.on), names(sub.off))}
                sub={[state.lineups[sub.team]?.name, sub.injury && t.match.subInjury]
                  .filter(Boolean)
                  .join(", ")}
                end={<span className="hz-mono text-muted">{t.match.subOver(sub.over)}</span>}
              />
            ))}
          </List>
        </Section>
      )}
    </>
  );
}

function Compare({ rows }: { rows: [label: string, home: number, away: number][] }) {
  return (
    <Card>
      <div className="hz-cmp">
        {rows.map(([label, home, away]) => (
          <div key={label} className="contents">
            <span>{home}</span>
            <span>{label}</span>
            <span>{away}</span>
            <span className="bars" aria-hidden="true">
              <i style={{ flexGrow: home || (away ? 0 : 1) }} />
              <i style={{ flexGrow: away || (home ? 0 : 1) }} />
            </span>
          </div>
        ))}
      </div>
    </Card>
  );
}

const glyphs: Record<string, IconName> = {
  goal: "Football",
  card: "Card",
  substitution: "ArrowLeftRight",
  penalty_missed: "CircleX",
  fouled_out: "UserMinus",
};

function Timeline({
  title,
  moments,
  names,
  lineups,
}: {
  title: string;
  moments: Moment[];
  names: Names;
  lineups: Team[];
}) {
  if (moments.length === 0) return null;
  const say = ({ kind, detail, player }: Moment) => {
    if (kind === "substitution") return t.match.onFor(names(player), names(detail));
    return names(player) || t.match.unnamed;
  };
  return (
    <Section title={title}>
      <List>
        {moments.toReversed().map((moment) => (
          <Row
            key={moment.event_id}
            lead={<Icon name={glyphs[moment.kind] ?? "CircleDot"} />}
            title={say(moment)}
            sub={[
              t.match.moments[`${moment.kind}.${moment.detail}`] ?? t.match.moments[moment.kind],
              lineups.find((team) => team.id === moment.team_id)?.name,
            ]
              .filter(Boolean)
              .join(", ")}
            end={<span className="hz-mono text-muted">{moment.clock}</span>}
          />
        ))}
      </List>
    </Section>
  );
}

type Stats = { [key: string]: { [key: string]: number } };

const sum = (team: Team | undefined, stats: Stats, key: string) =>
  (team?.players ?? []).reduce((total, p) => total + (stats[p.id]?.[key] ?? 0), 0);

const versus = (lineups: Team[], stats: Stats, keys: string[]) =>
  keys.map((key): [string, number, number] => [
    t.match.stats[key] ?? key,
    sum(lineups[0], stats, key),
    sum(lineups[1], stats, key),
  ]);

const lasting = (lineups: Team[], stats: Stats) =>
  lineups.map((team) => ({ ...team, players: team.players.filter((p) => stats[p.id]) }));

function Football({ state, names }: { state: FootballState; names: Names }) {
  const [shots, target, fouls, offsides, saves] = versus(state.lineups, state.stats, [
    "shots",
    "shots_on_target",
    "fouls",
    "offsides",
    "saves",
  ]) as [string, number, number][] & [never, never, never, never, never];
  return (
    <>
      {state.kicks.length > 0 && (
        <Section title={t.scoring.shootout}>
          <List>
            {state.kicks.map((kick, i) => (
              <Row
                key={`${kick.player}${i}`}
                lead={<Icon name={kick.scored ? "CircleCheck" : "CircleX"} />}
                title={names(kick.player)}
                sub={kick.scored ? t.scoring.outcomes.scored : t.scoring.outcomes.missed}
              />
            ))}
          </List>
        </Section>
      )}
      <Timeline
        title={t.match.timeline}
        moments={state.moments}
        names={names}
        lineups={state.lineups}
      />
      <Compare
        rows={[
          shots,
          target,
          [t.match.stats.corners ?? "", state.corners[0] ?? 0, state.corners[1] ?? 0],
          fouls,
          offsides,
          saves,
        ]}
      />
    </>
  );
}

function BoxScore({
  lineups,
  stats,
  names,
  columns,
}: {
  lineups: Team[];
  stats: Stats;
  names: Names;
  columns: [head: string, key: string, of?: string][];
}) {
  const value = (id: string, key: string) => stats[id]?.[key] ?? 0;
  return lasting(lineups, stats)
    .filter((team) => team.players.length > 0)
    .map((team) => (
      <Card key={team.id}>
        <Figures
          title={team.name}
          ids={team.players.map((p) => p.id)}
          names={names}
          columns={columns.map(([head, key, of]) => [
            head,
            t.match.stats[key] ?? key,
            (id) => (of ? `${value(id, key)}/${value(id, of)}` : value(id, key)),
          ])}
        />
      </Card>
    ));
}

function Basketball({ state, names }: { state: BasketballState; names: Names }) {
  return (
    <>
      <Compare
        rows={versus(state.lineups, state.stats, [
          "rebounds",
          "assists",
          "steals",
          "blocks",
          "turnovers",
          "fouls",
        ])}
      />
      <BoxScore
        lineups={state.lineups}
        stats={state.stats}
        names={names}
        columns={[
          ["Pts", "points"],
          ["Reb", "rebounds"],
          ["Ast", "assists"],
          ["FG", "fg_made", "fg_attempts"],
          ["3P", "three_made", "three_attempts"],
          ["FT", "ft_made", "ft_attempts"],
          ["Stl", "steals"],
          ["Blk", "blocks"],
          ["PF", "fouls"],
        ]}
      />
    </>
  );
}

function Volleyball({ state, names }: { state: VolleyballState; names: Names }) {
  const swaps = state.sets.flatMap((set, at) => (set.pairs ?? []).map((pair) => ({ ...pair, at })));
  return (
    <>
      <Card>
        <div className="overflow-x-auto">
          <table className="hz-table">
            <thead>
              <tr>
                <th scope="col">{t.match.sets}</th>
                {state.sets.map((_, i) => (
                  <th key={i} scope="col">
                    {i + 1}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {state.lineups.map((team, side) => (
                <tr key={team.id}>
                  <td className="nm whitespace-normal wrap-anywhere">{team.name}</td>
                  {state.sets.map((set, i) => (
                    <td key={i}>
                      {set.won === side ? <b>{set.points[side]}</b> : set.points[side]}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </Card>
      <Compare rows={versus(state.lineups, state.stats, ["kills", "aces", "blocks", "digs"])} />
      <BoxScore
        lineups={state.lineups}
        stats={state.stats}
        names={names}
        columns={[
          ["Pts", "points"],
          ["K", "kills"],
          ["Att", "attempts"],
          ["A", "aces"],
          ["B", "blocks"],
          ["D", "digs"],
        ]}
      />
      {swaps.length > 0 && (
        <Section title={t.match.subsTitle}>
          <List>
            {swaps.map(({ starter, sub, back, at }) => (
              <Row
                key={`${at}${sub}`}
                lead={<Icon name="ArrowLeftRight" />}
                title={t.match.onFor(names(sub), names(starter))}
                sub={back && t.match.subBack(names(starter))}
                end={<span className="text-muted">{t.scoring.set(at + 1)}</span>}
              />
            ))}
          </List>
        </Section>
      )}
    </>
  );
}

const flags = (player: Player) =>
  [t.roles[player.role ?? ""], player.keeper && t.match.keeper, player.libero && t.scoring.libero]
    .filter(Boolean)
    .join(", ");

export function Lineups({
  lineups,
  lead,
  end,
}: {
  lineups: Team[];
  lead?: (id: string) => ReactNode;
  end?: (player: Player) => ReactNode;
}) {
  const rows = (players: Player[]) => (
    <List>
      {players.map((player) => (
        <Row
          key={player.id}
          lead={lead?.(player.id)}
          title={player.name}
          sub={flags(player)}
          end={end?.(player)}
        />
      ))}
    </List>
  );
  return lineups.map((team) => (
    <Section key={team.id} title={team.name}>
      {team.players.length === 0 ? (
        <p className="text-muted m-0">{t.match.noPlayers}</p>
      ) : (
        <>
          {rows(team.players.filter((p) => p.starting))}
          {team.players.some((p) => !p.starting) && (
            <>
              <b className="type-label mt-2">{t.match.subsTitle}</b>
              {rows(team.players.filter((p) => !p.starting))}
            </>
          )}
        </>
      )}
    </Section>
  ));
}
