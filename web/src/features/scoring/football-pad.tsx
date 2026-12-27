import { type ReactNode, useRef, useState } from "react";
import type { FootballState } from "../../data/gen/engine";
import { t } from "../../strings.en";
import { Chips, Segmented } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { buzz, confetti } from "../../ui/motion";
import type { Desk, PanelProps, Side } from "./desk";
import {
  ClockKey,
  type Corners,
  EndPeriod,
  FieldBody,
  FieldHead,
  offNow,
  onNow,
  other,
  StartPeriod,
  SwapPanel,
  Tray,
} from "./field";
import { EachSide, Panel, PlayerKeys, SideKeys, sideStyle } from "./parts";

type FootballDesk = Desk<FootballState>;
type Props = PanelProps<FootballState>;
type Play = "shot" | "corner" | "foul" | "offside";

type Open =
  | { panel: "goal"; side: Side; at: Date }
  | { panel: "play"; play: "foul" | "offside"; side: Side }
  | { panel: "shot"; side: Side }
  | { panel: "swap"; side: Side }
  | { panel: "card" | "side" | "penalty" | "end" };

const plays: Play[] = ["shot", "corner", "foul", "offside"];
const kinds = ["open_play", "free_kick", "penalty", "own_goal"];

const keeperOf = (desk: FootballDesk, side: Side) =>
  side.players.find((p) => p.keeper && onNow(desk, side).includes(p.id))?.id;

const booked = (desk: FootballDesk, id: string) =>
  (desk.state.stats[id]?.yellow_cards ?? 0) > 0 && <i className="yc" title={t.scoring.onYellow} />;

function tally(desk: FootballDesk, at: number, play: Play): number {
  if (play === "corner") return desk.state.corners[at] ?? 0;
  return (desk.sides[at]?.players ?? []).reduce(
    (sum, p) => sum + (desk.state.stats[p.id]?.[`${play}s`] ?? 0),
    0,
  );
}

function GoalPanel({
  desk,
  close,
  side,
  at,
  onScored,
}: Props & { side: Side; at: Date; onScored: () => void }) {
  const [kind, setKind] = useState("open_play");
  const [scorer, setScorer] = useState("");
  const from = kind === "own_goal" ? other(desk, side) : side;
  const enter = async (who: string, assist?: string) => {
    const goal = { team: side.id, scorer: who, assist, kind };
    if (!(await desk.enter("football.goal", goal, at))) return;
    onScored();
    close();
  };
  if (scorer)
    return (
      <Panel
        title={t.scoring.whoSetUp}
        sub={t.scoring.scored(desk.short(scorer))}
        onBack={() => setScorer("")}
        skip={t.scoring.noAssist}
        onSkip={() => void enter(scorer)}
      >
        <PlayerKeys
          desk={desk}
          label={t.scoring.whoSetUp}
          players={onNow(desk, side).filter((id) => id !== scorer)}
          onPick={(id) => void enter(scorer, id)}
        />
      </Panel>
    );
  return (
    <Panel
      title={kind === "own_goal" ? t.scoring.whoseOwnGoal : t.scoring.whoScored}
      sub={t.scoring.goalFor(side.name)}
      onClose={close}
    >
      <Chips
        label={t.scoring.goalKind}
        value={kind}
        onChange={setKind}
        options={kinds.map((value) => ({ value, label: t.scoring.goalKinds[value] ?? value }))}
      />
      <PlayerKeys
        desk={desk}
        label={t.scoring.whoScored}
        players={onNow(desk, from)}
        note={(id) => booked(desk, id)}
        onPick={(id) =>
          kind === "own_goal" || kind === "penalty" ? void enter(id) : setScorer(id)
        }
      />
    </Panel>
  );
}

type Aim = "on" | "saved" | "off";

function ShotPanel({ desk, close, side }: Props & { side: Side }) {
  const [aim, setAim] = useState<Aim>("on");
  const keeper = keeperOf(desk, other(desk, side));
  const options: { value: Aim; label: string }[] = [
    { value: "on", label: t.scoring.onTarget },
    { value: "off", label: t.scoring.offTarget },
  ];
  if (keeper && !desk.fixing) options.push({ value: "saved", label: t.scoring.savedShot });
  return (
    <Panel title={t.scoring.whoShot} sub={side.name} onClose={close}>
      <Segmented label={t.scoring.whoShot} value={aim} onChange={setAim} options={options} />
      <PlayerKeys
        desk={desk}
        label={t.scoring.whoShot}
        players={onNow(desk, side)}
        onPick={async (player) => {
          const shot = { team: side.id, player, on_target: aim !== "off" };
          if (!(await desk.enter("football.shot", shot))) return;
          if (aim === "saved")
            await desk.enter("football.save", { team: other(desk, side).id, player: keeper });
          close();
        }}
      />
    </Panel>
  );
}

