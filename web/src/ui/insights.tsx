import { type CSSProperties, type ReactNode, useId, useState } from "react";
import type { Chart, ChartPart } from "../data/gen/engine";
import { t } from "../strings.en";
import { smooth } from "./charts";
import { Card } from "./layout";
import { buzz } from "./motion";

const hues = ["var(--chart-1)", "var(--chart-2)", "var(--chart-3)", "var(--chart-4)"];
const rest = "var(--line-strong)";
const hue = (i: number) => hues[i] ?? rest;
const spoken = (parts: ChartPart[]) =>
  parts.map((p) => [p.label, p.text, p.note].filter(Boolean).join(" ")).join(", ");

function Legend({ parts }: { parts: ChartPart[] }) {
  return (
    <ul className="hz-key-list">
      {parts.map((part, i) => (
        <li key={part.label} style={{ "--c": hue(i) } as CSSProperties}>
          <b>{part.text}</b>
          <span>
            {part.label}
            <small>{part.note}</small>
          </span>
        </li>
      ))}
    </ul>
  );
}

const centre = { x: 180, y: 130 };
const edge = 104;
const spot = (radius: number, angle: number) =>
  [centre.x + radius * Math.sin(angle), centre.y - radius * Math.cos(angle)] as const;
const slice = (radius: number, from: number, to: number) => {
  const [a, b] = spot(radius, from);
  const [c, d] = spot(radius, to);
  return `M${centre.x} ${centre.y}L${a} ${b}A${radius} ${radius} 0 0 1 ${c} ${d}Z`;
};

export type Ray = { x: number; y: number; runs: number };

export function Ground({
  parts,
  label,
  against,
  rays = [],
}: {
  parts: ChartPart[];
  label: string;
  against?: boolean;
  rays?: Ray[];
}) {
  const [chosen, setChosen] = useState<number>();
  const most = Math.max(...parts.map((p) => p.value), 1);
  const turn = (Math.PI * 2) / parts.length;
  const said = chosen === undefined ? undefined : parts[chosen];
  return (
    <>
      <svg
        className={`hz-ground${against ? " against" : ""}`}
        viewBox="0 0 360 260"
        role="group"
        aria-label={`${label}. ${spoken(parts)}`}
      >
        <circle className="turf" cx={centre.x} cy={centre.y} r={edge} />
        <circle className="mown" cx={centre.x} cy={centre.y} r={edge * 0.72} />
        <circle className="turf" cx={centre.x} cy={centre.y} r={edge * 0.46} />
        {parts.map((part, i) => {
          const from = i * turn;
          const middle = from + turn / 2;
          const size = part.value / most;
          const reach = part.value > 0 ? edge * (0.36 + 0.64 * Math.sqrt(size)) : 0;
          const [x, y] = spot(Math.max(reach * 0.76, edge * 0.5), middle);
          const [u, v] = spot(edge + 14, middle);
          const side = Math.abs(Math.sin(middle)) > 0.6 ? Math.sign(Math.sin(middle)) : 0;
          const pick = () => {
            buzz(6);
            setChosen(chosen === i ? undefined : i);
          };
          return (
            <g key={part.label} className={chosen === i ? "on" : undefined}>
              <path
                className="area"
                d={slice(edge, from, from + turn)}
                role="button"
                tabIndex={0}
                aria-label={t.insights.from(part.label, part.text, part.note)}
                aria-pressed={chosen === i}
                onClick={pick}
                onKeyDown={(event) => {
                  if (event.key !== "Enter" && event.key !== " ") return;
                  event.preventDefault();
                  pick();
                }}
              />
              {reach > 0 && (
                <path
                  className="petal"
                  style={{ "--heat": 0.3 + size * 0.7, "--at": i } as CSSProperties}
                  d={slice(reach, from + 0.05, from + turn - 0.05)}
                />
              )}
              <text className="n" x={x} y={y + 5}>
                {part.text}
              </text>
              <text x={u} y={v + 5} textAnchor={side > 0 ? "start" : side < 0 ? "end" : "middle"}>
                {part.label}
              </text>
            </g>
          );
        })}
        {rays.map((ray, i) => (
          <line
            key={`${i}/${ray.x}/${ray.y}`}
            className={`ray r${ray.runs}`}
            x1={centre.x}
            y1={centre.y}
            x2={centre.x + ((ray.x - 50) / 47) * edge}
            y2={centre.y + ((ray.y - 50) / 47) * edge}
          />
        ))}
        <circle className="ring" cx={centre.x} cy={centre.y} r={edge * 0.46} />
        <rect className="strip" x={centre.x - 5} y={centre.y - 17} width="10" height="34" rx="2" />
      </svg>
      <p className="hz-said" aria-live="polite">
        {said ? t.insights.from(said.label, said.text, said.note) : t.insights.tap}
      </p>
    </>
  );
}

