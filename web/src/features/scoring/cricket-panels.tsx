import { useState } from "react";
import type {
  CricketBall,
  CricketInnings,
  CricketOpen,
  CricketState,
  CricketWicket,
} from "../../data/gen/engine";
import { t } from "../../strings.en";
import { Button, Chips, Segmented, Stepper } from "../../ui/controls";
import { ZoneWheel } from "../matches/zones";
import type { Desk, PanelProps, Side } from "./desk";
import { Panel, PlayerKeys } from "./parts";
import { TossPicker } from "./toss";

export type CricketDesk = Desk<CricketState>;
type Props = PanelProps<CricketState>;

export const inningsOf = (desk: CricketDesk) => desk.state.innings.at(-1);

const starters = (side: Side) => side.players.filter((p) => p.starting).map((p) => p.id);
const batsmen = (desk: CricketDesk) => desk.sides[inningsOf(desk)?.batting ?? 0] as Side;
export const fielders = (desk: CricketDesk) =>
  desk.sides[1 - (inningsOf(desk)?.batting ?? 0)] as Side;

function Refused<T>({
  desk,
  type,
  options,
  children,
}: {
  desk: CricketDesk;
  type: string;
  options: { id: string; payload: T }[];
  children: (fine: string[]) => React.ReactNode;
}) {
  const wrong = desk.problems(
    type,
    options.map((o) => o.payload),
  );
  return children(options.filter((_, i) => !wrong[i]).map((o) => o.id));
}

export function TossPanel({ desk, close }: Props) {
  const [winner, setWinner] = useState<Side>();
  const choose = async (decision: "bat" | "bowl") => {
    if (await desk.enter("cricket.toss", { winner: winner?.id, decision })) close();
  };
  return (
    <Panel title={t.scoring.toss} sub={t.scoring.tossSub}>
      <div>
        <TossPicker sides={desk.sides} onWon={setWinner} />
      </div>
      <div className="hz-grid2">
        <Button size="lg" icon="Bat" disabled={!winner} onClick={() => void choose("bat")}>
          {t.scoring.bat}
        </Button>
        <Button size="lg" icon="Ball" disabled={!winner} onClick={() => void choose("bowl")}>
          {t.scoring.bowl}
        </Button>
      </div>
    </Panel>
  );
}

const batsNext = (desk: CricketDesk, type: string) =>
  desk.sides.filter((side, i) => {
    const [striker, non_striker] = starters(side);
    const [bowler] = starters(desk.sides[1 - i] as Side);
    const open = { batting: side.id, striker, non_striker, bowler };
    return desk.problems(type, [open])[0] === "";
  });

export function OpenPanel({ desk, close, superOver }: Props & { superOver?: boolean }) {
  const type = superOver ? "cricket.super_over_start" : "cricket.innings_start";
  const [side, setSide] = useState<Side>();
  const [pair, setPair] = useState<string[]>([]);
  const able = desk.fixing
    ? desk.sides.filter((s) => s.id === (desk.fixing?.payload as CricketOpen | undefined)?.batting)
    : batsNext(desk, type);
  const batting = side ?? (able.length === 1 ? able[0] : undefined);
  if (!batting)
    return (
      <Panel title={t.scoring.whoBats}>
        <div className="hz-grid2">
          {able.map((s) => (
            <Button key={s.id} size="lg" onClick={() => setSide(s)}>
              {s.name}
            </Button>
          ))}
        </div>
      </Panel>
    );
  const [striker, non_striker] = pair;
  if (!striker || !non_striker)
    return (
      <Panel
        title={striker ? t.scoring.otherEnd : t.scoring.facesFirst}
        sub={t.scoring.batting(batting.name)}
      >
        <PlayerKeys
          desk={desk}
          label={t.scoring.openers}
          players={starters(batting)}
          chosen={pair}
          onPick={(id) => setPair(pair.includes(id) ? pair.filter((x) => x !== id) : [...pair, id])}
        />
      </Panel>
    );
  const bowling = desk.sides.find((s) => s.id !== batting.id) as Side;
  return (
    <Panel
      title={t.scoring.opensBowling}
      sub={t.scoring.bowling(bowling.name)}
      onClose={() => setPair([])}
    >
      <PlayerKeys
        desk={desk}
        label={t.scoring.opensBowling}
        players={starters(bowling)}
        onPick={async (bowler) => {
          if (await desk.enter(type, { batting: batting.id, striker, non_striker, bowler }))
            close();
        }}
      />
    </Panel>
  );
}

