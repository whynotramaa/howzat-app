import { useId, useMemo, useRef, useState, type CSSProperties, type ReactNode } from "react";

import * as m from "motion/react-m";
import { Icon, type Glyph, type Tone } from "./icons";
import { T, clamp, haptic, useWidth, wave } from "./motion";
import { Roll } from "./display";

const VIEW = { once: true, margin: "-6% 0px" } as const;
const toneVar = (t: Tone = "accent") => (t === "accent" ? "var(--mark)" : t === "neutral" ? "var(--ink3)" : `var(--${t})`);
/** The same numbers as text. Every chart carries one. */
const Data = ({ caption, head, rows }: { caption: string; head: string[]; rows: (string | number)[][] }) => <table className="sr"><caption>{caption}</caption><thead><tr>{head.map((h) => <th key={h}>{h}</th>)}</tr></thead><tbody>{rows.map((r, i) => <tr key={i}>{r.map((c, j) => <td key={j}>{c}</td>)}</tr>)}</tbody></table>;

/** Two concentric jobs: the faint arc is the whole, the bright arc is you. */
export function Gauge({ value, label, children, tone = "accent", size = 232, ticks }: { value: number; label: string; children?: ReactNode; tone?: Tone; size?: number; ticks?: boolean }) {
  const r = 92, a0 = 160, a1 = 380, L = (Math.PI * 2 * r * (a1 - a0)) / 360; const p = (a: number, R = r) => { const t = (a * Math.PI) / 180; return [110 + R * Math.cos(t), 110 + R * Math.sin(t)].map((n) => n.toFixed(2)); }; const d = `M${p(a0).join(" ")} A${r} ${r} 0 1 1 ${p(a1).join(" ")}`; const v = clamp(value, 0, 1);
  return (
    <div className="relative grid justify-items-center mx-auto" style={{ width: size }} role="meter" aria-label={label} aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(v * 100)}>
      <svg viewBox="6 6 208 144" width={size} aria-hidden style={{ overflow: "visible" }}>
        <path d={d} fill="none" stroke={`color-mix(in oklab, ${toneVar(tone)} 16%, var(--s2))`} strokeWidth="12" strokeLinecap="round" />
        <m.path d={d} fill="none" stroke={toneVar(tone)} strokeWidth="12" strokeLinecap="round" strokeDasharray={L} initial={{ strokeDashoffset: L }} whileInView={{ strokeDashoffset: L * (1 - v) }} viewport={VIEW} transition={{ type: "spring", stiffness: 60, damping: 16, mass: 1 }} />
        {ticks && Array.from({ length: 23 }, (_, i) => { const a = a0 + ((a1 - a0) * i) / 22, [x1, y1] = p(a, 76), [x2, y2] = p(a, i % 11 === 0 ? 68 : 72); return <line key={i} {...{ x1, y1, x2, y2 }} stroke="var(--ink3)" strokeWidth="1.5" strokeLinecap="round" opacity={i % 11 === 0 ? 1 : 0.45} />; })}
      </svg>
      <div className="absolute grid justify-items-center" style={{ top: "38%" }}>{children}</div>
    </div>
  );
}

/** Counted things look countable. Fee paid, overs bowled, squad filled. */
export const SegmentMeter = ({ value, of, tone = "accent", label, max = 14 }: { value: number; of: number; tone?: Tone; label: string; max?: number }) => { const n = Math.min(of, max), on = Math.round((value / of) * n); return <div className="meter" role="meter" aria-label={label} aria-valuemin={0} aria-valuemax={of} aria-valuenow={value}>{Array.from({ length: n }, (_, i) => <i key={i} style={{ background: i < on ? toneVar(tone) : undefined, transitionDelay: `${i * 18}ms` }} />)}</div>; };

