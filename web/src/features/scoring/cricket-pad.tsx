import { type ReactNode, useState } from "react";
import type { CricketBall, CricketBatter, CricketState } from "../../data/gen/engine";
import { t } from "../../strings.en";
import { Crest, Odometer } from "../../ui/brand";
import { Button, Switch } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import { List, Row, Section } from "../../ui/layout";
import { Confirm, Sheet } from "../../ui/overlay";
import { PitchPicker, type Spot } from "../../ui/pitch-map";
import { OverMarks } from "../matches/marks";
import { rate } from "../matches/rate";
import {
  BatterPanel,
  BowlerPanel,
  type CricketDesk,
  inningsOf,
  keeperOf,
  MissPanel,
  OpenPanel,
  PenaltyPanel,
  RetirePanel,
  RunsPanel,
  SubstitutePanel,
  TargetPanel,
  TossPanel,
  WicketPanel,
  ZonePanel,
} from "./cricket-panels";
import type { PanelProps } from "./desk";
import type { Corners } from "./field";
import { Panel, Undo } from "./parts";

type Open =
  | { panel: "bowler" | "retire" | "penalty" | "target" | "substitute" | "miss" }
  | { panel: "wicket"; kind?: string }
  | { panel: "runs"; start: "wide" | "no_ball" | "byes" | "leg_byes" | "bat" }
  | { panel: "zone"; shot: CricketBall };

const zonesKey = "howzat-zones";
const pitchKey = "howzat-pitch";

const panelFor: Record<string, (props: PanelProps<CricketState>) => ReactNode> = {
  toss: TossPanel,
  innings_start: OpenPanel,
  super_over_start: (props) => <OpenPanel {...props} superOver />,
  batter_in: BatterPanel,
  bowler_change: BowlerPanel,
  retire: RetirePanel,
  penalty_runs: PenaltyPanel,
  revised_target: TargetPanel,
  miss: MissPanel,
};

export function CricketHead({ desk, leave, corner }: { desk: CricketDesk } & Corners) {
  const innings = inningsOf(desk);
  const { board } = desk.snapshot;
  const [first, second] = desk.sides;
  const at = innings?.batting ?? 0;
  const batting = desk.sides[at] ?? first;
  const other = batting === first ? second : first;
  return (
    <div className="hz-sky ocean px-5 pb-4 pt-3.5">
      <div className="hz-row gap-2">
        {leave}
        <span className="hz-grow hz-label wrap-anywhere">
          {innings ? batting.name : board.status}{" "}
          {innings && (
            <span className="hz-onsky font-medium">{`${t.common.versus} ${other.name}`}</span>
          )}
        </span>
        {corner}
      </div>
      {innings ? (
        <div className="hz-row hz-between items-end mt-2">
          <span className="hz-num type-score-hero">
            <Odometer value={`${innings.runs}/${innings.wickets}`} />
          </span>
          <span className="text-right">
            <span className="hz-mono hz-onsky block">{board.teams[at]?.detail}</span>
            <b className="block">{board.status}</b>
          </span>
        </div>
      ) : (
        <div className="hz-grid2 mt-3">
          {desk.sides.map((side) => (
            <span key={side.id} className="hz-col items-center gap-1.5 text-center min-w-0">
              <Crest name={side.name} crest={side.crest} size="lg" />
              <b className="max-w-full wrap-anywhere">{side.name}</b>
            </span>
          ))}
        </div>
      )}
    </div>
  );
}

const overText = (balls: number, per: number) => `${Math.floor(balls / per)}.${balls % per}`;

