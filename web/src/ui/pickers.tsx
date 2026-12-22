import type { ReactNode } from "react";
import { useEffect, useMemo, useRef, useState } from "react";
import { AnimatePresence, useMotionTemplate, useMotionValue, useTransform } from "motion/react";
import * as m from "motion/react-m";
import { Calendar as CalIcon, ChevronLeft, ChevronRight } from "runeicons-react";
import { Icon } from "./icons";
import { Popover } from "./overlay";
import { Segmented } from "./nav";
import { T, clamp, haptic, rubber, spring, startDrag, useWidth } from "./motion";

type SliderP = { min?: number; max?: number; step?: number; label: string; format?: (v: number) => string };
const keyStep = (e: React.KeyboardEvent, step: number, min: number, max: number, v: number) => { const big = (max - min) / 10; const n = { ArrowRight: v + step, ArrowUp: v + step, ArrowLeft: v - step, ArrowDown: v - step, PageUp: v + big, PageDown: v - big, Home: min, End: max }[e.key]; if (n === undefined) return; e.preventDefault(); return clamp(Math.round(n / step) * step, min, max); };

/** The rail stretches when pulled past either end, then lets go. */
export function Slider({ value, onChange, min = 0, max = 100, step = 1, label, format = String }: SliderP & { value: number; onChange: (v: number) => void }) {
  const [ref, w] = useWidth<HTMLDivElement>(); const x = useMotionValue(0), over = useMotionValue(0); const [drag, setDrag] = useState(false); const busy = useRef(false);
  const px = (v: number) => ((v - min) / (max - min)) * w; const clip = useMotionTemplate`inset(0 calc(100% - ${x}px) 0 0)`;
  const stretch = useTransform(over, (o) => 1 + Math.abs(o) / Math.max(w, 1)); const org = useTransform(over, (o) => (o > 0 ? "0% 50%" : "100% 50%"));
  useEffect(() => { if (w && !busy.current) x.get() ? spring(x, px(value)) : x.set(px(value)); }, [value, w]);
  const at = (cx: number) => { const r = ref.current!.getBoundingClientRect(), p = cx - r.x; over.set(p < 0 ? rubber(p, 40) : p > r.width ? rubber(p - r.width, 40) : 0); x.set(clamp(p, 0, r.width)); const v = clamp(Math.round((min + (p / r.width) * (max - min)) / step) * step, min, max); if (v !== value) { if (v === min || v === max) haptic(6); onChange(v); } return v; };
  return (
    <div className="slider" ref={ref} role="slider" tabIndex={0} aria-label={label} aria-valuemin={min} aria-valuemax={max} aria-valuenow={value} aria-valuetext={format(value)} data-drag={drag || undefined} onKeyDown={(e) => { const n = keyStep(e, step, min, max, value); if (n !== undefined) onChange(n); }}
      onPointerDown={(e) => { busy.current = true; setDrag(true); let v = at(e.clientX); startDrag(e, { move: (d) => { v = at(d.x); }, end: () => { busy.current = false; setDrag(false); spring(over, 0, T.pop); spring(x, px(v)); } }); }}>
      <m.div className="rail" style={{ scaleX: stretch, transformOrigin: org }}><m.div className="bar" style={{ clipPath: clip }} /></m.div>
      <m.div className="gap" style={{ x }} /><m.div className="knob" style={{ x }} />
      <m.div className="tip" style={{ x, translateX: "-50%" }} aria-hidden>{format(value)}</m.div>
    </div>
  );
}