/** Where you are today against where you usually are. The hatch is the usual range. */
export function UsualRange({ value, usual, min, max, label, format = String, tone = "accent" }: { value: number; usual: [number, number]; min: number; max: number; label: string; format?: (v: number) => string; tone?: Tone }) {
  const pc = (v: number) => clamp(((v - min) / (max - min)) * 100, 0, 100); const inside = value >= usual[0] && value <= usual[1];
  return (
    <div className="grid gap-2" role="img" aria-label={`${label}: ${format(value)}. Usual range ${format(usual[0])} to ${format(usual[1])}${inside ? "" : value > usual[1] ? ", above usual" : ", below usual"}`}>
      <div className="relative" style={{ height: 16, borderRadius: 99, background: "var(--track)" }}><span className="hatch absolute" style={{ top: 0, bottom: 0, left: `${pc(usual[0])}%`, right: `${100 - pc(usual[1])}%`, borderRadius: 5 }} />
        <m.span className="absolute" initial={{ left: `${pc((usual[0] + usual[1]) / 2)}%` }} whileInView={{ left: `${pc(value)}%` }} viewport={VIEW} transition={T.loose} style={{ top: -2, width: 20, height: 20, marginLeft: -10, borderRadius: 99, background: "var(--s1)", border: `5px solid ${toneVar(tone)}` }} /></div>
      <div className="flex justify-between text-label text-ink3 num" aria-hidden><span>{format(min)}</span><span>{format(max)}</span></div>
    </div>
  );
}

export type Bar = { label: string; value: number; note?: string };
/** Press and slide. The selected bar lights and its number moves to the top. */
export function BarChart({ data, height = 160, label, format = String, goal, selected, onSelect, every = 1 }: { data: Bar[]; height?: number; label: string; format?: (v: number) => string; goal?: { value: number; label: string }; selected?: number; onSelect?: (i: number) => void; every?: number }) {
  const [inner, setInner] = useState(data.length - 1); const cur = selected ?? inner; const max = Math.max(...data.map((d) => d.value), goal?.value ?? 0) * 1.04 || 1; const ref = useRef<HTMLDivElement>(null);
  const pick = (i: number) => { if (i !== cur) { haptic(3); setInner(i); onSelect?.(i); } };
  return (
    <div className="chart" role="group" aria-label={label}>
      <div className="relative" style={goal ? { paddingRight: 64 } : undefined}>
        <m.div className="bars" ref={ref} style={{ height }} initial="off" whileInView="on" viewport={VIEW} onPointerMove={(e) => { if (e.pointerType === "mouse" ? e.buttons === 1 : true) { const r = ref.current!.getBoundingClientRect(); pick(clamp(Math.floor(((e.clientX - r.x) / r.width) * data.length), 0, data.length - 1)); } }}>
          {data.map((d, i) => <button key={i} type="button" aria-pressed={i === cur} aria-label={`${d.label}: ${format(d.value)}${d.note ? `, ${d.note}` : ""}`} onClick={() => pick(i)}><m.i variants={{ off: { scaleY: 0.02 }, on: { scaleY: 1 } }} transition={{ ...T.enter, duration: 0.5, delay: wave(i, 0.03) }} style={{ height: `${Math.max(1.5, (d.value / max) * 100)}%`, background: i === cur ? "var(--mark)" : undefined }} /></button>)}
        </m.div>
        {goal && <div className="absolute left-0 right-0" style={{ bottom: `${(goal.value / max) * 100}%`, borderTop: "1.5px dashed var(--ink2)", pointerEvents: "none" }}><span className="badge absolute right-0" style={{ transform: "translateY(-50%)", minWidth: 56, justifyContent: "center", background: "var(--ink)", color: "var(--canvas)", height: 22 }}>{goal.label}</span></div>}
      </div>
      <div className="bars-x" aria-hidden style={goal ? { paddingRight: 64 } : undefined}>{data.map((d, i) => <span key={i} data-on={i === cur || undefined}><b>{i % every === 0 || i === cur ? d.label : ""}</b></span>)}</div>
    </div>
  );
}

