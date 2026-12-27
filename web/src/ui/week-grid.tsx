import type { CSSProperties, MouseEvent } from "react";
import { Icon } from "./icon";
import { buzz } from "./motion";

export type Block = {
  id: string;
  day: number;
  from: number;
  to: number;
  label: string;
  spoken: string;
  hue: number;
  faded?: boolean;
  dim?: boolean;
  done?: boolean;
};
export type Head = {
  key: string;
  name: string;
  date?: number;
  today?: boolean;
  off?: string;
  add?: string;
};

const hourHigh = 64;
const foldHigh = 26;
const foldFrom = 2;
const hues = 4;
const slot = 30;
const tone = (hue: number) => (hue < 0 ? "m" : `c${hue % hues}`);
const tall = 60;

type Band = { hour: number; hours: number; top: number; high: number; folded: boolean };

export const minutes = (time: string) => Number(time.slice(0, 2)) * 60 + Number(time.slice(3, 5));

export const hourName = (minute: number) =>
  `${String(Math.floor(minute / 60)).padStart(2, "0")}:${String(minute % 60).padStart(2, "0")}`;

function bandsOf(blocks: Block[]): Band[] {
  const first = Math.floor(Math.min(...blocks.map((b) => b.from)) / 60);
  const last = Math.ceil(Math.max(...blocks.map((b) => b.to)) / 60);
  const busy = (hour: number) => blocks.some((b) => b.from < (hour + 1) * 60 && b.to > hour * 60);
  const bands: Band[] = [];
  let top = 0;
  for (let hour = first; hour < last; ) {
    let hours = 1;
    if (!busy(hour)) while (hour + hours < last && !busy(hour + hours)) hours++;
    const folded = !busy(hour) && hours >= foldFrom;
    if (!folded) hours = 1;
    const high = folded ? foldHigh : hourHigh;
    bands.push({ hour, hours, top, high, folded });
    top += high;
    hour += hours;
  }
  return bands;
}

function lanesOf(blocks: Block[]) {
  const placed: { block: Block; lane: number; group: number }[] = [];
  const widths: number[] = [];
  let ends: number[] = [];
  let group = -1;
  for (const block of blocks.toSorted((a, b) => a.from - b.from || a.to - b.to)) {
    if (ends.every((end) => end <= block.from)) {
      ends = [];
      group++;
    }
    const free = ends.findIndex((end) => end <= block.from);
    const lane = free < 0 ? ends.length : free;
    ends[lane] = block.to;
    widths[group] = Math.max(widths[group] ?? 0, lane + 1);
    placed.push({ block, lane, group });
  }
  return placed.map(({ block, lane, group: at }) => ({ block, lane, of: widths[at] ?? 1 }));
}

