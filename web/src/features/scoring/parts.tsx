import { type CSSProperties, type ReactNode, useEffect, useRef } from "react";
import { t } from "../../strings.en";
import { Avatar, autoCrest, Crest, inkOn } from "../../ui/brand";
import { Button, IconButton } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import type { Desk, Side } from "./desk";

export function Panel({
  title,
  sub,
  onClose,
  skip,
  onSkip,
  children,
}: {
  title: string;
  sub?: ReactNode;
  onClose?: () => void;
  skip?: string;
  onSkip?: () => void;
  children?: ReactNode;
}) {
  const heading = useRef<HTMLElement>(null);
  useEffect(() => heading.current?.focus({ preventScroll: true }), []);
  return (
    <section className="hz-col gap-3" aria-label={title}>
      <div className="hz-row min-h-14">
        <span className="hz-grow">
          <b ref={heading} className="hz-h type-title block outline-none" tabIndex={-1}>
            {title}
          </b>
          {sub && <span className="type-callout text-muted block">{sub}</span>}
        </span>
        {onSkip && <Button onClick={onSkip}>{skip ?? t.common.skip}</Button>}
        {onClose && <IconButton icon="X" label={t.scoring.toPad} onClick={onClose} />}
      </div>
      {children}
    </section>
  );
}

type Keys<S> = {
  desk: Desk<S>;
  players: string[];
  onPick: (player: string) => void;
  chosen?: string[];
  note?: (player: string) => ReactNode;
  barred?: (player: string) => boolean;
  label: string;
};

export function PlayerKeys<S>({ desk, players, onPick, chosen, note, barred, label }: Keys<S>) {
  if (players.length === 0) return <p className="text-muted m-0">{t.scoring.nobody}</p>;
  return (
    <fieldset className="hz-who" aria-label={label}>
      {players.map((id) => {
        const place = chosen?.indexOf(id) ?? -1;
        return (
          <button
            key={id}
            type="button"
            className="hz-key"
            aria-pressed={chosen ? place >= 0 : undefined}
            disabled={barred?.(id)}
            onClick={() => onPick(id)}
          >
            {place >= 0 && <span className="no">{place + 1}</span>}
            <Avatar id={desk.face(id)} size="sm" />
            <span className="hz-trunc">{desk.short(id)}</span>
            {note?.(id)}
          </button>
        );
      })}
    </fieldset>
  );
}

export function sideStyle(side: Side): CSSProperties {
  const color = side.crest?.a ?? autoCrest(side.name).a;
  return { "--tc": color, color: inkOn(color) } as CSSProperties;
}

export function SideName({ side }: { side: Side }) {
  return (
    <span className="hz-row gap-2 justify-center min-w-0">
      <Crest name={side.name} crest={side.crest} size="sm" />
      <b className="hz-trunc">{side.name}</b>
    </span>
  );
}

export function EachSide<S>({
  desk,
  children,
}: {
  desk: Desk<S>;
  children: (side: Side, at: number) => ReactNode;
}) {
  return (
    <div className="hz-grid2 items-start">
      {desk.sides.map((side, at) => (
        <div key={side.id} className="hz-col gap-2.5 min-w-0">
          <SideName side={side} />
          {children(side, at)}
        </div>
      ))}
    </div>
  );
}

export function Undo({ text, onUndo }: { text: string; onUndo: () => void }) {
  return (
    <button type="button" className="undo" disabled={!text} onClick={onUndo}>
      <Icon name="RotateCcw" size={18} />
      <span className="hz-trunc">{text ? t.scoring.undo(text) : t.scoring.nothing}</span>
    </button>
  );
}

export function LastEntry({
  text,
  onUndo,
  children,
}: {
  text: string;
  onUndo: () => void;
  children?: ReactNode;
}) {
  return (
    <div className="last">
      <span className="hz-grow tx" aria-live="polite">
        {text || <span className="text-muted">{t.scoring.begin}</span>}
      </span>
      {children}
      <Button
        size="sm"
        icon="RotateCcw"
        disabled={!text}
        aria-label={text ? t.scoring.undo(text) : t.scoring.nothing}
        onClick={onUndo}
      >
        {t.common.undo}
      </Button>
    </div>
  );
}
