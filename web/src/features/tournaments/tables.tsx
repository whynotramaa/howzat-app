import { useState } from "react";
import type { Board, Standing, View } from "../../data/gen/tournaments";
import { grouped } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, IconButton } from "../../ui/controls";
import { Badge, Card, Fold, List, Row, Section } from "../../ui/layout";
import { Medal } from "../../ui/medal";
import { Sheet } from "../../ui/overlay";
import { TeamName, type Teams } from "./bits";
import { faceSeed, useChange } from "./cup";

const pools = (rows: Standing[]) =>
  Object.values(Object.groupBy(rows, (row) => row.group)) as Standing[][];

const levelWith = (rows: Standing[], one: Standing) =>
  rows.filter((r) => r.tied && r.group === one.group && r.points === one.points);

function DrawLots({ at, rows, teams }: { at: string; rows: Standing[]; teams: Teams }) {
  const [order, setOrder] = useState<string[]>();
  const change = useChange(at, { done: t.common.saved, after: () => setOrder(undefined) });
  const raise = (i: number) =>
    setOrder((now = []) => [
      ...now.slice(0, i - 1),
      ...now.slice(i, i + 1),
      ...now.slice(i - 1, i),
      ...now.slice(i + 1),
    ]);
  return (
    <>
      <Button size="sm" onClick={() => setOrder(rows.map((r) => r.team_id))}>
        {t.cup.drawLots}
      </Button>
      <Sheet
        title={t.cup.drawLots}
        open={Boolean(order)}
        onClose={() => setOrder(undefined)}
        foot={
          <Button
            kind="primary"
            full
            busy={change.isPending}
            onClick={() => change.mutate({ method: "PUT", to: "/lots", body: { teams: order } })}
          >
            {t.common.save}
          </Button>
        }
      >
        <p className="text-muted mt-0 mb-3">{t.cup.drawLotsHelp}</p>
        <List>
          {(order ?? []).map((id, i) => (
            <Row
              key={id}
              title={<TeamName team={teams.get(id)} />}
              end={
                i > 0 && (
                  <IconButton
                    icon="ArrowUp"
                    label={t.cup.raise(teams.get(id)?.name ?? "")}
                    onClick={() => raise(i)}
                  />
                )
              }
            />
          ))}
        </List>
      </Sheet>
    </>
  );
}

export function Standings({ view, teams, at }: { view: View; teams: Teams; at?: string }) {
  const settled = view.fixtures.every((f) => f.stage === "knockout" || f.outcome);
  const through = view.format === "groups" && settled ? view.settings.advance : 0;
  const ties = view.standings.filter((r) => r.tied && levelWith(view.standings, r)[0] === r);
  return (
    <>
      {pools(view.standings).map((rows) => (
        <Card key={rows[0]?.group}>
          {rows[0] && rows[0].group > 0 && (
            <h2 className="hz-h type-title mb-2">{t.cup.group(rows[0].group)}</h2>
          )}
          <table className="hz-table">
            <thead>
              <tr>
                {t.cup.columns.map(([short, full]) => (
                  <th key={short} title={full}>
                    {short}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {rows.map((r) => (
                <tr key={r.team_id}>
                  <td className="nm">
                    <span className="hz-row gap-2 min-w-0">
                      <span className="hz-mono text-muted">{r.rank}</span>
                      <TeamName team={teams.get(r.team_id)} />
                      {r.rank <= through && <Badge tone="good">{t.cup.through}</Badge>}
                    </span>
                  </td>
                  <td>{r.played}</td>
                  <td>{r.won}</td>
                  <td>{r.drawn}</td>
                  <td>{r.lost}</td>
                  <td>{r.extra}</td>
                  <td>
                    <b className="text-ink">{r.points}</b>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </Card>
      ))}
      {at &&
        ties.map((row) => {
          const level = levelWith(view.standings, row);
          return (
            <Card key={row.team_id}>
              <div className="hz-row hz-between gap-3">
                <span>{t.cup.level(level.map((r) => teams.get(r.team_id)?.name ?? ""))}</span>
                <DrawLots at={at} rows={level} teams={teams} />
              </div>
            </Card>
          );
        })}
      <p className="type-callout text-muted m-0">
        {t.cup.orderedBy(view.settings.tiebreakers.map((b) => t.cup.breaker[b] ?? b))}
      </p>
    </>
  );
}

const Leaders = ({ board, view, teams }: { board: Board; view: View; teams: Teams }) => (
  <Section title={board.label}>
    <List>
      {board.leaders.map((leader) => {
        const player = view.players.find((p) => p.id === leader.player);
        return (
          <Row
            key={leader.player}
            lead={<Avatar id={player ? faceSeed(player) : leader.player} size="sm" />}
            title={leader.name}
            sub={teams.get(leader.team_id)?.name}
            end={<b className="type-figure-lg hz-num">{grouped(leader.value)}</b>}
          />
        );
      })}
    </List>
  </Section>
);

export function BestPlayer({ view, teams }: { view: View; teams: Teams }) {
  const best = view.players.find((p) => p.id === view.best_player);
  if (!best) return null;
  return (
    <Card raised>
      <div className="hz-row gap-4">
        <div className="hz-award">
          <Medal kind="champions" />
        </div>
        <div className="hz-grow">
          <span className="text-muted type-callout">{t.cup.best}</span>
          <b className="block type-title wrap-anywhere">{best.name}</b>
          <span className="text-muted">{teams.get(best.team_id)?.name}</span>
        </div>
      </div>
    </Card>
  );
}

export const Boards = ({ view, teams }: { view: View; teams: Teams }) =>
  view.boards.length === 0 ? (
    <p className="text-muted">{t.cup.noLeaders}</p>
  ) : (
    view.boards.map((board) => <Leaders key={board.key} board={board} view={view} teams={teams} />)
  );

export function Squads({ view }: { view: View }) {
  return view.teams.map((team) => (
    <Fold
      key={team.id}
      title={
        <span className="hz-row hz-between gap-2">
          <TeamName team={team} />
          <span className="text-muted type-callout">{t.count.players(team.size)}</span>
        </span>
      }
    >
      <List>
        {view.players
          .filter((p) => p.team_id === team.id)
          .map((p) => (
            <Row
              key={p.id}
              lead={<Avatar id={faceSeed(p)} size="sm" />}
              title={p.name}
              sub={t.roles[p.role]}
              end={
                <>
                  {p.id === team.captain && <Badge>{t.cup.captain}</Badge>}
                  {p.price > 0 && <span className="hz-mono">{grouped(p.price)}</span>}
                </>
              }
            />
          ))}
      </List>
    </Fold>
  ));
}
