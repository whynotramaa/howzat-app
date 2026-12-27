import { type CSSProperties, type ReactNode, useState } from "react";
import type { Board, Clock, Court } from "../../data/gen/engine";
import { countDown, countUp, useNow } from "../../lib/clock";
import { t } from "../../strings.en";
import { Crest, Odometer } from "../../ui/brand";
import { Button, HoldButton } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import { buzz } from "../../ui/motion";
import type { Desk, PanelProps, Side } from "./desk";
import { LastEntry, Panel, PlayerKeys } from "./parts";

type Clocked = { clock: Clock };

export function ClockKey<S extends Clocked>({ desk, down }: { desk: Desk<S>; down?: boolean }) {
  const { clock } = desk.state;
  const now = useNow(clock.running);
  if (!clock.open) return null;
  const time = down ? countDown(clock, now) : countUp(clock, now);
  return (
    <button
      type="button"
      className={`ck${clock.running ? "" : " still"}`}
      aria-label={clock.running ? t.scoring.pauseClock : t.scoring.startClock}
      onClick={() => {
        buzz(8);
        void desk.enter(`${desk.sport}.clock_${clock.running ? "pause" : "resume"}`, {});
      }}
    >
      <Icon name={clock.running ? "Pause" : "Play"} size={18} />
      <b className="hz-num">{time}</b>
      {!clock.running && <span>{t.scoring.paused}</span>}
    </button>
  );
}

export type Corners = { leave: ReactNode; corner: ReactNode };

export function FieldHead<S>({
  desk,
  leave,
  corner,
  clock,
  under,
}: Corners & {
  desk: Desk<S>;
  clock?: ReactNode;
  under: (at: number) => ReactNode;
}) {
  const [home, away] = desk.snapshot.board.teams as [
    Board["teams"][number],
    Board["teams"][number],
  ];
  return (
    <div className="hz-sky ocean hd">
      <div className="hz-row gap-2">
        {leave}
        <b className="hz-grow type-label">{desk.snapshot.board.status}</b>
        {corner}
      </div>
      <div className="vs">
        <Face side={desk.sides[0]}>{under(0)}</Face>
        <div className="mid">
          <div
            className="sc"
            role="img"
            aria-label={`${home.name} ${home.score}, ${away.name} ${away.score}`}
          >
            <Odometer value={home.score} />
            <i />
            <Odometer value={away.score} />
          </div>
          {clock}
        </div>
        <Face side={desk.sides[1]}>{under(1)}</Face>
      </div>
    </div>
  );
}

function Face({ side, children }: { side: Side; children: ReactNode }) {
  return (
    <div className="tmx min-w-0">
      <Crest name={side.name} crest={side.crest} size="lg" />
      <b className="wrap-anywhere">{side.name}</b>
      <span className="rc">{children}</span>
    </div>
  );
}

export function FieldBody<S>({
  desk,
  onUndo,
  children,
}: {
  desk: Desk<S>;
  onUndo: () => void;
  children: ReactNode;
}) {
  return (
    <div className="bd pt-3">
      {!desk.fixing && <LastEntry text={desk.snapshot.undo} onUndo={onUndo} />}
      <div className="main">{children}</div>
    </div>
  );
}

export type TrayKey = { icon: IconName; label: string; run: () => void; off?: boolean };

export function Tray({ keys }: { keys: TrayKey[] }) {
  return (
    <div className="tray" style={{ "--n": keys.length } as CSSProperties}>
      {keys.map(({ icon, label, run, off }) => (
        <button
          key={label}
          type="button"
          className="hz-key"
          disabled={off}
          onClick={() => {
            buzz(6);
            run();
          }}
        >
          <Icon name={icon} size={20} />
          {label}
        </button>
      ))}
    </div>
  );
}

export const everyone = (side: Side) => side.players.map((p) => p.id);

export function onNow(desk: Desk<{ courts: Court[] }>, side: Side): string[] {
  if (desk.fixing) return everyone(side);
  const court = desk.state.courts[desk.sides.indexOf(side)];
  return everyone(side).filter((id) => court && id in court.on);
}

export const offNow = (desk: Desk<{ courts: Court[] }>, side: Side) =>
  everyone(side).filter((id) => {
    const court = desk.state.courts[desk.sides.indexOf(side)];
    return court && !(id in court.on) && !court.barred[id];
  });

export const other = <S,>(desk: Desk<S>, side: Side) =>
  desk.sides[0] === side ? desk.sides[1] : desk.sides[0];

export function SwapPanel<S>({
  desk,
  close,
  side,
  playing,
  bench,
  leaving = "",
  extra,
  top,
}: PanelProps<S> & {
  side: Side;
  playing: string[];
  bench: string[];
  leaving?: string;
  extra?: object;
  top?: ReactNode;
}) {
  const [off, setOff] = useState(leaving);
  const type = `${desk.sport}.substitution`;
  const swap = (from: string, on: string) => ({ team: side.id, off: from, on, ...extra });
  const from = off ? [off] : playing;
  const wrong = desk.problems(
    type,
    from.flatMap((id) => bench.map((on) => swap(id, on))),
  );
  const stopped = (at: number) => {
    const row = wrong.slice(at * bench.length, (at + 1) * bench.length);
    return row.every(Boolean) ? (row[0] ?? "") : "";
  };
  if (bench.length === 0)
    return (
      <Panel title={t.scoring.sub} sub={side.name} onClose={close}>
        <p className="text-muted m-0">{t.scoring.noBench}</p>
      </Panel>
    );
  if (!off)
    return (
      <Panel title={t.scoring.whoGoesOff} sub={side.name} onClose={close}>
        {top}
        <PlayerKeys
          desk={desk}
          label={t.scoring.whoGoesOff}
          players={playing}
          why={(id) => stopped(playing.indexOf(id))}
          onPick={setOff}
        />
      </Panel>
    );
  return (
    <Panel
      title={t.scoring.whoComesOn}
      sub={t.scoring.goesOff(desk.short(off))}
      onBack={leaving ? undefined : () => setOff("")}
    >
      <PlayerKeys
        desk={desk}
        label={t.scoring.whoComesOn}
        players={bench}
        why={(id) => wrong[bench.indexOf(id)] ?? ""}
        onPick={async (on) => {
          if (await desk.enter(type, swap(off, on))) close();
        }}
      />
    </Panel>
  );
}

export function EndPeriod<S>({ desk, close, title }: PanelProps<S> & { title: string }) {
  return (
    <Panel title={title} sub={t.scoring.canUndo} onClose={close}>
      <HoldButton
        icon="Whistle"
        onHold={async () => {
          if (await desk.enter(`${desk.sport}.period_end`, {})) close();
        }}
      >
        {t.scoring.holdToEnd}
      </HoldButton>
    </Panel>
  );
}

export function StartPeriod<S>({ desk, title }: { desk: Desk<S>; title: string }) {
  return (
    <Panel title={title} sub={t.scoring.startHelp}>
      <Button
        kind="primary"
        size="lg"
        full
        icon="Whistle"
        onClick={() => void desk.enter(`${desk.sport}.period_start`, {})}
      >
        {t.scoring.startNow}
      </Button>
    </Panel>
  );
}