function CardPanel({ desk, close }: Props) {
  const [card, setCard] = useState<{ side: Side; color: "yellow" | "red" }>();
  if (card)
    return (
      <Panel
        title={t.scoring.cardFor[card.color]}
        sub={card.side.name}
        onBack={() => setCard(undefined)}
      >
        <PlayerKeys
          desk={desk}
          label={t.scoring.cardFor[card.color]}
          players={onNow(desk, card.side)}
          note={(id) => booked(desk, id)}
          onPick={async (player) => {
            const payload = { team: card.side.id, player, color: card.color };
            if (await desk.enter("football.card", payload)) close();
          }}
        />
      </Panel>
    );
  return (
    <Panel title={t.scoring.whichCard} onClose={close}>
      <EachSide desk={desk}>
        {(side) =>
          (["yellow", "red"] as const).map((color) => (
            <button
              key={color}
              type="button"
              className="hz-key big"
              aria-label={`${t.scoring.cards[color]}, ${side.name}`}
              onClick={() => setCard({ side, color })}
            >
              <i className={`cd${color === "red" ? " r" : ""}`} />
              {t.scoring.cards[color]}
            </button>
          ))
        }
      </EachSide>
    </Panel>
  );
}

function PenaltyPanel({ desk, close }: Props) {
  const [kick, setKick] = useState<{ side: Side; outcome: string }>();
  if (kick)
    return (
      <Panel title={t.scoring.whoTookIt} sub={kick.side.name} onBack={() => setKick(undefined)}>
        <PlayerKeys
          desk={desk}
          label={t.scoring.whoTookIt}
          players={onNow(desk, kick.side)}
          onPick={async (player) => {
            const keeper =
              kick.outcome === "saved" ? keeperOf(desk, other(desk, kick.side)) : undefined;
            const payload = { team: kick.side.id, player, outcome: kick.outcome, keeper };
            if (await desk.enter("football.penalty_kick", payload)) close();
          }}
        />
      </Panel>
    );
  return (
    <Panel title={t.scoring.penaltyKick} onClose={close}>
      <EachSide desk={desk}>
        {(side) =>
          Object.entries(t.scoring.outcomes).map(([outcome, label]) => (
            <button
              key={outcome}
              type="button"
              className="hz-key big"
              aria-label={`${label}, ${side.name}`}
              onClick={() => setKick({ side, outcome })}
            >
              {label}
            </button>
          ))
        }
      </EachSide>
    </Panel>
  );
}

function ShootoutPanel({ desk }: { desk: FootballDesk }) {
  const [side, setSide] = useState<Side>();
  const [player, setPlayer] = useState("");
  const kick = (id: string, scored: boolean) => ({ team: side?.id, player: id, scored });
  const taken = (at: number) => desk.state.kicks.filter((k) => k.team === desk.sides[at]?.id);
  if (!side)
    return (
      <Panel title={t.scoring.shootout} sub={t.scoring.shootoutHelp}>
        <SideKeys desk={desk} onPick={setSide}>
          {(at) => (
            <span className="hz-row gap-1.5 flex-wrap justify-center">
              {taken(at).length === 0 && t.scoring.nextKick}
              {taken(at).map((k, i) => (
                <Icon key={`${k.player}${i}`} name={k.scored ? "CircleCheck" : "CircleX"} />
              ))}
            </span>
          )}
        </SideKeys>
      </Panel>
    );
  if (!player) {
    const players = onNow(desk, side);
    const wrong = desk.problems(
      "football.shootout_kick",
      players.map((id) => kick(id, true)),
    );
    const able = players.filter((_, i) => !wrong[i]);
    return (
      <Panel
        title={t.scoring.whoTakesIt}
        sub={able.length > 0 ? side.name : wrong[0]}
        onBack={() => setSide(undefined)}
      >
        <PlayerKeys desk={desk} label={t.scoring.whoTakesIt} players={able} onPick={setPlayer} />
      </Panel>
    );
  }
  const enter = async (scored: boolean) => {
    await desk.enter("football.shootout_kick", kick(player, scored));
    setPlayer("");
    setSide(undefined);
  };
  return (
    <Panel title={desk.short(player)} sub={side.name} onBack={() => setPlayer("")}>
      <div className="g2">
        <button type="button" className="hz-key big" onClick={() => void enter(true)}>
          {t.scoring.outcomes.scored}
        </button>
        <button type="button" className="hz-key big" onClick={() => void enter(false)}>
          {t.scoring.outcomes.missed}
        </button>
      </div>
    </Panel>
  );
}

