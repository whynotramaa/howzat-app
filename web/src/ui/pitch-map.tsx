import { useId, useMemo, useState } from "react";
import type { PitchCell, PitchMap, PitchSpot } from "../data/gen/engine";
import { t } from "../strings.en";
import { type Aimed, useAim } from "./aim";
import { pressable } from "./analysis";
import { Segmented } from "./controls";
import { buzz, clamp } from "./motion";

type View = "balls" | "runs" | "wickets" | "nets";
export type Spot = Pick<PitchSpot, "length" | "line" | "x" | "y">;

const size = { wide: 360, high: 420 };
const middle = 230;
const strip = { top: 100, foot: 408 };
const fullToss = 6;
type Box = { length: number; top: number; deep: number };
const boxes: Box[] = [
  { length: 5, top: 124, deep: 38 },
  { length: 4, top: 162, deep: 46 },
  { length: 3, top: 208, deep: 54 },
  { length: 2, top: 262, deep: 60 },
  { length: 1, top: 322, deep: 72 },
];
const air = { length: fullToss, top: 33, deep: 37 };

const half = (y: number) => 62 + ((y - 86) / 322) * 58;
const across = (lane: number, y: number) => middle + ((lane * 2) / 3 - 1) * half(y);

const airWide = 52;
const tossed = (from: number, to: number) => {
  const [left, right] = [from, to].map((lane) => middle + (lane - 1.5) * airWide);
  return `M${left} ${air.top}H${right}V${air.top + air.deep}H${left}Z`;
};

const quad = (from: number, to: number, top: number, foot: number) =>
  `M${across(from, top)} ${top}L${across(to, top)} ${top}L${across(to, foot)} ${foot}L${across(from, foot)} ${foot}Z`;

function placeOf(spot: Spot): [number, number] | undefined {
  const box = boxes.find((b) => b.length === spot.length);
  if (!box) return undefined;
  const y = box.top + box.deep * (1 - (spot.y || 50) / 100);
  return [across(spot.line - 1 + (spot.x || 50) / 100, y), y];
}

const near = 97;
const laneOf = (lane: number) => clamp(Math.floor(lane), 0, 2);

function landed({ x, y }: Aimed): { spot: Spot; at: Aimed } {
  if (y < near) {
    const wide = airWide * 1.5;
    const at = {
      x: clamp(x, middle - wide, middle + wide),
      y: clamp(y, air.top, air.top + air.deep),
    };
    const line = laneOf((at.x - middle) / airWide + 1.5) + 1;
    return { at, spot: { length: fullToss, line, x: 0, y: 0 } };
  }
  const [first, last] = [boxes[0], boxes[boxes.length - 1]] as [Box, Box];
  const down = clamp(y, first.top, last.top + last.deep);
  const box = boxes.findLast((b) => down >= b.top) ?? first;
  const lane = clamp((((x - middle) / half(down) + 1) * 3) / 2, 0, 3);
  const line = laneOf(lane) + 1;
  return {
    at: { x: across(lane, down), y: down },
    spot: {
      length: box.length,
      line,
      x: Math.round(clamp((lane - line + 1) * 100, 1, 99)),
      y: Math.round(clamp((1 - (down - box.top) / box.deep) * 100, 1, 99)),
    },
  };
}

const mownAt = (lane: number) => {
  const far = middle + lane * 74;
  const near = middle + lane * 132;
  return `M${far - 37} 0H${far + 37}L${near + 66} ${size.high}H${near - 66}Z`;
};

type Point = { x: number; y: number; weight: number };

const grain = 2;
const hottestAt = 3;
const stops = [1, 2, 3, 4, 5];

function rampOf(): [number, number, number][] {
  const css = getComputedStyle(document.documentElement);
  return stops.map((n) => {
    const hex = Number.parseInt(css.getPropertyValue(`--heat-${n}`).trim().slice(1), 16);
    return [hex >> 16, (hex >> 8) & 255, hex & 255];
  });
}