const curve = (p: [number, number][]) => p.map(([x, y], i) => { if (!i) return `M${x} ${y}`; const [px, py] = p[i - 1]!; const c = (x - px) * 0.45; return `C${(px + c).toFixed(1)} ${py} ${(x - c).toFixed(1)} ${y} ${x} ${y}`; }).join("");
export type Series = { name: string; points: number[]; ghost?: boolean };
/** You against yourself. The ghost is dashed and grey, and you are neither. */
export function LineChart({ series, height = 180, label, xLabel, marks = [], xTicks = 4 }: { series: Series[]; height?: number; label: string; xLabel: (i: number) => string; marks?: { at: number; text: string }[]; xTicks?: number }) {
  const [ref, w] = useWidth<HTMLDivElement>(); const [at, setAt] = useState<number | null>(null); const id = useId(); const n = Math.max(...series.map((s) => s.points.length)); const raw = Math.max(...series.flatMap((s) => s.points)); const top = Math.ceil(raw / 20) * 20 || 1;
  const X = (i: number) => (i / (n - 1)) * w, Y = (v: number) => height - 4 - (v / top) * (height - 14); const lines = useMemo(() => series.map((s) => s.points.map((v, i) => [+X(i).toFixed(1), +Y(v).toFixed(1)] as [number, number])), [series, w]);
  const move = (e: React.PointerEvent) => { const r = ref.current!.getBoundingClientRect(), i = clamp(Math.round(((e.clientX - r.x) / r.width) * (n - 1)), 0, n - 1); if (i !== at) { haptic(2); setAt(i); } };
  const main = series.findIndex((s) => !s.ghost), end = lines[main]?.at(-1), show = at;
  return (
    <div>
      <div className="flex flex-wrap gap-x-5 gap-y-1 pb-4">{series.map((s) => <span key={s.name} className="flex items-center gap-2 text-ink2"><i style={{ width: 16, height: 0, borderTop: s.ghost ? "2px dashed var(--ink3)" : "3px solid var(--mark)" }} />{s.name}<b className="num font-semibold text-ink">{s.points[Math.min(show ?? s.points.length - 1, s.points.length - 1)]}</b></span>)}</div>
      <div className="chart" ref={ref} tabIndex={0} role="group" aria-label={`${label}. Use left and right arrows to read values`} style={{ height: height + 24, cursor: "crosshair" }} onPointerMove={move} onPointerDown={move} onPointerLeave={() => setAt(null)} onKeyDown={(e) => { const d = { ArrowRight: 1, ArrowLeft: -1 }[e.key]; if (d) { e.preventDefault(); setAt(clamp((at ?? n - 1) + d, 0, n - 1)); } }}>
        {w > 0 && <m.svg height={height + 24} viewBox={`0 0 ${w} ${height + 24}`} aria-hidden initial="off" whileInView="on" viewport={VIEW}>
          <defs><clipPath id={`${id}c`}><m.rect x={-6} y={-10} width={w + 12} height={height + 40} style={{ originX: 0 }} variants={{ off: { scaleX: 0 }, on: { scaleX: 1 } }} transition={T.draw} /></clipPath><linearGradient id={`${id}g`} x1="0" y1="0" x2="0" y2="1"><stop offset="0" stopColor="var(--mark)" stopOpacity="0.26" /><stop offset="1" stopColor="var(--mark)" stopOpacity="0" /></linearGradient></defs>
          {[0, 0.5, 1].map((f) => <g key={f}><line x1="0" x2={w} y1={Y(top * f)} y2={Y(top * f)} stroke="var(--line)" />{f > 0 && <text x="0" y={Y(top * f) - 6}>{top * f}</text>}</g>)}
          {Array.from({ length: xTicks + 1 }, (_, k) => Math.round((k / xTicks) * (n - 1))).map((i, k) => <text key={i} x={X(i)} y={height + 20} textAnchor={k === 0 ? "start" : k === xTicks ? "end" : "middle"}>{xLabel(i)}</text>)}
          <g clipPath={`url(#${id}c)`}>
            {series.map((s, k) => <g key={s.name}>{!s.ghost && <path d={`${curve(lines[k]!)}L${lines[k]!.at(-1)![0]} ${Y(0)}L0 ${Y(0)}Z`} fill={`url(#${id}g)`} />}<path d={curve(lines[k]!)} fill="none" stroke={s.ghost ? "var(--ink3)" : "var(--mark)"} strokeWidth={s.ghost ? 2 : 2.5} strokeDasharray={s.ghost ? "2 6" : undefined} strokeLinecap="round" strokeLinejoin="round" /></g>)}
          </g>
          {marks.map((x) => { const p = lines[main]?.[x.at]; return p && <g key={x.at}><circle cx={p[0]} cy={p[1]} r="5" fill="var(--live)" stroke="var(--s1)" strokeWidth="2" /></g>; })}
          {show !== null ? <g><line x1={X(show)} x2={X(show)} y1="0" y2={Y(0)} stroke="var(--ink2)" />{lines.map((l, k) => l[show] && <circle key={k} cx={l[show]![0]} cy={l[show]![1]} r="5.5" fill={series[k]!.ghost ? "var(--ink2)" : "var(--mark)"} stroke="var(--s1)" strokeWidth="2.5" />)}</g> : end && <circle cx={end[0]} cy={end[1]} r="5.5" fill="var(--mark)" stroke="var(--s1)" strokeWidth="2.5" />}
        </m.svg>}
        {show !== null && w > 0 && <span className="badge absolute" style={{ top: -8, left: clamp(X(show), 34, w - 34), transform: "translateX(-50%)", background: "var(--ink)", color: "var(--canvas)", pointerEvents: "none" }}>{marks.find((x) => x.at === show)?.text ?? xLabel(show)}</span>}
      </div>
      <Data caption={label} head={["", ...series.map((s) => s.name)]} rows={Array.from({ length: n }, (_, i) => [xLabel(i), ...series.map((s) => s.points[i] ?? "")])} />
    </div>
  );
}