export function RangeSlider({ value, onChange, min = 0, max = 100, step = 1, label, format = String }: SliderP & { value: [number, number]; onChange: (v: [number, number]) => void }) {
  const [ref, w] = useWidth<HTMLDivElement>(); const a = useMotionValue(0), b = useMotionValue(0); const [drag, setDrag] = useState(-1); const px = (v: number) => ((v - min) / (max - min)) * w;
  const clip = useMotionTemplate`inset(0 calc(100% - ${b}px) 0 ${a}px)`;
  useEffect(() => { if (w && drag < 0) { a.set(px(value[0])); b.set(px(value[1])); } }, [value, w, drag]);
  const at = (cx: number, i: number) => { const r = ref.current!.getBoundingClientRect(); let v = clamp(Math.round((min + ((cx - r.x) / r.width) * (max - min)) / step) * step, min, max); v = i ? Math.max(v, value2.current[0] + step) : Math.min(v, value2.current[1] - step); const n: [number, number] = i ? [value2.current[0], v] : [v, value2.current[1]]; (i ? b : a).set(clamp(cx - r.x, i ? a.get() + 14 : 0, i ? r.width : b.get() - 14)); if (v !== value2.current[i]) { value2.current = n; onChange(n); } };
  const value2 = useRef(value); value2.current = value;
  const knob = (i: 0 | 1) => <m.div key={i} className="knob" role="slider" tabIndex={0} aria-label={`${label}, ${i ? "to" : "from"}`} aria-valuemin={min} aria-valuemax={max} aria-valuenow={value[i]} aria-valuetext={format(value[i])} style={{ x: i ? b : a }} onKeyDown={(e) => { const n = keyStep(e, step, min, max, value[i]); if (n !== undefined) onChange(i ? [value[0], Math.max(n, value[0] + step)] : [Math.min(n, value[1] - step), value[1]]); }} />;
  return (
    <div className="slider" ref={ref} data-drag={drag >= 0 || undefined} onPointerDown={(e) => { const r = ref.current!.getBoundingClientRect(), p = e.clientX - r.x, i = Math.abs(p - a.get()) < Math.abs(p - b.get()) ? 0 : 1; setDrag(i); at(e.clientX, i); startDrag(e, { move: (d) => at(d.x, i), end: () => setDrag(-1) }); }}>
      <div className="rail"><m.div className="bar" style={{ clipPath: clip }} /></div><m.div className="gap" style={{ x: a }} /><m.div className="gap" style={{ x: b }} />{knob(0)}{knob(1)}
    </div>
  );
}

/** A tape under a fixed needle. Ticks near the needle grow, so the thumb never hides the value. */
export function Ruler({ value, onChange, min, max, step = 1, major = 5, label, format = String }: { value: number; onChange: (v: number) => void; min: number; max: number; step?: number; major?: number; label: string; format?: (v: number) => string }) {
  const ref = useRef<HTMLDivElement>(null); const n = Math.round((max - min) / step) + 1; const last = useRef(value); const TICK = 10;
  const paint = () => { const el = ref.current!, c = el.scrollLeft / TICK, ticks = el.children; for (let i = Math.max(0, Math.floor(c) - 22); i < Math.min(n, c + 22); i++) { const d = Math.abs(i - c), k = Math.exp(-(d * d) / 7); (ticks[i]!.firstChild as HTMLElement).style.transform = `scaleY(${1 + k * 0.95})`; } };
  useEffect(() => { ref.current!.scrollLeft = ((value - min) / step) * TICK; paint(); }, []);
  useEffect(() => { if (value !== last.current) { last.current = value; ref.current!.scrollTo({ left: ((value - min) / step) * TICK, behavior: "smooth" }); } }, [value]);
  const mv = useMotionValue(0);
  return (
    <div className="ruler">
      <div className="scroll" ref={ref} role="slider" tabIndex={0} aria-label={label} aria-valuemin={min} aria-valuemax={max} aria-valuenow={value} aria-valuetext={format(value)}
        onKeyDown={(e) => { const v = keyStep(e, step, min, max, value); if (v !== undefined) onChange(v); }}
        onScroll={() => { paint(); const v = clamp(min + Math.round(ref.current!.scrollLeft / TICK) * step, min, max); if (v !== last.current) { last.current = v; haptic(3); onChange(v); } }}
        onPointerDown={(e) => { if (e.pointerType !== "mouse") return; const el = ref.current!, s = el.scrollLeft; el.classList.add("dragging"); startDrag(e, { move: (d) => { el.scrollLeft = s - d.dx; }, end: (d) => { el.classList.remove("dragging"); const from = el.scrollLeft, to = clamp(Math.round((from - d.vx * 0.18) / TICK) * TICK, 0, (n - 1) * TICK); mv.jump(from); const off = mv.on("change", (v) => { el.scrollLeft = v; }); spring(mv, to, T.glide).then(off); } }); }}>
        {Array.from({ length: n }, (_, i) => <span key={i} className="tick" data-major={i % major === 0 || undefined}><i /></span>)}
      </div>
      <div className="needle" />
    </div>
  );
}

