import { type ReactNode, useState } from "react";
import type { Board, Clock, Court } from "../../data/gen/engine";
import { countDown, countUp, useNow } from "../../lib/clock";
import { t } from "../../strings.en";
import { Crest, Odometer } from "../../ui/brand";
import { Button, HoldButton } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import { Badge } from "../../ui/layout";
import { buzz } from "../../ui/motion";
import type { Desk, PanelProps, Side } from "./desk";
import { EachSide, LastEntry, Panel, PlayerKeys } from "./parts";

type Clocked = { clock: Clock };

export function ClockKey<S extends Clocked>({
  desk,
  down,
  name,
}: {
  desk: Desk<S>;
  down?: boolean;
  name: string;
}) {
  const { clock } = desk.state;
  const now = useNow(clock.running);
  if (!clock.open) return <Badge>{name}</Badge>;
  const time = down ? countDown(clock, now) : countUp(clock, now);
  return (
    <button
      type="button"
      className="ck"
      aria-label={clock.running ? t.scoring.pauseClock : t.scoring.startClock}
      onClick={() => {
        buzz(8);
        void desk.enter(`${desk.sport}.clock_${clock.running ? "pause" : "resume"}`, {});
      }}
    >
      <span className="ic">
        <Icon name={clock.running ? "Pause" : "Play"} size={18} />
      </span>
      <b className="hz-num">{time}</b>
      <span className="hz-onsky pr">{clock.running ? name : t.scoring.paused}</span>
    </button>
  );
}

export function FieldHead<S>({
  desk,
  lead,
  corner,
  under,
}: {
  desk: Desk<S>;
  lead: ReactNode;
  corner: ReactNode;
  under: (at: number) => ReactNode;
}) {
  const [home, away] = desk.snapshot.board.teams as [
    Board["teams"][number],
    Board["teams"][number],
  ];
  return (
    <div className="hz-sky ocean hd">
      <div className="hz-row hz-between">
        {lead}
        {corner}
      </div>
      <div className="vs">
        <Face side={desk.sides[0]}>{under(0)}</Face>
        <div
          className="sc"
          role="img"
          aria-label={`${home.name} ${home.score}, ${away.name} ${away.score}`}
        >
          <Odometer value={home.score} />
          <i />
          <Odometer value={away.score} />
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
    <div className="tray">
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

export function SideKeys<S>({
  desk,
  onPick,
  children,
  barred,
}: {
  desk: Desk<S>;
  onPick: (side: Side) => void;
  children: (at: number) => ReactNode;
  barred?: (at: number) => boolean;
}) {
  return (
    <EachSide desk={desk}>
      {(side, at) => (
        <button
          type="button"
          className="hz-key big"
          disabled={barred?.(at)}
          aria-label={side.name}
          onClick={() => onPick(side)}
        >
          {children(at)}
        </button>
      )}
    </EachSide>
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
}: PanelProps<S> & { side: Side; playing: string[]; bench: string[]; leaving?: string }) {
  const [off, setOff] = useState(leaving);
  const type = `${desk.sport}.substitution`;
  const wrong = desk.problems(type, off ? bench.map((on) => ({ team: side.id, off, on })) : []);
  if (!off)
    return (
      <Panel title={t.scoring.whoGoesOff} sub={side.name} onClose={close}>
        <PlayerKeys desk={desk} label={t.scoring.whoGoesOff} players={playing} onPick={setOff} />
      </Panel>
    );
  return (
    <Panel
      title={t.scoring.whoComesOn}
      sub={t.scoring.goesOff(desk.short(off))}
      onClose={leaving ? undefined : close}
    >
      <PlayerKeys
        desk={desk}
        label={t.scoring.whoComesOn}
        players={bench.filter((_, i) => !wrong[i])}
        onPick={async (on) => {
          if (await desk.enter(type, { team: side.id, off, on })) close();
        }}
      />
      {wrong[0] && wrong.every(Boolean) && <p className="text-live m-0">{wrong[0]}</p>}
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
