import { useState } from "react";
import type { BasketballState } from "../../data/gen/engine";
import { t } from "../../strings.en";
import { buzz } from "../../ui/motion";
import type { Desk, Side } from "./desk";
import {
  ClockKey,
  type Corners,
  EndPeriod,
  FieldBody,
  FieldHead,
  offNow,
  onNow,
  StartPeriod,
  SwapPanel,
  Tray,
} from "./field";
import { EachSide, Panel, PlayerKeys, SideKeys } from "./parts";

type BasketballDesk = Desk<BasketballState>;

type Open =
  | { panel: "assist"; side: Side; shooter: string; shot: string }
  | { panel: "swap"; side: Side }
  | { panel: "side" | "timeout" | "end" };

type Action = { key: string; type: string; extra?: Record<string, unknown> };

const scores: Action[] = [
  { key: "two", type: "shot", extra: { points: 2, made: true } },
  { key: "three", type: "shot", extra: { points: 3, made: true } },
  { key: "free", type: "free_throw", extra: { made: true } },
  { key: "twoMiss", type: "shot", extra: { points: 2, made: false } },
  { key: "threeMiss", type: "shot", extra: { points: 3, made: false } },
  { key: "freeMiss", type: "free_throw", extra: { made: false } },
];

const actions: Action[] = [
  { key: "defensive", type: "rebound", extra: { kind: "defensive" } },
  { key: "offensive", type: "rebound", extra: { kind: "offensive" } },
  { key: "foul", type: "foul" },
  { key: "steal", type: "steal" },
  { key: "block", type: "block" },
  { key: "turnover", type: "turnover" },
];

function CourtKeys({
  desk,
  who,
  onWho,
}: {
  desk: BasketballDesk;
  who: string;
  onWho: (id: string) => void;
}) {
  return (
    <EachSide desk={desk} bare>
      {(side) => (
        <fieldset className="hz-col gap-1.5" aria-label={side.name}>
          {onNow(desk, side).map((id) => {
            const line = desk.state.stats[id] ?? {};
            return (
              <button
                key={id}
                type="button"
                className="hz-key flex items-center gap-2 px-3 min-h-11 type-callout"
                aria-pressed={who === id}
                onClick={() => {
                  buzz(6);
                  onWho(id);
                }}
              >
                <span className="hz-grow hz-trunc text-left">{desk.short(id)}</span>
                <span className={`hz-mono${who === id ? "" : " text-muted"}`}>
                  {t.scoring.courtLine(line.points ?? 0, line.fouls ?? 0)}
                </span>
              </button>
            );
          })}
        </fieldset>
      )}
    </EachSide>
  );
}

export function BasketballPad({
  desk,
  onUndo,
  ...corners
}: { desk: BasketballDesk; onUndo: () => void } & Corners) {
  const [open, setOpen] = useState<Open>();
  const [who, setWho] = useState("");
  const close = () => setOpen(undefined);
  const { board } = desk.snapshot;
  const { state } = desk;
  const next = desk.fixing ? "play" : board.next;
  const sideOf = (id: string) => desk.sides.find((s) => s.players.some((p) => p.id === id));
  const player = desk.sides.some((side) => onNow(desk, side).includes(who)) ? who : "";
  const props = { desk, close };
  const act = async (action: Action) => {
    const side = sideOf(player);
    if (!side) return;
    const payload = { team: side.id, player, ...action.extra };
    const id = await desk.enter(`basketball.${action.type}`, payload);
    if (!id) return;
    setWho("");
    if (action.type === "shot" && action.extra?.made && !desk.fixing)
      setOpen({ panel: "assist", side, shooter: player, shot: id });
  };
  const key = (action: Action, big: boolean) => (
    <button
      key={action.key}
      type="button"
      className={`hz-key${big ? "" : " x"}`}
      disabled={!player}
      aria-label={t.scoring.hoops[action.key]}
      onClick={() => void act(action)}
    >
      {big ? (
        <>
          {t.scoring.hoopsShort[action.key]?.[0]}
          <small>{t.scoring.hoopsShort[action.key]?.[1]}</small>
        </>
      ) : (
        t.scoring.hoops[action.key]
      )}
    </button>
  );
  const out = sideOf(state.fouled_out);
  const period = (n: number) =>
    n > state.rules.quarters ? t.scoring.overtime : t.scoring.quarter(n);
  return (
    <div className="hz-fpad">
      <FieldHead
        desk={desk}
        {...corners}
        clock={<ClockKey desk={desk} down />}
        under={(at) => (
          <>
            {board.teams[at]?.detail}
            {state.bonus[at] && ` · ${t.scoring.bonus}`}
          </>
        )}
      />
      <FieldBody desk={desk} onUndo={onUndo}>
        {!open && next === "period_start" && (
          <StartPeriod desk={desk} title={t.scoring.start(period(state.clock.period + 1))} />
        )}
        {!open && next === "substitution" && out && (
          <SwapPanel
            {...props}
            key={state.fouled_out}
            side={out}
            leaving={state.fouled_out}
            playing={[]}
            bench={offNow(desk, out)}
          />
        )}
        {!open && next === "play" && (
          <>
            <CourtKeys desk={desk} who={player} onWho={setWho} />
            <p className="type-callout text-muted text-center m-0">
              {player ? t.scoring.courtFor(desk.short(player)) : t.scoring.courtHelp}
            </p>
            <div className="hz-hoops">
              {scores.map((action) => key(action, true))}
              {actions.map((action) => key(action, false))}
            </div>
            <Tray
              keys={[
                {
                  icon: "ArrowLeftRight",
                  label: t.scoring.sub,
                  run: () => setOpen({ panel: "side" }),
                  off: Boolean(desk.fixing),
                },
                {
                  icon: "Clock",
                  label: t.scoring.timeout,
                  run: () => setOpen({ panel: "timeout" }),
                },
                {
                  icon: "Whistle",
                  label: t.scoring.endQuarter,
                  run: () => setOpen({ panel: "end" }),
                  off: Boolean(desk.fixing),
                },
              ]}
            />
          </>
        )}
        {open?.panel === "assist" && (
          <Panel
            title={t.scoring.whoSetUp}
            sub={t.scoring.scored(desk.short(open.shooter))}
            skip={t.scoring.noAssist}
            onSkip={close}
          >
            <PlayerKeys
              desk={desk}
              label={t.scoring.whoSetUp}
              players={onNow(desk, open.side).filter((id) => id !== open.shooter)}
              onPick={async (id) => {
                const assist = { team: open.side.id, player: id, shot: open.shot };
                if (await desk.enter("basketball.assist", assist)) close();
              }}
            />
          </Panel>
        )}
        {(open?.panel === "side" || open?.panel === "timeout") && (
          <Panel
            title={open.panel === "side" ? t.scoring.whichSide : t.scoring.whoseTimeout}
            onClose={close}
          >
            <SideKeys
              desk={desk}
              onPick={async (side) => {
                if (open.panel === "side") return setOpen({ panel: "swap", side });
                if (await desk.enter("basketball.timeout", { team: side.id })) close();
              }}
            >
              {(at) =>
                open.panel === "side"
                  ? t.scoring.onBench(offNow(desk, desk.sides[at] as Side).length)
                  : t.scoring.timeouts(state.timeouts[at] ?? 0)
              }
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
        {open?.panel === "end" && (
          <EndPeriod {...props} title={t.scoring.end(period(state.clock.period))} />
        )}
      </FieldBody>
    </div>
  );
}
