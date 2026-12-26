import { type ReactNode, useState } from "react";
import type { CricketBall, CricketState } from "../../data/gen/engine";
import { t } from "../../strings.en";
import { Odometer } from "../../ui/brand";
import { Switch } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import { List, Row } from "../../ui/layout";
import { buzz } from "../../ui/motion";
import { Sheet } from "../../ui/overlay";
import { OverMarks } from "../matches/marks";
import {
  BatterPanel,
  BowlerPanel,
  type CricketDesk,
  inningsOf,
  OpenPanel,
  PenaltyPanel,
  RetirePanel,
  RunsPanel,
  TargetPanel,
  TossPanel,
  WicketPanel,
  ZonePanel,
} from "./cricket-panels";
import type { PanelProps } from "./desk";
import { Undo } from "./parts";

type Open =
  | { panel: "bowler" | "wicket" | "retire" | "penalty" | "target" }
  | { panel: "runs"; start: "wide" | "no_ball" | "byes" | "leg_byes" | "bat" }
  | { panel: "zone"; shot: CricketBall };

const zonesKey = "howzat-zones";
const heldFor = 420;

const panelFor: Record<string, (props: PanelProps<CricketState>) => ReactNode> = {
  toss: TossPanel,
  innings_start: OpenPanel,
  super_over_start: (props) => <OpenPanel {...props} superOver />,
  batter_in: BatterPanel,
  bowler_change: BowlerPanel,
  retire: RetirePanel,
  penalty_runs: PenaltyPanel,
  revised_target: TargetPanel,
};

export function CricketHead({ desk, corner }: { desk: CricketDesk; corner: ReactNode }) {
  const innings = inningsOf(desk);
  const { board } = desk.snapshot;
  const [first, second] = desk.sides;
  const at = innings?.batting ?? 0;
  const batting = desk.sides[at] ?? first;
  const other = batting === first ? second : first;
  return (
    <div className="hz-sky ocean px-5 pb-4 pt-3.5">
      <div className="hz-row hz-between">
        <span className="hz-label min-w-0 wrap-anywhere">
          {batting.name}{" "}
          <span className="hz-onsky font-medium">{`${t.common.versus} ${other.name}`}</span>
        </span>
        {corner}
      </div>
      <div className="hz-row hz-between items-end mt-2">
        <span className="hz-num type-score">
          <Odometer value={innings ? `${innings.runs}/${innings.wickets}` : "0/0"} />
        </span>
        <span className="text-right">
          <span className="hz-mono hz-onsky block">{innings && board.teams[at]?.detail}</span>
          <b className="block">{board.status}</b>
        </span>
      </div>
    </div>
  );
}

const overText = (balls: number, per: number) => `${Math.floor(balls / per)}.${balls % per}`;

function Crease({ desk, onUndo }: { desk: CricketDesk; onUndo: () => void }) {
  const innings = inningsOf(desk);
  if (!innings) return null;
  const per = desk.state.rules.balls_per_over;
  const bowler = innings.bowlers.find((b) => b.id === innings.bowler);
  const pair = [innings.striker, innings.non_striker].map((id) =>
    innings.batters.find((b) => b.id === id),
  );
  return (
    <>
      <div className="bats">
        {pair.map(
          (batter, i) =>
            batter && (
              <div key={batter.id} className={`bt${i === 0 ? " on" : ""}`}>
                <span className="n">
                  {i === 0 && (
                    <span role="img" aria-label={t.scoring.onStrike}>
                      <Icon name="Bat" size={16} />
                    </span>
                  )}
                  <span className="hz-trunc">{desk.short(batter.id)}</span>
                </span>{" "}
                <b>{batter.runs}</b> <small>({batter.balls})</small>
              </div>
            ),
        )}
      </div>
      <div className="ovr">
        {bowler && (
          <div className="hz-row hz-between">
            <span className="min-w-0 hz-trunc">
              <span className="text-muted">{t.scoring.bowlingNow}</span>{" "}
              <b>{desk.short(bowler.id)}</b>
            </span>
            <span className="hz-mono text-muted text-sm">
              {`${overText(bowler.balls, per)}-${bowler.maidens}-${bowler.runs}-${bowler.wickets}`}
            </span>
          </div>
        )}
        <OverMarks marks={innings.this_over} balls={per} fresh />
        <Undo text={desk.snapshot.undo} onUndo={onUndo} />
      </div>
    </>
  );
}

const keys: { runs: number; label: string; face: ReactNode }[] = [
  { runs: 0, label: t.scoring.dot, face: <span className="dot" /> },
  { runs: 1, label: t.count.runs(1), face: 1 },
  { runs: 2, label: t.count.runs(2), face: 2 },
  { runs: 3, label: t.count.runs(3), face: 3 },
  { runs: 4, label: t.scoring.four, face: <span className="k4">4</span> },
  { runs: 6, label: t.scoring.six, face: <span className="k6">6</span> },
];

const extras = [
  { start: "wide", label: t.scoring.wide, ball: { wide: true } },
  { start: "no_ball", label: t.scoring.noBall, ball: { no_ball: true } },
  { start: "byes", label: t.scoring.bye, ball: { byes: 1 } },
  { start: "leg_byes", label: t.scoring.legBye, ball: { leg_byes: 1 } },
] as const;

