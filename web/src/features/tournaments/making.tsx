import { useEffect, useEffectEvent, useRef, useState } from "react";
import type { Move, Player, Team, View } from "../../data/gen/tournaments";
import { useNow } from "../../lib/clock";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, Chips, LinkButton, SelectField, TextField } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Badge, Banner, Card, Empty, List, Row, Section } from "../../ui/layout";
import { onDrag } from "../../ui/motion";
import { Sheet } from "../../ui/overlay";
import { TeamName } from "./bits";
import { faceSeed, squadOf, useChange } from "./cup";

const homeOf = (x: number, y: number) =>
  document
    .elementsFromPoint(x, y)
    .find((node): node is HTMLElement => node instanceof HTMLElement && "team" in node.dataset);

function Token({
  player,
  fixed,
  onTap,
  onDrop,
}: {
  player: Player;
  fixed: boolean;
  onTap: () => void;
  onDrop: (team: string) => void;
}) {
  const box = useRef<HTMLDivElement>(null);
  const drop = useEffectEvent(onDrop);
  useEffect(() => {
    const token = box.current;
    const grip = token?.querySelector<HTMLElement>(".grip");
    if (!token || !grip) return;
    let over: HTMLElement | undefined;
    const hover = (next?: HTMLElement) => {
      over?.classList.remove("over");
      next?.classList.add("over");
      over = next;
    };
    return onDrag(grip, {
      start: () => {
        token.classList.add("lift");
        return true;
      },
      move: ({ dx, dy, x, y }) => {
        token.style.transform = `translate(${dx}px,${dy}px)`;
        hover(homeOf(x, y));
      },
      end: () => {
        const team = over?.dataset.team;
        hover();
        token.classList.remove("lift");
        token.style.transform = "";
        if (team !== undefined && team !== player.team_id) drop(team);
      },
    });
  }, [player.team_id]);
  return (
    <div ref={box} className="hz-token">
      {!fixed && (
        <span className="grip" aria-hidden="true">
          <Icon name="GripVertical" />
        </span>
      )}
      <button type="button" className="face" disabled={fixed} onClick={onTap}>
        <Avatar id={faceSeed(player)} size="sm" />
        <span className="hz-grow min-w-0">
          <span className="block hz-trunc font-semibold">{player.name}</span>
          <span className="block type-callout text-muted">
            {t.roles[player.role] ?? t.cup.noRole}
          </span>
        </span>
        {fixed && <Badge>{t.cup.captain}</Badge>}
        {!player.rated && !fixed && <Badge tone="draft">{t.cup.unrated}</Badge>}
        <span className="hz-mono text-muted">{player.score}</span>
      </button>
    </div>
  );
}

function MoveSheet({
  view,
  player,
  busy,
  onMove,
}: {
  view: View;
  player: Player;
  busy: boolean;
  onMove: (moves: Move[]) => void;
}) {
  const others = view.teams.filter((team) => team.id !== player.team_id);
  const [to, setTo] = useState(others[0]?.id ?? "");
  const team = others.find((x) => x.id === to);
  if (!team) return null;
  const move = { player: player.id, team_id: to };
  return (
    <div className="hz-col gap-4">
      <Chips
        label={t.cup.team}
        value={to}
        onChange={setTo}
        options={others.map(({ id, name }) => ({ value: id, label: name }))}
      />
      {team.size < view.squad_size && (
        <Button kind="primary" full busy={busy} onClick={() => onMove([move])}>
          {t.cup.moveTo(team.name)}
        </Button>
      )}
      {player.team_id && (
        <Button full busy={busy} onClick={() => onMove([{ ...move, team_id: "" }])}>
          {t.cup.takeOut}
        </Button>
      )}
      <Section title={t.cup.swapWith}>
        <List>
          {squadOf(view, to)
            .filter((p) => p.id !== team.captain)
            .map((p) => (
              <Row
                key={p.id}
                lead={<Avatar id={faceSeed(p)} size="sm" />}
                title={p.name}
                sub={t.roles[p.role]}
                onPick={() => !busy && onMove([move, { player: p.id, team_id: player.team_id }])}
                end={<span className="hz-mono text-muted">{p.score}</span>}
              />
            ))}
        </List>
      </Section>
    </div>
  );
}