/** Native scrolling supplies the momentum. We only bend the drum. */
export function Wheel<V extends string | number>({ options, value, onChange, label, format = String }: { options: V[]; value: V; onChange: (v: V) => void; label: string; format?: (v: V) => string }) {
  const ref = useRef<HTMLDivElement>(null); const H = 44; const cur = useRef(options.indexOf(value)); const settle = useRef(0);
  const paint = () => { const el = ref.current!, c = el.scrollTop / H; [...el.children].forEach((k, i) => { const d = clamp(i - c, -3, 3); (k as HTMLElement).style.transform = `rotateX(${-d * 21}deg) scale(${1 - Math.abs(d) * 0.05})`; (k as HTMLElement).style.opacity = String(1 - Math.min(0.62, Math.abs(d) * 0.34)); }); };
  useEffect(() => { ref.current!.scrollTop = cur.current * H; paint(); }, []);
  useEffect(() => { const i = options.indexOf(value); if (i !== cur.current) { cur.current = i; ref.current!.scrollTo({ top: i * H, behavior: "smooth" }); } }, [value]);
  return (
    <div className="wheel" ref={ref} role="spinbutton" tabIndex={0} aria-label={label} aria-valuenow={options.indexOf(value)} aria-valuemin={0} aria-valuemax={options.length - 1} aria-valuetext={format(value)}
      onScroll={() => { paint(); const i = clamp(Math.round(ref.current!.scrollTop / H), 0, options.length - 1); if (i !== cur.current) { cur.current = i; haptic(3); } clearTimeout(settle.current); settle.current = window.setTimeout(() => onChange(options[cur.current]!), 90); }}
      onKeyDown={(e) => { const d = { ArrowDown: 1, ArrowUp: -1 }[e.key]; if (d) { e.preventDefault(); onChange(options[clamp(options.indexOf(value) + d, 0, options.length - 1)]!); } }}
      onPointerDown={(e) => { if (e.pointerType !== "mouse") return; const el = ref.current!, s = el.scrollTop; el.style.scrollSnapType = "none"; let moved = false; startDrag(e, { move: (d) => { moved ||= Math.abs(d.dy) > 3; el.scrollTop = s - d.dy; }, end: (d) => { const r = el.getBoundingClientRect(); const to = moved ? Math.round((el.scrollTop - d.vy * 0.12) / H) : cur.current + Math.round((d.y - r.y - r.height / 2) / H); el.scrollTo({ top: clamp(to, 0, options.length - 1) * H, behavior: "smooth" }); setTimeout(() => { el.style.scrollSnapType = ""; }, 420); } }); }}>
      {options.map((o) => <div key={o} aria-hidden>{format(o)}</div>)}
    </div>
  );
}
const HOURS = Array.from({ length: 12 }, (_, i) => i + 1), MINS = Array.from({ length: 12 }, (_, i) => i * 5), pad = (n: number) => String(n).padStart(2, "0");
/** Lays wheels side by side under one selection band. */
export const WheelSet = ({ children, label }: { children: ReactNode; label: string }) => <div className="wheelset" role="group" aria-label={label}>{children}</div>;
/** Minutes since midnight in, minutes since midnight out. */
export function TimeWheels({ value, onChange }: { value: number; onChange: (v: number) => void }) {
  const h24 = Math.floor(value / 60), pm = h24 >= 12, h = h24 % 12 || 12, mi = value % 60; const put = (H: number, M: number, P: boolean) => onChange(((H % 12) + (P ? 12 : 0)) * 60 + M);
  return <div className="wheelset" role="group" aria-label="Time"><Wheel label="Hour" options={HOURS} value={h} onChange={(v) => put(v, mi, pm)} /><Wheel label="Minute" options={MINS} value={mi - (mi % 5)} format={pad} onChange={(v) => put(h, v, pm)} /><Wheel label="Morning or afternoon" options={["am", "pm"]} value={pm ? "pm" : "am"} onChange={(v) => put(h, mi, v === "pm")} /></div>;
}
export const fmtTime = (v: number) => `${Math.floor(v / 60) % 12 || 12}:${pad(v % 60)} ${v >= 720 ? "pm" : "am"}`;

