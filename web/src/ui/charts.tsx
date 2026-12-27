import { type PointerEvent, type ReactNode, useEffect, useId, useRef, useState } from "react";
import { clamp } from "./motion";

export type Dot = { at: number; value: number };

export function useWidth() {
  const box = useRef<SVGSVGElement>(null);
  const [width, setWidth] = useState(320);
  useEffect(() => {
    if (!box.current) return;
    const watch = new ResizeObserver(
      ([entry]) => entry?.contentRect.width && setWidth(entry.contentRect.width),
    );
    watch.observe(box.current);
    return () => watch.disconnect();
  }, []);
  return [box, width] as const;
}

const round = (top: number) => {
  const size = 10 ** Math.floor(Math.log10(Math.max(top, 1)));
  const step = [1, 2, 5, 10].find((n) => (n * size) / 2 >= top / 2) ?? 10;
  return Math.max(2, step * size);
};

export function Frame({
  label,
  height,
  tip,
  svg,
  className = "hz-chart touch-pan-y",
  children,
  onPointerMove,
  onPointerLeave,
}: {
  label: string;
  height: number;
  tip?: { x: number; y: number; text: string };
  svg: React.RefObject<SVGSVGElement | null>;
  className?: string;
  children: ReactNode;
  onPointerMove: (event: PointerEvent<SVGSVGElement>) => void;
  onPointerLeave: () => void;
}) {
  return (
    <div className="relative">
      <svg
        ref={svg}
        className={className}
        height={height}
        role="img"
        aria-label={label}
        onPointerMove={onPointerMove}
        onPointerLeave={onPointerLeave}
      >
        {children}
      </svg>
      <div
        className={`hz-ctip${tip ? " on" : ""}`}
        style={tip && { left: tip.x, top: tip.y - 10 }}
        aria-hidden="true"
      >
        {tip?.text}
      </div>
    </div>
  );
}

const heightOf = { plot: 190, all: 220, left: 34 };

const valueAt = (dots: Dot[], at: number) => dots.findLast((d) => d.at <= at)?.value ?? 0;

export function RaceChart({
  now,
  past,
  across,
  label,
  say,
}: {
  now: Dot[];
  past: Dot[];
  across: string;
  label: string;
  say: (at: number, now: number | undefined, past: number) => string;
}) {
  const [svg, width] = useWidth();
  const [at, setAt] = useState<number>();
  const end = Math.max(now.at(-1)?.at ?? 1, past.at(-1)?.at ?? 1, 1);
  const top = round(Math.max(...[...now, ...past].map((d) => d.value), 1));
  const reach = now.at(-1)?.at ?? 0;
  const x = (value: number) => heightOf.left + (value / end) * (width - heightOf.left - 12);
  const y = (value: number) => heightOf.plot - (value / top) * (heightOf.plot - 16);
  const path = (dots: Dot[]) =>
    [{ at: 0, value: 0 }, ...dots]
      .map((d, i) => (i ? `H${x(d.at)}V${y(d.value)}` : `M${x(d.at)} ${y(d.value)}`))
      .join("");
  const nowHere = at !== undefined && at <= reach ? valueAt(now, at) : undefined;
  const pastHere = valueAt(past, at ?? 0);
  return (
    <Frame
      svg={svg}
      label={label}
      height={heightOf.all}
      tip={
        at === undefined
          ? undefined
          : {
              x: clamp(x(at), 70, width - 70),
              y: Math.min(y(pastHere), y(nowHere ?? 0)),
              text: say(at, nowHere, pastHere),
            }
      }
      onPointerMove={(event) => {
        const box = event.currentTarget.getBoundingClientRect();
        const part = (event.clientX - box.left - heightOf.left) / (width - heightOf.left - 12);
        setAt(Math.round(clamp(part, 0, 1) * end));
      }}
      onPointerLeave={() => setAt(undefined)}
    >
      {[0, top / 2, top].map((tick) => (
        <g key={tick}>
          <line className="g" x1={heightOf.left} x2={width} y1={y(tick)} y2={y(tick)} />
          <text x="0" y={y(tick) + 4}>
            {tick}
          </text>
        </g>
      ))}
      {past.length > 0 && (
        <path
          d={path(past)}
          fill="none"
          className="stroke-line-strong"
          strokeWidth="2"
          strokeDasharray="2 5"
          strokeLinecap="round"
        />
      )}
      {now.length > 0 && (
        <>
          <path
            d={`${path(now)}V${heightOf.plot}H${x(0)}z`}
            className="fill-chart-1"
            opacity=".12"
          />
          <path
            d={path(now)}
            fill="none"
            className="stroke-chart-1"
            strokeWidth="2.5"
            strokeLinejoin="round"
          />
          <circle
            cx={x(reach)}
            cy={y(now.at(-1)?.value ?? 0)}
            r="6"
            className="fill-chart-1 stroke-surface"
            strokeWidth="2.5"
          />
        </>
      )}
      {at !== undefined && (
        <line x1={x(at)} x2={x(at)} y1="10" y2={heightOf.plot} className="stroke-muted" />
      )}
      <text x={heightOf.left} y="212">
        0 {across.toLowerCase()}
      </text>
      <text x={width} y="212" textAnchor="end">
        {end}
      </text>
    </Frame>
  );
}

