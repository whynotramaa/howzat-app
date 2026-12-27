import { type CSSProperties, type ReactNode, useEffect, useRef } from "react";
import { t } from "../../strings.en";
import { Avatar, autoCrest, Crest, inkOn } from "../../ui/brand";
import { Button, IconButton, IconLink } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import type { Desk, Side } from "./desk";

export function Panel({
  title,
  sub,
  onClose,
  onBack,
  skip,
  onSkip,
  children,
}: {
  title: string;
  sub?: ReactNode;
  onClose?: () => void;
  onBack?: () => void;
  skip?: string;
  onSkip?: () => void;
  children?: ReactNode;
}) {
  const heading = useRef<HTMLElement>(null);
  useEffect(() => heading.current?.focus({ preventScroll: true }), []);
  return (
    <section className="hz-col gap-3" aria-label={title}>
      <div className="hz-row min-h-14">
        {onBack && <IconButton icon="ChevronLeft" label={t.common.back} onClick={onBack} />}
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
  why?: (player: string) => string;
  label: string;
};

export function PlayerKeys<S>({
  desk,
  players,
  onPick,
  chosen,
  note,
  barred,
  why,
  label,
}: Keys<S>) {
  if (players.length === 0) return <p className="text-muted m-0">{t.scoring.nobody}</p>;
  const reasons = [...new Set(players.map((id) => why?.(id)).filter(Boolean))];
  return (
    <>
      <fieldset className="hz-who" aria-label={label}>
        {players.map((id) => {
          const place = chosen?.indexOf(id) ?? -1;
          return (
            <button
              key={id}
              type="button"
              className="hz-key"
              aria-pressed={chosen ? place >= 0 : undefined}
              disabled={barred?.(id) || Boolean(why?.(id))}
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
      {reasons.map((reason) => (
        <p key={reason} className="type-callout text-muted m-0">
          {reason}
        </p>
      ))}
    </>
  );
}

const colorsOf = ({ crest, name }: Side) => (crest?.shape ? crest : autoCrest(name));

export function sideStyle(sides: [Side, Side], at: number): CSSProperties {
  const [home, away] = sides.map(colorsOf);
  const mine = at === 0 ? home : away;
  const color = (at === 1 && home?.a === away?.a ? mine?.c : mine?.a) ?? "";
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
  bare,
  children,
}: {
  desk: Desk<S>;
  bare?: boolean;
  children: (side: Side, at: number) => ReactNode;
}) {
  return (
    <div className="hz-grid2 items-start">
      {desk.sides.map((side, at) => (
        <div key={side.id} className="hz-col gap-2.5 min-w-0">
          {!bare && <SideName side={side} />}
          {children(side, at)}
        </div>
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
  children?: (at: number) => ReactNode;
  barred?: (side: Side) => boolean;
}) {
  return (
    <EachSide desk={desk} bare>
      {(side, at) => (
        <button
          type="button"
          className="hz-key side"
          disabled={barred?.(side)}
          onClick={() => onPick(side)}
        >
          <Crest name={side.name} crest={side.crest} />
          <span className="max-w-full wrap-anywhere">{side.name}</span>
          {children && <small>{children(at)}</small>}
        </button>
      )}
    </EachSide>
  );
}

export const Leave = ({ match }: { match: string }) => (
  <IconLink icon="ChevronLeft" label={t.scoring.leave} to={`/matches/${match}`} />
);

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