/** Magnitude in one hue, light to strong. Tap a square to read it. */
export function Heatmap({ values, cols, label, name, levels = ["None", "Some", "Most", "All"] }: { values: number[]; cols: number; label: string; name: (i: number) => string; levels?: string[] }) {
  const [sel, setSel] = useState<number | null>(null); const fill = (v: number) => (v <= 0 ? "var(--track)" : `color-mix(in oklab, var(--mark) ${28 + (v / (levels.length - 1)) * 72}%, var(--s1))`);
  return <div className="grid gap-3"><m.div className="heat" role="group" aria-label={label} style={{ gridTemplateColumns: `repeat(${cols}, 1fr)` }} initial={{ opacity: 0 }} whileInView={{ opacity: 1 }} viewport={VIEW} transition={T.enter}>{values.map((v, i) => <button key={i} type="button" aria-label={`${name(i)}: ${levels[v]}`} aria-pressed={sel === i} onClick={() => setSel(sel === i ? null : i)} style={{ background: fill(v), outline: sel === i ? "2px solid var(--ink)" : undefined, outlineOffset: 1 }} />)}</m.div>
    <div className="flex items-center justify-between text-label text-ink3" style={{ minHeight: 20 }}><span aria-live="polite" className={sel !== null ? "text-ink" : ""}>{sel !== null ? `${name(sel)}: ${levels[values[sel]!]}` : "Tap a day"}</span><span className="flex items-center gap-1" aria-hidden>{levels[0]}{levels.map((_, i) => <i key={i} style={{ width: 12, height: 12, borderRadius: 4, background: fill(i), marginLeft: i ? 0 : 4 }} />)}<span className="pl-1">{levels.at(-1)}</span></span></div></div>;
}

export function Ring({ value, size = 64, tone = "accent", label, children }: { value: number; size?: number; tone?: Tone; label: string; children?: ReactNode }) {
  const r = 26, L = 2 * Math.PI * r; return <div className="relative grid place-items-center" style={{ width: size, height: size }} role="meter" aria-label={label} aria-valuemin={0} aria-valuemax={100} aria-valuenow={Math.round(value * 100)}><svg viewBox="0 0 64 64" width={size} className="absolute" aria-hidden style={{ transform: "rotate(-90deg)" }}><circle cx="32" cy="32" r={r} fill="none" stroke="var(--track)" strokeWidth="6" /><m.circle cx="32" cy="32" r={r} fill="none" stroke={toneVar(tone)} strokeWidth="6" strokeLinecap="round" strokeDasharray={L} initial={{ strokeDashoffset: L }} whileInView={{ strokeDashoffset: L * (1 - value) }} viewport={VIEW} transition={{ duration: 0.8, ease: T.enter.ease }} /></svg><span className="relative">{children}</span></div>;
}
export const Spark = ({ values, label, hot = values.length - 1 }: { values: number[]; label: string; hot?: number }) => { const max = Math.max(...values); return <div className="flex items-end gap-1" role="img" aria-label={`${label}: ${values.join(", ")}`} style={{ height: 36 }}>{values.map((v, i) => <i key={i} className="flex-1" style={{ height: `${Math.max(8, (v / max) * 100)}%`, borderRadius: 4, maxWidth: 14, background: i === hot ? "var(--mark)" : "var(--s3)" }} />)}</div>; };