export type Mark = { key: string; value: number; text: string; title: string; recent: boolean };

export const smooth = (points: [number, number][]) =>
  points
    .map(([x, y], i) => {
      const [u, v] = points[i - 1] ?? [x, y];
      const middle = (u + x) / 2;
      return i ? `C${middle} ${v} ${middle} ${y} ${x} ${y}` : `M${x} ${y}`;
    })
    .join("");

export function FormChart({
  marks,
  label,
  first,
  last,
}: {
  marks: Mark[];
  label: string;
  first: string;
  last: string;
}) {
  const [svg, width] = useWidth();
  const [on, setOn] = useState<number>();
  const fill = useId();
  const base = 134;
  const edge = 14;
  const top = Math.max(...marks.map((m) => m.value), 1) * 1.1;
  const step = marks.length > 1 ? (width - edge * 2) / (marks.length - 1) : 0;
  const x = (i: number) => (step ? edge + i * step : width / 2);
  const y = (value: number) => base - (value / top) * (base - 20);
  const best = marks.reduce((at, m, i) => (m.value > (marks[at]?.value ?? 0) ? i : at), 0);
  const line = smooth(marks.map((m, i) => [x(i), y(m.value)]));
  const usual = marks.reduce((sum, m) => sum + m.value, 0) / Math.max(marks.length, 1);
  const shown = on === undefined ? undefined : marks[on];
  return (
    <Frame
      svg={svg}
      label={label}
      height={164}
      tip={
        shown && on !== undefined
          ? {
              x: clamp(x(on), 80, width - 80),
              y: y(shown.value),
              text: `${shown.text}, ${shown.title}`,
            }
          : undefined
      }
      onPointerMove={(event) => {
        const box = event.currentTarget.getBoundingClientRect();
        const at = step ? Math.round((event.clientX - box.left - edge) / step) : 0;
        setOn(clamp(at, 0, marks.length - 1));
      }}
      onPointerLeave={() => setOn(undefined)}
    >
      <defs>
        <linearGradient id={fill} x1="0" x2="0" y1="0" y2="1">
          <stop offset="0" className="hz-from" />
          <stop offset="1" className="hz-to" />
        </linearGradient>
      </defs>
      <path d={`${line}V${base}H${x(0)}z`} fill={`url(#${fill})`} />
      <line className="g dash" x1="0" x2={width} y1={y(usual)} y2={y(usual)} />
      <path d={line} className="hz-glow" />
      {marks.map((mark, i) => (
        <circle
          key={mark.key}
          cx={x(i)}
          cy={y(mark.value)}
          r={i === on ? 7 : 5}
          className={mark.recent ? "hz-pt" : "hz-pt old"}
        />
      ))}
      {marks.length > 1 && on === undefined && (
        <text
          className="strong"
          x={clamp(x(best), 16, width - 16)}
          y={y(marks[best]?.value ?? 0) - 12}
          textAnchor="middle"
        >
          {marks[best]?.text}
        </text>
      )}
      <text x="0" y="156">
        {first}
      </text>
      <text x={width} y="156" textAnchor="end">
        {last}
      </text>
    </Frame>
  );
}