export function BatterPanel({ desk, close }: Props) {
  const [late, setLate] = useState(false);
  const options = starters(batsmen(desk)).map((id) => ({ id, payload: { batter: id } }));
  return (
    <Panel
      title={late ? t.scoring.whoTimedOut : t.scoring.nextBatter}
      sub={batsmen(desk).name}
      onClose={desk.fixing ? close : undefined}
    >
      <Refused desk={desk} type="cricket.batter_in" options={options}>
        {(fine) => (
          <PlayerKeys
            desk={desk}
            label={t.scoring.nextBatter}
            players={fine}
            note={(id) =>
              inningsOf(desk)?.batters.some((b) => b.id === id && b.hurt) && (
                <small>{t.scoring.wasHurt}</small>
              )
            }
            onPick={async (batter) => {
              const payload = late ? { batter, timed_out: true } : { batter };
              if (await desk.enter("cricket.batter_in", payload)) close();
            }}
          />
        )}
      </Refused>
      <Button kind="quiet" size="sm" onClick={() => setLate(!late)}>
        {late ? t.scoring.notTimedOut : t.scoring.timedOut}
      </Button>
    </Panel>
  );
}

const figures = (innings: CricketInnings | undefined, id: string, balls: number) => {
  const line = innings?.bowlers.find((b) => b.id === id);
  if (!line) return undefined;
  return `${Math.floor(line.balls / balls)}-${line.maidens}-${line.runs}-${line.wickets}`;
};

export function BowlerPanel({ desk, close, injury }: Props & { injury?: boolean }) {
  const innings = inningsOf(desk);
  const options = starters(fielders(desk)).map((id) => ({
    id,
    payload: injury ? { bowler: id, injury: true } : { bowler: id },
  }));
  return (
    <Panel
      title={injury ? t.scoring.replaceBowler : t.scoring.nextBowler}
      sub={fielders(desk).name}
      onClose={injury || desk.fixing ? close : undefined}
    >
      <Refused desk={desk} type="cricket.bowler_change" options={options}>
        {(fine) => (
          <PlayerKeys
            desk={desk}
            label={t.scoring.nextBowler}
            players={fine}
            note={(id) => <small>{figures(innings, id, desk.state.rules.balls_per_over)}</small>}
            onPick={async (id) => {
              const payload = options.find((o) => o.id === id)?.payload;
              if (await desk.enter("cricket.bowler_change", payload)) close();
            }}
          />
        )}
      </Refused>
    </Panel>
  );
}

type BallProps = Props & { ball: (extra: Partial<CricketBall>) => CricketBall };

type Delivery = "fair" | "wide" | "no_ball";
const outs = Object.keys(t.scoring.outs);

export function WicketPanel({ desk, close, ball }: BallProps) {
  const [delivery, setDelivery] = useState<Delivery>("fair");
  const [kind, setKind] = useState("");
  const crease = ball({});
  const [batter, setBatter] = useState(crease.striker);
  const [runs, setRuns] = useState(0);
  const build = (wicket: CricketWicket): CricketBall => {
    const ran = wicket.kind === "run_out" ? runs : 0;
    if (delivery === "wide") return ball({ wide: true, byes: ran, wicket });
    return ball({ no_ball: delivery === "no_ball", bat_runs: ran, wicket });
  };
  const enter = async (wicket: CricketWicket) => {
    if (await desk.enter("cricket.ball", build(wicket))) close();
  };
  const field = fielders(desk);
  const keeper = field.players.find((p) => p.keeper && p.starting)?.id;
  const problems = desk.problems(
    "cricket.ball",
    outs.map((out) => build({ kind: out, batter: crease.striker })),
  );
  const pick = (out: string) => {
    if (out === "stumped" && keeper)
      return void enter({ kind: out, batter: crease.striker, fielder: keeper });
    if (["caught", "run_out", "stumped", "obstructing"].includes(out)) return setKind(out);
    void enter({ kind: out, batter: crease.striker });
  };
  const ends = [crease.striker, crease.non_striker].map((id) => ({
    value: id,
    label: desk.short(id),
  }));
  const wicket = {
    kind,
    batter: kind === "run_out" || kind === "obstructing" ? batter : crease.striker,
  };
  if (kind)
    return (
      <Panel
        title={kind === "obstructing" ? t.scoring.whoIsOut : (t.scoring.fielder[kind] ?? "")}
        sub={t.scoring.outs[kind]}
        onClose={() => setKind("")}
      >
        {(kind === "run_out" || kind === "obstructing") && (
          <Segmented
            label={t.scoring.whoIsOut}
            value={batter}
            onChange={setBatter}
            options={ends}
          />
        )}
        {kind === "run_out" && (
          <Stepper label={t.scoring.completed} value={runs} max={6} onChange={setRuns} />
        )}
        {kind !== "obstructing" && (
          <PlayerKeys
            desk={desk}
            label={t.scoring.fielder[kind] ?? ""}
            players={field.players.map((p) => p.id)}
            onPick={(fielder) => void enter({ ...wicket, fielder })}
          />
        )}
        <Button full onClick={() => void enter(wicket)}>
          {kind === "obstructing" ? t.common.save : t.scoring.noFielder}
        </Button>
      </Panel>
    );
  return (
    <Panel title={t.scoring.howOut} sub={desk.short(crease.striker)} onClose={close}>
      <Chips
        label={t.scoring.delivery}
        value={delivery}
        onChange={setDelivery}
        options={[
          { value: "fair", label: t.scoring.fairBall },
          { value: "wide", label: t.scoring.wide },
          { value: "no_ball", label: t.scoring.noBall },
        ]}
      />
      <div className="hz-grid2">
        {outs.map((out, i) => (
          <button
            key={out}
            type="button"
            className="hz-key x"
            disabled={Boolean(problems[i])}
            onClick={() => pick(out)}
          >
            {t.scoring.outs[out]}
          </button>
        ))}
      </div>
    </Panel>
  );
}