/** Parts of one whole, in order. Widths are honest, names sit below. */
export function SplitBar({ parts, label }: { parts: { name: string; value: number }[]; label: string }) {
  const sum = parts.reduce((a, p) => a + p.value, 0); const tint = (i: number) => (i === 0 ? "var(--mark)" : `color-mix(in oklab, var(--ink) ${Math.max(14, 58 - i * 15)}%, var(--s1))`);
  return <div className="grid gap-3" role="img" aria-label={`${label}: ${parts.map((p) => `${p.name} ${p.value}`).join(", ")}`}><div className="flex gap-0.5" style={{ height: 14 }}>{parts.map((p, i) => <i key={p.name} style={{ flex: p.value, background: tint(i), borderRadius: 4, ...(i === 0 && { borderRadius: "9px 4px 4px 9px" }), ...(i === parts.length - 1 && { borderRadius: "4px 9px 9px 4px" }) }} />)}</div><div className="flex flex-wrap gap-x-4 gap-y-1">{parts.map((p, i) => <span key={p.name} className="flex items-center gap-2 text-ink2"><i style={{ width: 9, height: 9, borderRadius: 3, background: tint(i) }} />{p.name}<b className="num font-semibold text-ink">{Math.round((p.value / sum) * 100)}%</b></span>)}</div></div>;
}

/** Where the runs went. Eight zones from the batter's view, off side on the left for a right-hander. */
export function ShotMap({ zones, label }: { zones: { name: string; runs: number }[]; label: string }) {
  const max = Math.max(...zones.map((z) => z.runs)), best = zones.findIndex((z) => z.runs === max); const [sel, setSel] = useState(best); const n = zones.length;
  const wedge = (i: number, R: number) => { const a = (i / n) * 2 * Math.PI - Math.PI / 2 + 0.028, b = ((i + 1) / n) * 2 * Math.PI - Math.PI / 2 - 0.028, k = 9; const q = (t: number, r: number) => `${(100 + r * Math.cos(t)).toFixed(1)} ${(100 + r * Math.sin(t)).toFixed(1)}`; return `M${q(a, k)}L${q(a, R)}A${R} ${R} 0 0 1 ${q(b, R)}L${q(b, k)}Z`; };
  const z = zones[sel]!;
  return (
    <div className="flex items-center gap-5"><svg viewBox="0 0 200 200" style={{ width: "56%", overflow: "visible" }} role="group" aria-label={label}><circle cx="100" cy="100" r="98" fill="none" stroke="var(--line)" /><circle cx="100" cy="100" r="54" fill="none" stroke="var(--line)" />
      {zones.map((v, i) => <m.path key={v.name} d={wedge(i, 24 + (v.runs / max) * 72)} role="button" tabIndex={0} aria-pressed={i === sel} aria-label={`${v.name}: ${v.runs} runs`} onClick={() => { haptic(4); setSel(i); }} onKeyDown={(e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); setSel(i); } }} initial={{ scale: 0.3, opacity: 0 }} whileInView={{ scale: 1, opacity: 1 }} viewport={VIEW} transition={{ ...T.loose, delay: wave(i, 0.03) }} style={{ transformOrigin: "100px 100px", transformBox: "view-box", cursor: "pointer", fill: i === sel ? "var(--mark)" : "var(--s3)", transition: "fill 180ms ease" }} strokeLinejoin="round" />)}
      <rect x="96" y="90" width="8" height="20" rx="2.5" fill="var(--ink)" /></svg>
      <div className="grid gap-1 flex-1" aria-live="polite"><span className="font-head font-semibold text-title"><Roll value={z.runs} /></span><span className="text-ink2">runs through {z.name.toLowerCase()}</span><span className="text-ink3">{Math.round((z.runs / zones.reduce((a, b) => a + b.runs, 0)) * 100)}% of the innings</span></div></div>
  );
}

export type BadgeState = "gold" | "silver" | "bronze" | "locked";
export const ChartKey = ({ icon, children }: { icon?: Glyph; children: ReactNode }) => <span className="flex items-center gap-2 text-ink3">{icon ? <Icon of={icon} size={16} /> : <i className="hatch" style={{ width: 18, height: 12, borderRadius: 3 } as CSSProperties} />}{children}</span>;