export function WeekGrid({
  label,
  heads,
  blocks,
  value,
  now,
  onPick,
  onAdd,
}: {
  label: string;
  heads: Head[];
  blocks: Block[];
  value?: string;
  now?: number;
  onPick: (id: string) => void;
  onAdd?: (day: number, minute: number) => void;
}) {
  const bands = bandsOf(blocks);
  const high = bands.reduce((sum, band) => sum + band.high, 0);
  const at = (minute: number) => {
    const band = bands.findLast((b) => b.hour * 60 <= minute) ?? bands[0];
    if (!band) return 0;
    return band.top + ((minute - band.hour * 60) / (band.hours * 60)) * band.high;
  };
  const minuteAt = (y: number) => {
    const band = bands.findLast((b) => b.top <= y) ?? bands[0];
    if (!band) return 0;
    const minute = band.hour * 60 + ((y - band.top) / band.high) * band.hours * 60;
    return Math.floor(minute / slot) * slot;
  };
  const add = (day: number) => (event: MouseEvent<HTMLButtonElement>) => {
    const y = event.detail ? event.clientY - event.currentTarget.getBoundingClientRect().top : 0;
    onAdd?.(day, minuteAt(y));
  };
  const ends = bands.at(-1);
  const inside =
    now !== undefined && ends && now >= (bands[0]?.hour ?? 0) * 60 && now <= (ends.hour + 1) * 60;
  return (
    <section className="hz-grid" aria-label={label}>
      <div className="heads">
        <span />
        {heads.map((head) => (
          <span key={head.key} className={head.today ? "today" : undefined}>
            {head.name}
            {head.date !== undefined && <b>{head.date}</b>}
          </span>
        ))}
      </div>
      <div className="body" style={{ height: high }}>
        <div className="hours" aria-hidden="true">
          {bands.map((band) => (
            <span key={band.hour} style={{ top: band.top }}>
              {hourName(band.hour * 60)}
            </span>
          ))}
        </div>
        {bands.map((band) => (
          <i
            key={band.hour}
            className={band.folded ? "fold" : "rule"}
            style={{ top: band.top, height: band.high }}
          />
        ))}
        {heads.map((head, day) => (
          <div
            key={head.key}
            className={`day${head.today ? " today" : ""}${head.off ? " off" : ""}`}
          >
            {head.add && onAdd && (
              <button type="button" className="slot" aria-label={head.add} onClick={add(day)} />
            )}
            {head.today && inside && <i className="now" style={{ top: at(now) }} />}
            {lanesOf(blocks.filter((b) => b.day === day)).map(({ block, lane, of }) => (
              <button
                key={block.id}
                type="button"
                className={`${tone(block.hue)}${block.faded ? " faded" : ""}${block.dim ? " dim" : ""}`}
                aria-pressed={value === block.id}
                aria-label={block.spoken}
                style={
                  {
                    top: at(block.from),
                    height: at(block.to) - at(block.from),
                    "--lane": lane,
                    "--of": of,
                  } as CSSProperties
                }
                onClick={() => {
                  buzz(6);
                  onPick(block.id);
                }}
              >
                {of < 3 && <span>{block.label}</span>}
                {of === 1 && block.to - block.from >= tall && <small>{hourName(block.from)}</small>}
                {of === 1 && block.done && <Icon name="Check" size={14} />}
              </button>
            ))}
          </div>
        ))}
      </div>
    </section>
  );
}

export function shortLabels(names: string[]): Map<string, string> {
  return new Map(
    names.map((name) => {
      const age = name.match(/(?:under|u)[ -]?(\d+)/i)?.[1];
      return [name, age ? `U${age}` : name.slice(0, 3)];
    }),
  );
}

export function Filter({
  label,
  names,
  match,
  value,
  onChange,
}: {
  label: string;
  names: string[];
  match?: string;
  value: string;
  onChange: (name: string) => void;
}) {
  return (
    <fieldset className="hz-filter" aria-label={label}>
      {names.map((name, i) => (
        <button
          key={name}
          type="button"
          aria-pressed={value === name}
          onClick={() => onChange(value === name ? "" : name)}
        >
          <i className={tone(name === match ? -1 : i)} />
          {name}
        </button>
      ))}
    </fieldset>
  );
}

export type Day = {
  key: string;
  date: number;
  spoken: string;
  outside: boolean;
  today: boolean;
  off: boolean;
  hues: number[];
};

const barsMost = 4;

export function MonthGrid({
  label,
  names,
  days,
  value,
  onPick,
}: {
  label: string;
  names: string[];
  days: Day[];
  value: string;
  onPick: (day: string) => void;
}) {
  return (
    <section className="hz-month" aria-label={label}>
      {names.map((name) => (
        <span key={name}>{name}</span>
      ))}
      {days.map((day) => (
        <button
          key={day.key}
          type="button"
          aria-label={day.spoken}
          aria-pressed={day.key === value}
          className={`${day.outside ? "out" : ""}${day.today ? " today" : ""}${day.off ? " off" : ""}`}
          onClick={() => {
            buzz(6);
            onPick(day.key);
          }}
        >
          <b>{day.date}</b>
          {day.hues.slice(0, barsMost).map((hue, i) => (
            <i key={`${i}/${hue}`} className={tone(hue)} />
          ))}
        </button>
      ))}
    </section>
  );
}