function densityOf(points: Point[], wide: number, high: number) {
  const heat = new Float32Array(wide * high);
  for (const point of points) {
    const spreadX = half(point.y) * 0.24;
    const spreadY = 14 + ((point.y - strip.top) / (strip.foot - strip.top)) * 12;
    const from = Math.max(Math.floor((point.y - spreadY * 3) / grain), 0);
    const to = Math.min(Math.ceil((point.y + spreadY * 3) / grain), high);
    for (let row = from; row < to; row++) {
      const down = ((row * grain - point.y) / spreadY) ** 2;
      for (let col = 0; col < wide; col++) {
        const side = ((col * grain - point.x) / spreadX) ** 2;
        if (side + down < 9)
          heat[row * wide + col] =
            (heat[row * wide + col] ?? 0) + point.weight * Math.exp(-(side + down) / 2);
      }
    }
  }
  return heat;
}

function glowOf(points: Point[]): string {
  const [wide, high] = [size.wide / grain, size.high / grain];
  const canvas = document.createElement("canvas");
  canvas.width = wide;
  canvas.height = high;
  const pen = canvas.getContext("2d");
  if (!pen || points.length === 0) return "";
  const heat = densityOf(points, wide, high);
  const usual = points.reduce((sum, p) => sum + p.weight, 0) / points.length;
  const most = heat.reduce((a, b) => Math.max(a, b), usual * hottestAt);
  const ramp = rampOf();
  const picture = pen.createImageData(wide, high);
  heat.forEach((value, i) => {
    const level = value / most;
    const at = clamp(level, 0, 0.999) * (ramp.length - 1);
    const [low, up] = [ramp[Math.floor(at)], ramp[Math.floor(at) + 1]];
    if (!low || !up) return;
    const part = at % 1;
    low.forEach((from, channel) => {
      picture.data[i * 4 + channel] = from + ((up[channel] ?? from) - from) * part;
    });
    picture.data[i * 4 + 3] = clamp((level - 0.04) / 0.4, 0, 1) * 205;
  });
  pen.putImageData(picture, 0, 0);
  return canvas.toDataURL();
}

const cracks = [
  "M196 208l7 9-3 11 8 12-2 10 6 9M203 217l9 3 5 8",
  "M284 236l-5 12 6 9-7 13 3 12M285 257l10 5 2 9",
  "M176 322l10 6 2 12 9 8-1 12M188 340l-9 7",
  "M262 330l-4 11 8 8-2 14M266 349l12 4",
];

const scuffs: [x: number, y: number, wide: number, high: number][] = [
  [188, 152, 17, 9],
  [268, 156, 19, 10],
  [204, 168, 12, 6],
  [230, 398, 46, 9],
];

const people = Array.from({ length: 132 }, (_, i) => ({
  x: 3 + (i % 44) * 8.2 + (Math.floor(i / 44) % 2) * 4,
  y: 5 + Math.floor(i / 44) * 7,
  tone: (i * 7) % 5,
}));