function Board({ view, at }: { view: View; at: string }) {
  const [picked, setPicked] = useState<Player>();
  const change = useChange(at, { after: () => setPicked(undefined) });
  const captains = new Set(view.teams.map((team) => team.captain));
  const place = (moves: Move[]) => change.mutate({ method: "POST", to: "/moves", body: { moves } });
  const side = (team?: Team) => {
    const id = team?.id ?? "";
    const players = squadOf(view, id);
    if (!team && players.length === 0) return null;
    return (
      <section key={id} className="hz-card hz-squad" data-team={id}>
        <div className="hz-row hz-between gap-2 mb-2">
          {team ? <TeamName team={team} /> : <b>{t.cup.noTeam}</b>}
          <span className="type-callout text-muted text-right shrink-0">
            {team ? t.cup.seats(players.length, view.squad_size) : t.count.players(players.length)}
            {team && team.total > 0 && (
              <b className="block text-ink">{t.cup.strength(team.total)}</b>
            )}
          </span>
        </div>
        {players.map((p) => (
          <Token
            key={p.id}
            player={p}
            fixed={captains.has(p.id)}
            onTap={() => setPicked(p)}
            onDrop={(to) => place([{ player: p.id, team_id: to }])}
          />
        ))}
      </section>
    );
  };
  return (
    <Section title={t.cup.squads}>
      <p className="text-muted type-callout mt-0">{t.cup.dragHelp}</p>
      <div className="grid gap-3 grid-cols-1 md:grid-cols-2">
        {[undefined, ...view.teams].map(side)}
      </div>
      <Sheet title={picked?.name ?? ""} open={Boolean(picked)} onClose={() => setPicked(undefined)}>
        {picked && <MoveSheet view={view} player={picked} busy={change.isPending} onMove={place} />}
      </Sheet>
    </Section>
  );
}

export function Picking({ view, at }: { view: View; at: string }) {
  const { turn } = view;
  const [find, setFind] = useState("");
  const change = useChange(at);
  const timed = Boolean(turn && turn.seconds > 0);
  const now = useNow(timed);
  if (!turn) return null;
  const team = view.teams.find((x) => x.id === turn.team_id);
  const left = Math.max(0, turn.seconds - Math.floor((now - Date.parse(turn.since)) / 1000));
  const may = turn.mine || view.manage;
  const free = squadOf(view, "").filter((p) => p.name.toLowerCase().includes(find.toLowerCase()));
  return (
    <Card raised>
      <div className="hz-col gap-4">
        <div className="hz-row hz-between gap-3">
          <div className="min-w-0">
            <span className="text-muted type-callout">
              {turn.mine ? t.cup.yourPick : t.cup.pickNumber(turn.picks + 1)}
            </span>
            <TeamName team={team} />
          </div>
          {timed && (
            <span className="type-figure-lg hz-num" role="timer">
              {left > 0 ? left : t.cup.timeUp}
            </span>
          )}
        </div>
        {may && (
          <>
            <TextField
              label={t.squad.find}
              type="search"
              icon="Search"
              value={find}
              onChange={setFind}
            />
            <List>
              {free.map((p) => (
                <Row
                  key={p.id}
                  lead={<Avatar id={faceSeed(p)} size="sm" />}
                  title={p.name}
                  sub={t.roles[p.role]}
                  onPick={() =>
                    !change.isPending &&
                    change.mutate({ method: "POST", to: "/picks", body: { player: p.id } })
                  }
                  end={<Icon name="Plus" />}
                />
              ))}
            </List>
          </>
        )}
        {view.manage && turn.picks > 0 && (
          <Button
            icon="RotateCcw"
            disabled={change.isPending}
            onClick={() => change.mutate({ method: "DELETE", to: "/picks" })}
          >
            {t.cup.undoPick}
          </Button>
        )}
      </div>
    </Card>
  );
}

const methods = ["auction", "captains", "balance", "manual"];

export function MakeTeams({ view, at }: { view: View; at: string }) {
  const [method, setMethod] = useState(view.settings.method);
  const change = useChange(at);
  const run = (to: string) => change.mutate({ method: "POST", to });
  if (view.teams.length < 2 || view.players.length === 0)
    return (
      <Empty icon="Users" title={t.cup.notReady}>
        {t.cup.notReadyHelp}
      </Empty>
    );
  return (
    <>
      <Section title={t.cup.makeTeams}>
        <div className="hz-col gap-3">
          <SelectField
            label={t.cup.method}
            help={t.cup.methodHelp[method]}
            value={method}
            onChange={setMethod}
            options={methods.map((m) => ({ value: m, label: t.cup.methods[m] ?? m }))}
          />
          {method === "auction" && (
            <LinkButton to={`/tournaments/${view.id}/auction`} kind="primary" icon="Gavel" full>
              {t.auction.open}
            </LinkButton>
          )}
          {method === "captains" && !view.turn && (
            <Button kind="primary" full busy={change.isPending} onClick={() => run("/picking")}>
              {t.cup.startPicking}
            </Button>
          )}
          {method === "balance" && (
            <Button kind="primary" full busy={change.isPending} onClick={() => run("/balance")}>
              {t.cup.balance}
            </Button>
          )}
          {(method === "balance" || method === "captains") && (
            <Banner icon="Info">{t.cup.startsOver}</Banner>
          )}
        </div>
      </Section>
      <Board view={view} at={at} />
      <Button
        kind="primary"
        size="lg"
        full
        icon="Calendar"
        busy={change.isPending}
        onClick={() => run("/fixtures")}
      >
        {t.cup.makeFixtures}
      </Button>
    </>
  );
}