const dots = "Dots";

const runHue: Record<string, string> = {
  "1s": "var(--chart-1)",
  "2s": "var(--chart-1)",
  "3s": "var(--chart-1)",
  "4s": "var(--chart-4)",
  "5s": "var(--chart-3)",
  "6s": "var(--chart-2)",
};

const width = 320;
const floor = 78;

function Mix({ chart }: { chart: Chart }) {
  const { parts } = chart;
  const slot = width / parts.length;
  const most = Math.max(...parts.map((p) => p.value));
  const widest = Math.min(slot / 2 - 2, 35);
  return (
    <svg className="hz-balls" viewBox={`0 0 ${width} 132`} role="img" aria-label={spoken(parts)}>
      <line x1="0" x2={width} y1={floor} y2={floor} />
      {parts.map((part, i) => {
        const size = 11 + (widest - 11) * Math.sqrt(part.value / most);
        const x = slot * (i + 0.5);
        const still = part.label === dots;
        return (
          <g key={part.label}>
            <circle
              className={still ? "still" : undefined}
              cx={x}
              cy={floor - size}
              r={size}
              style={{ "--c": runHue[part.label] ?? rest, "--at": i } as CSSProperties}
            />
            <text className={still ? "face still" : "face"} x={x} y={floor - size + 5}>
              {still ? "0" : part.label.replace("s", "")}
            </text>
            <text className="many" x={x} y={floor + 25}>
              {part.text}
            </text>
            <text x={x} y={floor + 45}>
              {part.note}
            </text>
          </g>
        );
      })}
    </svg>
  );
}

function Curve({ chart }: { chart: Chart }) {
  const fill = useId();
  const { parts } = chart;
  const top = Math.max(...parts.map((p) => p.value), 1) * 1.15;
  const gap = 320 / parts.length;
  const spots = parts.map((p, i): [number, number] => [
    gap * (i + 0.5),
    118 - (p.value / top) * 84,
  ]);
  const line = smooth([[0, spots[0]?.[1] ?? 0], ...spots, [320, spots.at(-1)?.[1] ?? 0]]);
  return (
    <svg className="hz-chart" viewBox="0 0 320 168" role="img" aria-label={spoken(parts)}>
      <defs>
        <linearGradient id={fill} x1="0" x2="0" y1="0" y2="1">
          <stop offset="0" className="hz-from" />
          <stop offset="1" className="hz-to" />
        </linearGradient>
      </defs>
      <path d={`${line}V126H0z`} fill={`url(#${fill})`} />
      <path d={line} className="hz-glow" />
      {parts.map((part, i) => {
        const [x, y] = spots[i] as [number, number];
        return (
          <g key={part.label}>
            <line className="g dash" x1={x} x2={x} y1={y} y2="126" />
            <circle className="hz-pt" cx={x} cy={y} r="6" />
            <text className="strong" x={x} y={y - 13} textAnchor="middle">
              {part.text}
            </text>
            <text className="name" x={x} y="146" textAnchor="middle">
              {part.label}
            </text>
            <text x={x} y="163" textAnchor="middle">
              {part.note}
            </text>
          </g>
        );
      })}
    </svg>
  );
}

const round = 2 * Math.PI;

function Arc({
  radius,
  from = 0,
  size,
  color,
  wide,
}: {
  radius: number;
  from?: number;
  size: number;
  color: string;
  wide: number;
}) {
  const length = round * radius;
  return (
    <circle
      cx="70"
      cy="70"
      r={radius}
      className="arc"
      style={{ stroke: color, strokeWidth: wide }}
      strokeDasharray={`${Math.max(size * length, 0.01)} ${length}`}
      strokeDashoffset={-from * length}
    />
  );
}