function Paints({ id }: { id: string }) {
  return (
    <defs>
      <clipPath id={id}>
        <path d={quad(0, 3, strip.top, strip.foot)} />
      </clipPath>
      <clipPath id={`${id}f`}>
        <rect width={size.wide} height={size.high} rx="18" />
      </clipPath>
      <linearGradient id={`${id}b`} x1="0" x2="0" y1="0" y2="1">
        <stop offset="0" className="far" />
        <stop offset="1" className="near" />
      </linearGradient>
      <linearGradient id={`${id}s`} x1="0" x2="1" y1="0" y2="0">
        <stop offset="0" className="lit" />
        <stop offset="1" className="dim" />
      </linearGradient>
      <radialGradient id={`${id}o`} cx="0.35" cy="0.3" r="0.8">
        <stop offset="0" className="shine" />
        <stop offset="1" className="leather" />
      </radialGradient>
      <radialGradient id={`${id}v`} cx="0.62" cy="0.5" r="0.78">
        <stop offset="0.45" className="clear" />
        <stop offset="1" className="shade" />
      </radialGradient>
      <filter id={`${id}g`} x="0" y="0" width="1" height="1">
        <feTurbulence type="fractalNoise" baseFrequency="0.5 0.16" numOctaves="4" seed="4" />
        <feColorMatrix values="0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0.95 -0.42" result="speck" />
        <feFlood className="grain" />
        <feComposite in2="speck" operator="in" />
      </filter>
      <filter id={`${id}t`} x="0" y="0" width="1" height="1">
        <feTurbulence type="fractalNoise" baseFrequency="0.7 0.4" numOctaves="2" seed="9" />
        <feColorMatrix values="0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 1.6 -0.72" result="speck" />
        <feFlood className="grass" />
        <feComposite in2="speck" operator="in" />
      </filter>
      <filter id={`${id}u`} x="-0.5" y="-0.5" width="2" height="2">
        <feGaussianBlur stdDeviation="4" />
      </filter>
    </defs>
  );
}

function Field({ id, rough }: { id: string; rough?: boolean }) {
  return (
    <>
      <Paints id={id} />
      <g clipPath={`url(#${id}f)`} pointerEvents="none">
        <rect className="turf" width={size.wide} height={size.high} />
        {[-3, -1, 1, 3].map((lane) => (
          <path key={lane} className="mown" d={mownAt(lane)} />
        ))}
        {rough && <rect width={size.wide} height={size.high} filter={`url(#${id}t)`} />}
        <path className="stand" d="M0 0H360V25Q180 15 0 25Z" />
        {people.map((one) => (
          <circle
            key={`${one.x}/${one.y}`}
            className={`fan f${one.tone}`}
            cx={one.x}
            cy={one.y}
            r="2.1"
          />
        ))}
        <path className="boards" d="M0 25Q180 15 360 25V33Q180 23 0 33Z" />
        <path className="rope" d="M0 41Q180 30 360 41" />
        <rect width={size.wide} height={size.high} fill={`url(#${id}v)`} />
        <path
          className="lift"
          d={quad(-0.1, 3.16, strip.top - 2, strip.foot + 7)}
          filter={`url(#${id}u)`}
        />
        <path className="fringe" d={quad(-0.09, 3.09, strip.top - 3, strip.foot + 2)} />
      </g>
      <g clipPath={`url(#${id})`} pointerEvents="none">
        <path d={quad(0, 3, strip.top, strip.foot)} fill={`url(#${id}b)`} />
        <path className="worn" d={quad(0.95, 2.05, strip.top, strip.foot)} />
        {rough && <rect width={size.wide} height={size.high} filter={`url(#${id}g)`} />}
        {scuffs.map(([x, y, wide, high]) => (
          <ellipse
            key={y}
            className="scuff"
            cx={x}
            cy={y}
            rx={wide}
            ry={high}
            filter={`url(#${id}u)`}
          />
        ))}
        {cracks.map((path) => (
          <path key={path} className="crack" d={path} />
        ))}
      </g>
    </>
  );
}

function Wicket({ id }: { id: string }) {
  const crease = (y: number, wide: number) => (
    <line
      className="crease"
      x1={middle - half(y) * wide}
      x2={middle + half(y) * wide}
      y1={y}
      y2={y}
    />
  );
  return (
    <g className="wicket">
      {crease(119, 0.86)}
      {crease(142, 1.14)}
      {[-1, 1].map((side) => (
        <line
          key={side}
          className="crease"
          x1={middle + side * half(119) * 0.86}
          x2={middle + side * half(148) * 0.9}
          y1="112"
          y2="148"
        />
      ))}
      <path className="cast" d="M221 119L240 119L276 137L256 138Z" />
      {[-9, 0, 9].map((x) => (
        <g key={x}>
          <ellipse className="hole" cx={middle + x} cy="119.5" rx="4" ry="1.6" />
          <rect
            x={middle + x - 2.6}
            y="78"
            width="5.2"
            height="41.5"
            rx="2.2"
            fill={`url(#${id}s)`}
          />
        </g>
      ))}
      {[-9, 0].map((x) => (
        <rect
          key={x}
          className="bail"
          x={middle + x + 0.5}
          y="75.5"
          width="8"
          height="3.4"
          rx="1.7"
        />
      ))}
    </g>
  );
}