/** Drag anywhere on the face. The hour hand follows the minutes the way a real one does. */
export function ClockDial({ value, onChange }: { value: number; onChange: (v: number) => void }) {
  const ref = useRef<HTMLDivElement>(null); const turn = useMotionValue(value); const [hand, setHand] = useState<"h" | "m">("m");
  const mr = useTransform(turn, (v) => (v % 60) * 6), hr = useTransform(turn, (v) => (v % 720) / 2); const live = useRef(value);
  useEffect(() => { if (value !== live.current) { live.current = value; spring(turn, value); } }, [value]);
  const ang = (x: number, y: number) => { const r = ref.current!.getBoundingClientRect(); return (Math.atan2(x - r.x - r.width / 2, -(y - r.y - r.height / 2)) * 180) / Math.PI; };
  return (
    <div className="grid gap-4">
      <div className="clock" ref={ref} role="slider" tabIndex={0} aria-label="Time" aria-valuemin={0} aria-valuemax={1439} aria-valuenow={value} aria-valuetext={fmtTime(value)}
        onKeyDown={(e) => { const d = { ArrowRight: 5, ArrowUp: 5, ArrowLeft: -5, ArrowDown: -5 }[e.key]; if (d) { e.preventDefault(); onChange((value + d + 1440) % 1440); } }}
        onPointerDown={(e) => { const r = ref.current!.getBoundingClientRect(), dist = Math.hypot(e.clientX - r.x - r.width / 2, e.clientY - r.y - r.height / 2); const which = dist < 58 ? "h" : "m"; setHand(which); let last = ang(e.clientX, e.clientY), raw = value; startDrag(e, { move: (d) => { const a = ang(d.x, d.y); let k = a - last; if (k > 180) k -= 360; if (k < -180) k += 360; last = a; raw += which === "m" ? k / 6 : k * 2; turn.set(raw); const v = ((Math.round(raw / 5) * 5) % 1440 + 1440) % 1440; if (v !== live.current) { live.current = v; haptic(3); onChange(v); } }, end: () => { spring(turn, Math.round(raw / 5) * 5, T.pop).then(() => turn.jump(live.current)); } }); }}>
        {Array.from({ length: 60 }, (_, i) => <span key={i} className="t" data-major={i % 5 === 0 || undefined} style={{ transform: `rotate(${i * 6}deg)` }}><i /></span>)}
        <m.div className="hand h" style={{ rotate: hr, opacity: hand === "h" ? 1 : 0.9 }} /><m.div className="hand m" style={{ rotate: mr }} /><div className="hub" />
      </div>
      <Segmented label="Morning or afternoon" options={[{ value: "am", label: "am" }, { value: "pm", label: "pm" }]} value={value >= 720 ? "pm" : "am"} onChange={(v) => onChange((value % 720) + (v === "pm" ? 720 : 0))} />
    </div>
  );
}

const DOW = ["Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"]; const dow = (d: Date) => (d.getDay() + 6) % 7;
export const day = (y: number, mo: number, d: number) => new Date(y, mo, d); export const same = (a?: Date, b?: Date) => !!a && !!b && a.toDateString() === b.toDateString(); const plus = (d: Date, n: number) => day(d.getFullYear(), d.getMonth(), d.getDate() + n);
export const fmtDay = (d: Date) => d.toLocaleDateString("en-GB", { weekday: "short", day: "numeric", month: "short" });

export function DateStrip({ start, days = 14, value, onChange, marked }: { start: Date; days?: number; value: Date; onChange: (d: Date) => void; marked?: (d: Date) => boolean }) {
  return <div className="dates" role="group" aria-label="Day">{Array.from({ length: days }, (_, i) => plus(start, i)).map((d) => <button key={+d} type="button" aria-pressed={same(d, value)} aria-label={fmtDay(d)} data-dot={marked?.(d) || undefined} onClick={(e) => { haptic(4); onChange(d); const b = e.currentTarget, p = b.parentElement!; p.scrollTo({ left: b.offsetLeft - p.offsetLeft - p.clientWidth / 2 + b.clientWidth / 2, behavior: "smooth" }); }}><span className="num">{d.getDate()}</span><small>{DOW[dow(d)]}</small></button>)}</div>;
}