function Around({ children, middle }: { children: ReactNode; middle?: ReactNode }) {
  return (
    <div className="hz-around">
      <svg viewBox="0 0 140 140" aria-hidden="true">
        {children}
      </svg>
      {middle && <span>{middle}</span>}
    </div>
  );
}

function folded(parts: ChartPart[], total: number): ChartPart[] {
  if (parts.length <= hues.length + 1) return parts;
  const tail = parts.slice(hues.length);
  const value = tail.reduce((sum, p) => sum + p.value, 0);
  return [
    ...parts.slice(0, hues.length),
    {
      label: t.insights.other,
      value,
      of: 0,
      text: String(value),
      note: `${Math.round((value / total) * 100)}%`,
    },
  ];
}

function Slices({ chart }: { chart: Chart }) {
  const parts = folded(chart.parts, chart.total);
  const gap = parts.length > 1 ? 0.045 : 0;
  let from = 0;
  return (
    <div className="hz-split">
      <Around middle={<b>{chart.total}</b>}>
        {parts.map((part, i) => {
          const size = part.value / chart.total;
          const start = from;
          from += size;
          return (
            <Arc
              key={part.label}
              radius={54}
              wide={16}
              from={start + gap / 2}
              size={size - gap}
              color={hue(i)}
            />
          );
        })}
      </Around>
      <Legend parts={parts} />
    </div>
  );
}

function Rings({ chart }: { chart: Chart }) {
  return (
    <div className="hz-split">
      <Around>
        {chart.parts.map((part, i) => (
          <g key={part.label}>
            <circle cx="70" cy="70" r={60 - i * 17} className="track" />
            <Arc radius={60 - i * 17} wide={11} size={part.value / part.of} color={hue(i)} />
          </g>
        ))}
      </Around>
      <Legend parts={chart.parts} />
    </div>
  );
}

function Funnel({ chart }: { chart: Chart }) {
  const wide = (i: number) => {
    const part = chart.parts[i];
    return part ? 40 + (part.value / chart.total) * 260 : 28;
  };
  return (
    <svg className="hz-chart" viewBox="0 0 320 174" role="img" aria-label={spoken(chart.parts)}>
      {chart.parts.map((part, i) => {
        const [top, foot, y] = [wide(i), (wide(i) + wide(i + 1)) / 2, i * 58];
        return (
          <g key={part.label}>
            <path
              className="step"
              style={{ fill: hue(i) }}
              d={`M${160 - top / 2} ${y}H${160 + top / 2}L${160 + foot / 2} ${y + 52}H${160 - foot / 2}Z`}
            />
            <text className="onfill" x="160" y={y + 24} textAnchor="middle">
              {part.text}
            </text>
            <text className="onfill small" x="160" y={y + 41} textAnchor="middle">
              {part.label}
            </text>
          </g>
        );
      })}
    </svg>
  );
}

function Tally({ chart }: { chart: Chart }) {
  return (
    <div className="hz-split">
      <Around middle={<b className="big">{chart.total}</b>}>
        <circle cx="70" cy="70" r="58" className="track" />
        <Arc radius={58} wide={11} size={chart.total / chart.next} color="var(--gold-2)" />
      </Around>
      <div className="hz-col gap-3">
        <Legend parts={chart.parts} />
        <p className="hz-said">{t.insights.toNext(chart.next - chart.total, chart.next)}</p>
      </div>
    </div>
  );
}

const pictures: Record<string, (props: { chart: Chart }) => ReactNode> = {
  ground: ({ chart }) => (
    <Ground parts={chart.parts} label={chart.title} against={chart.key === "hit"} />
  ),
  mix: Mix,
  curve: Curve,
  slices: Slices,
  rings: Rings,
  funnel: Funnel,
  tally: Tally,
};

export function Insight({ chart }: { chart: Chart }) {
  const Picture = pictures[chart.kind];
  if (!Picture) return null;
  return (
    <Card>
      <h3 className="hz-h type-title m-0">{chart.title}</h3>
      <p className="type-callout text-muted m-0 mt-1 mb-4">{chart.lead}</p>
      <Picture chart={chart} />
    </Card>
  );
}