function MainKeys({ desk, open }: { desk: FootballDesk; open: (panel: Open) => void }) {
  const tap = (play: Play, side: Side) => {
    if (play === "corner") return void desk.enter("football.corner", { team: side.id });
    open(play === "shot" ? { panel: "shot", side } : { panel: "play", play, side });
  };
  return (
    <>
      <div className="g2">
        {desk.sides.map((side, at) => (
          <button
            key={side.id}
            type="button"
            className="hz-key goal"
            style={sideStyle(desk.sides, at)}
            aria-label={t.scoring.goalFor(side.name)}
            onClick={() => {
              buzz([14, 50, 14]);
              open({ panel: "goal", side, at: new Date() });
            }}
          >
            <span className="hz-row gap-2">
              <Icon name="Football" size={24} />
              {t.scoring.goal}
            </span>
            <small className="hz-trunc">{side.name}</small>
          </button>
        ))}
      </div>
      <div className="rows">
        {plays.map((play) => {
          const label = t.scoring.plays[play];
          const key = (side: Side, at: number): ReactNode => (
            <button
              type="button"
              className="hz-key ct"
              aria-label={t.scoring.addPlay(label ?? play, side.name, tally(desk, at, play))}
              onClick={() => tap(play, side)}
            >
              {at === 0 && <Icon name="Plus" size={16} />}
              <span>{tally(desk, at, play)}</span>
              {at === 1 && <Icon name="Plus" size={16} />}
            </button>
          );
          return (
            <div key={play} className="contents">
              {key(desk.sides[0], 0)}
              <span className="lb" aria-hidden="true">
                {label}
              </span>
              {key(desk.sides[1], 1)}
            </div>
          );
        })}
      </div>
      <Tray
        keys={[
          { icon: "Card", label: t.scoring.card, run: () => open({ panel: "card" }) },
          {
            icon: "ArrowLeftRight",
            label: t.scoring.sub,
            run: () => open({ panel: "side" }),
            off: Boolean(desk.fixing),
          },
          { icon: "CircleDot", label: t.scoring.penaltyKey, run: () => open({ panel: "penalty" }) },
          {
            icon: "Whistle",
            label: t.scoring.endHalf,
            run: () => open({ panel: "end" }),
            off: Boolean(desk.fixing),
          },
        ]}
      />
    </>
  );
}

function subsLeft(desk: FootballDesk, at: number): string {
  const { rolling, max_subs } = desk.state.rules;
  return rolling ? t.scoring.anySubs : t.scoring.subsLeft(max_subs - (desk.state.subs[at] ?? 0));
}

export function FootballPad({
  desk,
  onUndo,
  ...corners
}: { desk: FootballDesk; onUndo: () => void } & Corners) {
  const head = useRef<HTMLDivElement>(null);
  const [open, setOpen] = useState<Open>();
  const close = () => setOpen(undefined);
  const { board } = desk.snapshot;
  const next = desk.fixing ? "play" : board.next;
  const period = t.scoring.halves[desk.state.clock.period] ?? "";
  const props = { desk, close };
  const sentOff = (at: number) =>
    Object.values(desk.state.courts[at]?.barred ?? {}).filter(Boolean).length;
  return (
    <div className="hz-fpad">
      <div ref={head}>
        <FieldHead
          desk={desk}
          {...corners}
          clock={<ClockKey desk={desk} />}
          under={(at) => sentOff(at) > 0 && t.scoring.sentOff(sentOff(at))}
        />
      </div>
      <FieldBody desk={desk} onUndo={onUndo}>
        {!open && next === "period_start" && (
          <StartPeriod
            desk={desk}
            title={t.scoring.start(t.scoring.halves[desk.state.clock.period + 1] ?? "")}
          />
        )}
        {!open && next === "shootout_kick" && <ShootoutPanel desk={desk} />}
        {!open && next === "play" && <MainKeys desk={desk} open={setOpen} />}
        {open?.panel === "goal" && (
          <GoalPanel
            {...props}
            side={open.side}
            at={open.at}
            onScored={() => !desk.fixing && head.current && confetti(head.current)}
          />
        )}
        {open?.panel === "shot" && <ShotPanel {...props} side={open.side} />}
        {open?.panel === "play" && (
          <Panel title={t.scoring.whoPlayed[open.play]} sub={open.side.name} onClose={close}>
            <PlayerKeys
              desk={desk}
              label={t.scoring.whoPlayed[open.play]}
              players={onNow(desk, open.side)}
              note={(id) => booked(desk, id)}
              onPick={async (player) => {
                if (await desk.enter(`football.${open.play}`, { team: open.side.id, player }))
                  close();
              }}
            />
          </Panel>
        )}
        {open?.panel === "card" && <CardPanel {...props} />}
        {open?.panel === "penalty" && <PenaltyPanel {...props} />}
        {open?.panel === "side" && (
          <Panel title={t.scoring.whichSide} onClose={close}>
            <SideKeys desk={desk} onPick={(side) => setOpen({ panel: "swap", side })}>
              {(at) => subsLeft(desk, at)}
            </SideKeys>
          </Panel>
        )}
        {open?.panel === "swap" && (
          <SwapPanel
            {...props}
            side={open.side}
            playing={onNow(desk, open.side)}
            bench={offNow(desk, open.side)}
          />
        )}
        {open?.panel === "end" && <EndPeriod {...props} title={t.scoring.end(period)} />}
      </FieldBody>
    </div>
  );
}