type CalP = { today?: Date; marked?: (d: Date) => boolean; disabled?: (d: Date) => boolean } & ({ range?: false; value?: Date; onChange: (d: Date) => void } | { range: true; value?: [Date, Date?]; onChange: (r: [Date, Date?]) => void });
/** Months slide the way you are travelling through time. */
export function Calendar(p: CalP) {
  const first = p.range ? p.value?.[0] : p.value; const [view, setView] = useState(() => { const d = first ?? p.today ?? new Date(); return day(d.getFullYear(), d.getMonth(), 1); }); const [dir, setDir] = useState(1);
  const cells = useMemo(() => { const lead = dow(view), n = day(view.getFullYear(), view.getMonth() + 1, 0).getDate(); return [...Array<null>(lead).fill(null), ...Array.from({ length: n }, (_, i) => plus(view, i))]; }, [view]);
  const go = (n: number) => { setDir(n); setView(day(view.getFullYear(), view.getMonth() + n, 1)); }; const [a, b] = p.range ? (p.value ?? []) : [];
  const pick = (d: Date) => { haptic(4); if (!p.range) return p.onChange(d); if (!a || b || d < a) p.onChange([d]); else p.onChange([a, d]); };
  return (
    <div className="cal">
      <div className="flex items-center justify-between pb-2"><h3 className="text-heading pl-2" aria-live="polite">{view.toLocaleDateString("en-GB", { month: "long", year: "numeric" })}</h3><div className="flex"><button type="button" className="press grid place-items-center" style={{ width: 44, height: 44 }} aria-label="Previous month" onClick={() => go(-1)}><Icon of={ChevronLeft} /></button><button type="button" className="press grid place-items-center" style={{ width: 44, height: 44 }} aria-label="Next month" onClick={() => go(1)}><Icon of={ChevronRight} /></button></div></div>
      <div className="grid7">{DOW.map((d) => <span key={d} className="dow">{d.slice(0, 2)}</span>)}</div>
      <div style={{ position: "relative", overflow: "hidden", height: 44 * 6 }}>
        <AnimatePresence initial={false} custom={dir} mode="popLayout">
          <m.div key={+view} className="grid7" custom={dir} style={{ width: "100%" }} variants={{ in: (d: number) => ({ x: d * 40, opacity: 0 }), out: (d: number) => ({ x: d * -40, opacity: 0, transition: T.exit }) }} initial="in" animate={{ x: 0, opacity: 1 }} exit="out" transition={T.enter}>
            {cells.map((d, i) => { if (!d) return <span key={i} />; const on = p.range ? same(d, a) || same(d, b) : same(d, p.value as Date | undefined); const inside = !!(a && b && d >= a && d <= b); return <button key={i} type="button" className="day" aria-label={fmtDay(d)} aria-pressed={on} disabled={p.disabled?.(d)} data-today={same(d, p.today) || undefined} data-dot={p.marked?.(d) || undefined} data-in={inside || undefined} data-start={(p.range && same(d, a)) || undefined} data-end={(p.range && same(d, b ?? a)) || undefined} onClick={() => pick(d)}><span>{d.getDate()}</span></button>; })}
          </m.div>
        </AnimatePresence>
      </div>
    </div>
  );
}
export function DatePicker({ value, onChange, label, today }: { value?: Date; onChange: (d: Date) => void; label: string; today?: Date }) {
  return <Popover width={332} label={label} trigger={(p) => <button type="button" className="input press" aria-label={label} {...p}><span className="aff"><Icon of={CalIcon} size={20} /></span><span className={value ? "val" : "val text-ink3"}>{value ? fmtDay(value) : "Pick a day"}</span></button>}>{(close) => <div className="p-2"><Calendar value={value} today={today} onChange={(d) => { onChange(d); setTimeout(close, 140); }} /></div>}</Popover>;
}