const Ball = ({ id, at: [x, y] }: { id: string; at: [number, number] }) => (
  <g className="ball">
    <ellipse className="cast" cx={x + 2} cy={y + 5} rx="6" ry="2.6" />
    <circle cx={x} cy={y} r="6" fill={`url(#${id}o)`} />
    <path className="seam" d={`M${x - 2.6} ${y - 5}Q${x + 2.4} ${y} ${x - 1} ${y + 5.6}`} />
  </g>
);

const Lines = () => (
  <g className="lanes">
    {boxes.slice(1).map((box) => (
      <line
        key={box.length}
        x1={across(0, box.top)}
        x2={across(3, box.top)}
        y1={box.top}
        y2={box.top}
      />
    ))}
    {[1, 2].map((lane) => (
      <line key={lane} x1={across(lane, 124)} x2={across(lane, 394)} y1="124" y2="394" />
    ))}
  </g>
);

export function PitchPicker({
  marks = [],
  onPick,
  label,
}: {
  marks?: Spot[];
  onPick: (spot: Spot) => void;
  label: string;
}) {
  const id = useId();
  const { at, busy, handlers } = useAim((spot) => onPick(landed(spot).spot));
  const aimed = at && landed(at);
  const pick = (length: number, line: number) => {
    if (busy()) return;
    buzz(6);
    onPick({ length, line, x: 0, y: 0 });
  };
  return (
    <svg
      className="hz-strip aim"
      viewBox={`0 0 ${size.wide} ${size.high}`}
      role="group"
      aria-label={label}
      {...handlers}
    >
      <Field id={id} />
      <Lines />
      <path className="air" d={tossed(0, 3)} />
      <Wicket id={id} />
      {[air, ...boxes].map((box) => (
        <g key={box.length}>
          <text x="14" y={box.top + box.deep / 2 + 5}>
            {t.pitch.lengths[box.length - 1]}
          </text>
          {[1, 2, 3].map((line) => (
            <g
              key={line}
              role="button"
              tabIndex={0}
              aria-label={t.pitch.at(box.length, line)}
              onClick={() => pick(box.length, line)}
              onKeyDown={(event) => {
                if (event.key !== "Enter" && event.key !== " ") return;
                event.preventDefault();
                pick(box.length, line);
              }}
            >
              <path
                className={
                  aimed?.spot.length === box.length && aimed.spot.line === line ? "cell on" : "cell"
                }
                d={
                  box === air
                    ? tossed(line - 1, line)
                    : quad(line - 1, line, box.top, box.top + box.deep)
                }
              />
              {box === air && (
                <text className="toss" x={middle + (line - 2) * airWide} y="56">
                  {t.pitch.sides[line - 1]}
                </text>
              )}
            </g>
          ))}
        </g>
      ))}
      {marks.map((mark, i) => {
        const place = placeOf(mark);
        return place && <Ball key={`${i}/${mark.length}`} id={id} at={place} />;
      })}
      {aimed && (
        <g className="hz-shot">
          <line x1={middle} y1={size.high} x2={aimed.at.x} y2={aimed.at.y} />
          <circle className="halo" cx={aimed.at.x} cy={aimed.at.y} r="18" />
          <Ball id={id} at={[aimed.at.x, aimed.at.y]} />
        </g>
      )}
    </svg>
  );
}