const columns: [short: string, name: string, value: (batter: CricketBatter) => ReactNode][] = [
  ["R", t.scoring.runs, (b) => b.runs],
  ["B", t.match.balls, (b) => b.balls],
  ["4s", t.match.fours, (b) => b.fours],
  ["6s", t.match.sixes, (b) => b.sixes],
  ["SR", t.match.strikeRate, (b) => rate(b.runs, b.balls, 100)],
];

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
      <table className="hz-crease">
        <thead>
          <tr>
            <th scope="col">{t.match.batting}</th>
            {columns.map(([short, name]) => (
              <th key={short} scope="col" aria-label={name}>
                {short}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {pair.map(
            (batter, i) =>
              batter && (
                <tr key={batter.id} className={i === 0 ? "on" : ""}>
                  <th scope="row">
                    <span className="n">
                      <span className="hz-trunc">{desk.short(batter.id)}</span>
                      {i === 0 && (
                        <span role="img" aria-label={t.scoring.onStrike}>
                          <Icon name="Bat" size={16} />
                        </span>
                      )}
                    </span>
                  </th>
                  {columns.map(([short, , value]) => (
                    <td key={short}>{value(batter)}</td>
                  ))}
                </tr>
              ),
          )}
        </tbody>
      </table>
      <div className="ovr">
        <div className="hz-row hz-between min-h-6.5">
          {bowler ? (
            <span className="hz-grow hz-trunc">
              <span className="text-muted">{t.scoring.bowlingNow}</span>{" "}
              <b>{desk.short(bowler.id)}</b>
            </span>
          ) : (
            <span className="text-muted">{t.scoring.noBowler}</span>
          )}
          {innings.free_hit && (
            <span className="hz-badge warn" role="status">
              <Icon name="Zap" />
              {t.scoring.freeHit}
            </span>
          )}
          {bowler && (
            <span className="hz-mono text-muted text-sm">
              {`${overText(bowler.balls, per)}-${bowler.maidens}-${bowler.runs}-${bowler.wickets}`}
            </span>
          )}
        </div>
        <OverMarks marks={innings.this_over} balls={per} fresh />
        <Undo text={desk.snapshot.undo} onUndo={onUndo} />
      </div>
    </>
  );
}

const keys: { runs: number; label: string; face: ReactNode; look?: string }[] = [
  { runs: 0, label: t.scoring.dot, face: <span className="dot" /> },
  { runs: 1, label: t.count.runs(1), face: 1 },
  { runs: 2, label: t.count.runs(2), face: 2 },
  { runs: 3, label: t.count.runs(3), face: 3 },
  { runs: 4, label: t.scoring.four, face: 4, look: "four" },
  { runs: 6, label: t.scoring.six, face: 6, look: "six" },
];

const extras = [
  { start: "wide", label: t.scoring.wide, ball: { wide: true } },
  { start: "no_ball", label: t.scoring.noBall, ball: { no_ball: true } },
  { start: "byes", label: t.scoring.bye, ball: { byes: 1 } },
  { start: "leg_byes", label: t.scoring.legBye, ball: { leg_byes: 1 } },
] as const;

const quickOuts = ["bowled", "caught", "lbw", "run_out", "stumped", "hit_wicket"];

type Tool = [icon: IconName, title: string, help: string, run: () => void];

const Tools = ({ title, tools }: { title: string; tools: Tool[] }) =>
  tools.length > 0 && (
    <Section title={title}>
      <List>
        {tools.map(([icon, name, help, run]) => (
          <Row key={name} lead={<Icon name={icon} />} title={name} sub={help} onPick={run} />
        ))}
      </List>
    </Section>
  );

function PitchPanel({
  onPick,
  onBack,
  onSkip,
  onStop,
}: {
  onPick: (spot: Spot) => void;
  onBack: () => void;
  onSkip: () => void;
  onStop: () => void;
}) {
  return (
    <Panel title={t.pitch.where} onBack={onBack} onSkip={onSkip}>
      <PitchPicker label={t.pitch.where} onPick={onPick} />
      <Button kind="quiet" size="sm" onClick={onStop}>
        {t.pitch.stop}
      </Button>
    </Panel>
  );
}

export function CricketPad({
  desk: plain,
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
  const [zones, setZones] = useState(() => localStorage.getItem(zonesKey) !== "off");
  const [pitches, setPitches] = useState(() => localStorage.getItem(pitchKey) !== "off");
  const [placing, setPlacing] = useState<CricketBall>();
  const [ending, setEnding] = useState(false);
  const innings = inningsOf(plain);
  const close = () => setOpen(undefined);
  const enterBall: CricketDesk["enter"] = async (type, payload, at) => {
    const shot = payload as CricketBall;
    if (type !== "cricket.ball" || !pitches || shot.length) return plain.enter(type, payload, at);
    setPlacing(shot);
    return undefined;
  };
  const desk: CricketDesk = { ...plain, enter: enterBall };
  const place = async (shot: CricketBall) => {
    if (!(await plain.enter("cricket.ball", shot))) return;
    setPlacing(undefined);
    close();
  };
  const askPitch = (on: boolean) => {
    localStorage.setItem(pitchKey, on ? "on" : "off");
    setPitches(on);
  };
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
  const enterShot = async (shot: CricketBall) => {
    if (zones && shot.bat_runs > 0) return setOpen({ panel: "zone", shot });
    if (await desk.enter("cricket.ball", shot)) close();
  };
  const hit = (runs: number) =>
    void enterShot(ball({ bat_runs: runs, boundary: runs === 4 || runs === 6 }));
  const askZones = (on: boolean) => {
    localStorage.setItem(zonesKey, on ? "on" : "off");
    setZones(on);
  };
  const out = (kind: string) => ball({ wicket: { kind, batter: ball({}).striker } });
  const keeper = keeperOf(desk);
  const sendOff = (kind: string) => {
    const wicket = { kind, batter: ball({}).striker };
    if (["bowled", "lbw", "hit_wicket"].includes(kind)) return enter({ wicket });
    if (kind === "stumped" && keeper) return enter({ wicket: { ...wicket, fielder: keeper } });
    setOpen({ panel: "wicket", kind });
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
  const end = async (reason: string) => {
    setEnding(false);
    onMore(false);
    await desk.enter("cricket.innings_end", { reason });
  };
  const Asked = panelFor[next];
  const props = { desk, close };
  const refused = next === "ball" ? desk.problems("cricket.ball", quickOuts.map(out)) : [];
  const help = t.scoring.toolHelp;
  const playing: Tool[] = [];
  const rare: Tool[] = [];
  if (next === "ball") {
    playing.push(
      ["Hand", t.scoring.miss, help.miss, pick({ panel: "miss" })],
      ["Users", t.scoring.substitute, t.scoring.substituteHelp, pick({ panel: "substitute" })],
      ["UserMinus", t.scoring.retire, help.retire, pick({ panel: "retire" })],
      ["ArrowLeftRight", t.scoring.swapEnds, help.ends, () => void swapEnds()],
      ["Ball", t.scoring.replaceBowler, help.bowler, pick({ panel: "bowler" })],
    );
    rare.push(["CloudRain", t.scoring.target, help.target, pick({ panel: "target" })]);
    rare.push(["TriangleAlert", t.scoring.penalty, help.penalty, pick({ panel: "penalty" })]);
    if (desk.state.rules.declarations)
      rare.push(["Flag", t.scoring.declare, t.scoring.declareHelp, () => void end("declared")]);
    rare.push(["Flag", t.scoring.allOut, t.scoring.allOutHelp, () => setEnding(true)]);
  }
  if (desk.state.toss && next && !desk.fixing)
    playing.push([
      "UserPlus",
      t.scoring.substitute,
      t.scoring.substituteHelp,
      pick({ panel: "substitute" }),
    ]);
  if (placing)
    return (
      <div className="hz-pad2">
        <PitchPanel
          onPick={({ length, line, x, y }) =>
            void place({ ...placing, length, line, ...(x > 0 && { spot_x: x, spot_y: y }) })
          }
          onBack={() => setPlacing(undefined)}
          onSkip={() => void place(placing)}
          onStop={() => {
            askPitch(false);
            void place(placing);
          }}
        />
      </div>
    );
  return (
    <div className="hz-pad2">
      {!desk.fixing && open?.panel !== "zone" && <Crease desk={desk} onUndo={onUndo} />}
      {open?.panel === "bowler" && <BowlerPanel {...props} injury />}
      {open?.panel === "substitute" && <SubstitutePanel {...props} />}
      {open?.panel === "wicket" && <WicketPanel {...props} ball={ball} start={open.kind} />}
      {open?.panel === "miss" && <MissPanel {...props} />}
      {open?.panel === "retire" && <RetirePanel {...props} />}
      {open?.panel === "penalty" && <PenaltyPanel {...props} />}
      {open?.panel === "target" && <TargetPanel {...props} />}
      {open?.panel === "runs" && (
        <RunsPanel
          {...props}
          ball={ball}
          start={open.start}
          onShot={(shot) => void enterShot(shot)}
        />
      )}
      {open?.panel === "zone" && (
        <ZonePanel {...props} shot={open.shot} stop={() => askZones(false)} />
      )}
      {!open && Asked && (
        <Asked
          key={`${next}${innings?.wickets}${desk.state.subs.length}`}
          desk={desk}
          close={desk.fixing ? desk.stopFixing : close}
        />
      )}
      {!open && !desk.fixing && ["batter_in", "bowler_change"].includes(next) && innings && (
        <Button kind="quiet" icon="Hand" onClick={() => setOpen({ panel: "miss" })}>
          {t.scoring.missLast}
        </Button>
      )}
      {!open && next === "ball" && (
        <>
          <div className="ext">
            {extras.map((extra) => (
              <div key={extra.start}>
                <button type="button" className="hz-key" onClick={() => enter(extra.ball)}>
                  {extra.label}
                </button>
                <button
                  type="button"
                  className="hz-key plus"
                  aria-label={t.scoring.extraRuns(extra.label)}
                  onClick={() => setOpen({ panel: "runs", start: extra.start })}
                >
                  {t.scoring.plusRuns}
                </button>
              </div>
            ))}
          </div>
          <div className="keys">
            {keys.map((key) => (
              <button
                key={key.runs}
                type="button"
                className={`hz-key ${key.look ?? ""}`}
                aria-label={key.label}
                onClick={() => hit(key.runs)}
              >
                {key.face}
              </button>
            ))}
            <button
              type="button"
              className="hz-key odd"
              onClick={() => setOpen({ panel: "runs", start: "bat" })}
            >
              {t.scoring.oddRuns}
            </button>
          </div>
          <div className="outs">
            {quickOuts.map((kind, i) => (
              <button
                key={kind}
                type="button"
                className="hz-key"
                disabled={Boolean(refused[i])}
                onClick={() => sendOff(kind)}
              >
                {t.scoring.outs[kind]}
              </button>
            ))}
            <button
              type="button"
              className="hz-key more"
              onClick={() => setOpen({ panel: "wicket" })}
            >
              <Icon name="Stumps" size={18} />
              {t.scoring.otherOuts}
            </button>
          </div>
        </>
      )}
      <Sheet title={t.scoring.more} open={more} onClose={() => onMore(false)}>
        <div className="hz-col gap-4">
          {matchTools}
          <Tools title={t.scoring.toolsPlay} tools={playing} />
          <Tools title={t.scoring.toolsRare} tools={rare} />
          {next === "ball" && (
            <Switch
              label={t.scoring.askZone}
              help={t.scoring.askZoneHelp}
              checked={zones}
              onChange={askZones}
            />
          )}
          {next === "ball" && (
            <Switch
              label={t.pitch.ask}
              help={t.pitch.askHelp}
              checked={pitches}
              onChange={askPitch}
            />
          )}
        </div>
      </Sheet>
      <Confirm
        title={t.scoring.allOutAsk(desk.sides[innings?.batting ?? 0]?.name ?? "")}
        yes={t.scoring.allOutYes}
        open={ending}
        onClose={() => setEnding(false)}
        onYes={() => void end("all_out")}
      >
        {t.scoring.canUndo}
      </Confirm>
    </div>
  );
}