function ExtraKey({
  label,
  onTap,
  onHold,
}: {
  label: string;
  onTap: () => void;
  onHold: () => void;
}) {
  const [timer] = useState<{ id?: ReturnType<typeof setTimeout>; held: boolean }>({ held: false });
  const clear = () => clearTimeout(timer.id);
  return (
    <button
      type="button"
      className="hz-key"
      onPointerDown={() => {
        timer.held = false;
        clear();
        timer.id = setTimeout(() => {
          timer.held = true;
          buzz(16);
          onHold();
        }, heldFor);
      }}
      onPointerUp={clear}
      onPointerLeave={clear}
      onPointerCancel={clear}
      onContextMenu={(event) => event.preventDefault()}
      onClick={() => !timer.held && onTap()}
    >
      {label}
    </button>
  );
}

export function CricketPad({
  desk,
  onUndo,
  more,
  onMore,
  matchTools,
}: {
  desk: CricketDesk;
  onUndo: () => void;
  more: boolean;
  onMore: (open: boolean) => void;
  matchTools: ReactNode;
}) {
  const [open, setOpen] = useState<Open>();
  const [zones, setZones] = useState(() => localStorage.getItem(zonesKey) === "on");
  const innings = inningsOf(desk);
  const close = () => setOpen(undefined);
  const fixed = desk.fixing?.type.split(".")[1];
  const next = fixed ?? desk.snapshot.board.next;
  const ball = (extra: Partial<CricketBall>): CricketBall => {
    const from = (desk.fixing?.payload as CricketBall | undefined) ?? innings;
    return {
      striker: from?.striker ?? "",
      non_striker: from?.non_striker ?? "",
      bowler: from?.bowler ?? "",
      bat_runs: 0,
      ...extra,
    };
  };
  const enter = (extra: Partial<CricketBall>) => void desk.enter("cricket.ball", ball(extra));
  const hit = (runs: number) => {
    const shot = ball({ bat_runs: runs, boundary: runs === 4 || runs === 6 });
    if (zones && runs > 0) setOpen({ panel: "zone", shot });
    else void desk.enter("cricket.ball", shot);
  };
  const pick = (panel: Open) => () => {
    onMore(false);
    setOpen(panel);
  };
  const swapEnds = async () => {
    onMore(false);
    const last = desk.lastOf("cricket.ball");
    if (!last) return;
    const payload = last.payload as CricketBall;
    await desk.amend(last.id, "cricket.ball", { ...payload, swap_strike: !payload.swap_strike });
  };
  const end = (reason: string) => async () => {
    onMore(false);
    await desk.enter("cricket.innings_end", { reason });
  };
  const Asked = panelFor[next];
  const props = { desk, close };
  const tools: [IconName, string, () => void][] = [
    ["Plus", t.scoring.runsTitle, pick({ panel: "runs", start: "no_ball" })],
    ["ArrowLeftRight", t.scoring.swapEnds, () => void swapEnds()],
    ["UserMinus", t.scoring.retire, pick({ panel: "retire" })],
    ["Ball", t.scoring.replaceBowler, pick({ panel: "bowler" })],
    ["TriangleAlert", t.scoring.penalty, pick({ panel: "penalty" })],
    ["Clock", t.scoring.newTarget, pick({ panel: "target" })],
    ["Flag", t.scoring.allOut, () => void end("all_out")()],
  ];
  if (desk.state.rules.declarations)
    tools.push(["Flag", t.scoring.declare, () => void end("declared")()]);
  return (
    <div className="hz-pad2">
      {!desk.fixing && <Crease desk={desk} onUndo={onUndo} />}
      {open?.panel === "bowler" && <BowlerPanel {...props} injury />}
      {open?.panel === "wicket" && <WicketPanel {...props} ball={ball} />}
      {open?.panel === "retire" && <RetirePanel {...props} />}
      {open?.panel === "penalty" && <PenaltyPanel {...props} />}
      {open?.panel === "target" && <TargetPanel {...props} />}
      {open?.panel === "runs" && <RunsPanel {...props} ball={ball} start={open.start} />}
      {open?.panel === "zone" && <ZonePanel {...props} shot={open.shot} />}
      {!open && Asked && <Asked key={`${next}${innings?.wickets}`} {...props} />}
      {!open && next === "ball" && (
        <>
          {innings?.free_hit && !desk.fixing && (
            <p className="hz-badge warn m-0 justify-self-start" role="status">
              <Icon name="Zap" />
              {t.scoring.freeHit}
            </p>
          )}
          <div className="keys">
            {keys.map((key) => (
              <button
                key={key.runs}
                type="button"
                className="hz-key"
                aria-label={key.label}
                onClick={() => hit(key.runs)}
              >
                {key.face}
              </button>
            ))}
          </div>
          <div className="ext">
            {extras.map((extra) => (
              <ExtraKey
                key={extra.start}
                label={extra.label}
                onTap={() => enter(extra.ball)}
                onHold={() => setOpen({ panel: "runs", start: extra.start })}
              />
            ))}
          </div>
          <button type="button" className="hz-key w" onClick={() => setOpen({ panel: "wicket" })}>
            <Icon name="Stumps" size={22} />
            {t.scoring.wicket}
          </button>
        </>
      )}
      <Sheet title={t.scoring.more} open={more} onClose={() => onMore(false)}>
        <div className="hz-col gap-4">
          {next === "ball" && (
            <>
              <p className="type-callout text-muted m-0">{t.scoring.holdHint}</p>
              <List>
                {tools.map(([icon, label, run]) => (
                  <Row key={label} lead={<Icon name={icon} />} title={label} onPick={run} />
                ))}
              </List>
              <Switch
                label={t.scoring.askZone}
                help={t.scoring.askZoneHelp}
                checked={zones}
                onChange={(on) => {
                  localStorage.setItem(zonesKey, on ? "on" : "off");
                  setZones(on);
                }}
              />
            </>
          )}
          {matchTools}
        </div>
      </Sheet>
    </div>
  );
}