type Extra = "wide" | "no_ball" | "byes" | "leg_byes" | "bat";

export function RunsPanel({ desk, close, ball, start }: BallProps & { start: Extra }) {
  const [how, setHow] = useState<Extra>(start);
  const build = (runs: number): Partial<CricketBall> => {
    if (how === "wide") return { wide: true, byes: runs };
    if (how === "no_ball")
      return { no_ball: true, bat_runs: runs, boundary: runs === 4 || runs === 6 };
    if (how === "bat") return { bat_runs: runs };
    return { [how]: runs };
  };
  const floor = how === "byes" || how === "leg_byes" ? 1 : 0;
  return (
    <Panel title={t.scoring.runsTitle} sub={t.scoring.runsHelp[how]} onClose={close}>
      <Chips
        label={t.scoring.delivery}
        value={how}
        onChange={setHow}
        options={[
          { value: "wide", label: t.scoring.wide },
          { value: "no_ball", label: t.scoring.noBall },
          { value: "byes", label: t.scoring.bye },
          { value: "leg_byes", label: t.scoring.legBye },
          { value: "bat", label: t.scoring.allRun },
        ]}
      />
      <div className="hz-padkeys">
        {Array.from({ length: 8 - floor }, (_, i) => i + floor).map((runs) => (
          <button
            key={runs}
            type="button"
            className="hz-key"
            onClick={async () => {
              if (await desk.enter("cricket.ball", ball(build(runs)))) close();
            }}
          >
            {runs}
          </button>
        ))}
      </div>
    </Panel>
  );
}

export function ZonePanel({ desk, close, shot }: Props & { shot: CricketBall }) {
  const enter = async (zone?: number) => {
    if (await desk.enter("cricket.ball", zone ? { ...shot, zone } : shot)) close();
  };
  return (
    <Panel title={t.scoring.whereTo} onSkip={() => void enter()}>
      <ZoneWheel label={t.scoring.whereTo} onPick={(zone) => void enter(zone)} />
    </Panel>
  );
}

export function RetirePanel({ desk, close }: Props) {
  const innings = inningsOf(desk);
  const [hurt, setHurt] = useState<"hurt" | "out">("hurt");
  const players = [innings?.striker, innings?.non_striker].filter((x): x is string => Boolean(x));
  return (
    <Panel title={t.scoring.retire} sub={t.scoring.retireHelp[hurt]} onClose={close}>
      <Segmented
        label={t.scoring.retire}
        value={hurt}
        onChange={setHurt}
        options={[
          { value: "hurt", label: t.scoring.retiredHurt },
          { value: "out", label: t.scoring.retiredOut },
        ]}
      />
      <PlayerKeys
        desk={desk}
        label={t.scoring.retire}
        players={players}
        onPick={async (batter) => {
          if (await desk.enter("cricket.retire", { batter, hurt: hurt === "hurt" })) close();
        }}
      />
    </Panel>
  );
}

export function PenaltyPanel({ desk, close }: Props) {
  const [runs, setRuns] = useState(5);
  return (
    <Panel title={t.scoring.penalty} sub={t.scoring.penaltyHelp} onClose={close}>
      <Stepper label={t.scoring.runs} value={runs} min={1} max={10} onChange={setRuns} />
      <div className="hz-grid2">
        {desk.sides.map((side) => (
          <Button
            key={side.id}
            size="lg"
            onClick={async () => {
              if (await desk.enter("cricket.penalty_runs", { team: side.id, runs })) close();
            }}
          >
            {side.name}
          </Button>
        ))}
      </div>
    </Panel>
  );
}

export function TargetPanel({ desk, close }: Props) {
  const innings = inningsOf(desk);
  const [target, setTarget] = useState(innings?.target ?? 0);
  const [overs, setOvers] = useState(innings?.overs ?? 1);
  const chasing = (innings?.target ?? 0) > 0;
  return (
    <Panel title={t.scoring.newTarget} sub={t.scoring.newTargetHelp} onClose={close}>
      {chasing && (
        <Stepper label={t.scoring.target} value={target} min={1} max={999} onChange={setTarget} />
      )}
      <Stepper
        label={t.scoring.overs}
        value={overs}
        min={1}
        max={desk.state.rules.overs}
        onChange={setOvers}
      />
      <Button
        kind="primary"
        full
        onClick={async () => {
          if (await desk.enter("cricket.revised_target", { target: chasing ? target : 0, overs }))
            close();
        }}
      >
        {t.common.save}
      </Button>
    </Panel>
  );
}