const weightIn: Record<View, (spot: PitchSpot) => number> = {
  balls: (s) => (s.nets ? 0 : 1),
  runs: (s) => (s.nets ? 0 : s.runs),
  wickets: (s) => (s.nets || !s.wicket ? 0 : 1),
  nets: (s) => (s.nets ? 1 : 0),
};

export function PitchHeat({ map, bowling }: { map: PitchMap; bowling: boolean }) {
  const id = useId();
  const played = map.balls > 0;
  const [view, setView] = useState<View>(played ? "balls" : "nets");
  const [on, setOn] = useState<string>();
  const views: View[] = [];
  if (played) views.push("balls", "runs", "wickets");
  if (map.nets > 0) views.push("nets");
  const points = useMemo(
    () =>
      map.spots.flatMap((spot) => {
        const [place, weight] = [placeOf(spot), weightIn[view](spot)];
        return place && weight > 0 ? [{ x: place[0], y: place[1], weight }] : [];
      }),
    [map.spots, view],
  );
  const glow = useMemo(() => glowOf(points), [points]);
  const of = (length: number, line: number) =>
    map.cells.find((c) => c.length === length && c.line === line);
  const share = (length: number) => {
    const sum = (cells: PitchCell[]) => cells.reduce((all, cell) => all + cell[view], 0);
    const all = sum(map.cells);
    return all > 0
      ? Math.round((sum(map.cells.filter((c) => c.length === length)) / all) * 100)
      : 0;
  };
  const say = (length: number, line: number) =>
    t.pitch.cell(t.pitch.at(length, line), of(length, line), bowling);
  const [length = 0, line = 0] = on?.split("/").map(Number) ?? [];
  const tosses = share(fullToss);
  return (
    <>
      {views.length > 1 && (
        <div className="mb-4">
          <Segmented
            label={t.insights.show}
            value={view}
            onChange={setView}
            options={views.map((key) => ({ value: key, label: t.pitch.views[key] }))}
          />
        </div>
      )}
      <svg
        className="hz-strip"
        viewBox={`0 0 ${size.wide} ${size.high}`}
        role="group"
        aria-label={map.lead}
      >
        <Field id={id} rough />
        {glow && (
          <image
            key={view}
            className="glow"
            href={glow}
            width={size.wide}
            height={size.high}
            clipPath={`url(#${id})`}
          />
        )}
        <Lines />
        <Wicket id={id} />
        {view === "wickets" &&
          points.map((point, i) => <Ball key={`${i}/${view}`} id={id} at={[point.x, point.y]} />)}
        {boxes.map((box) => (
          <g key={box.length}>
            <text x="14" y={box.top + box.deep / 2 - 3}>
              {t.pitch.lengths[box.length - 1]}
            </text>
            <text className="share" x="14" y={box.top + box.deep / 2 + 16}>
              {`${share(box.length)}%`}
            </text>
            {[1, 2, 3].map((lane) => {
              const key = `${box.length}/${lane}`;
              const count = of(box.length, lane)?.[view] ?? 0;
              return (
                <g
                  key={lane}
                  {...pressable(say(box.length, lane), on === key, () =>
                    setOn(on === key ? undefined : key),
                  )}
                >
                  <path className="cell" d={quad(lane - 1, lane, box.top, box.top + box.deep)} />
                  {count > 0 && view !== "wickets" && (
                    <text
                      className="n"
                      x={across(lane - 0.5, box.top + box.deep / 2)}
                      y={box.top + box.deep / 2 + 7}
                    >
                      {count}
                    </text>
                  )}
                </g>
              );
            })}
          </g>
        ))}
      </svg>
      <div className="hz-heatkey mt-3">
        <span>{t.pitch.cold[view]}</span>
        <i />
        <span>{t.pitch.hot[view]}</span>
      </div>
      <p className="hz-said mt-2" aria-live="polite">
        {on ? say(length, line) : t.pitch.tap}
        {!on && tosses > 0 && ` ${t.pitch.tosses(tosses)}`}
      </p>
    </>
  );
}
