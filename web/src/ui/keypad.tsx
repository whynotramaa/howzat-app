import { useEffect, useRef, type ReactNode } from "react";
import { AnimatePresence } from "motion/react";
import * as m from "motion/react-m";
import { Backspace } from "./glyphs";
import { Icon, type Tone } from "./icons";
import { T, haptic } from "./motion";

/** Fires on press, not release. At a scoring desk or an auction, 80 ms is felt. */
const tap = (f: () => void) => ({ onPointerDown: (e: React.PointerEvent) => { if (e.button === 0) { haptic(6); f(); } }, onClick: (e: React.MouseEvent) => { if (e.detail === 0) f(); } });

export function Keypad({ value, onChange, max = 9, decimal, label }: { value: string; onChange: (v: string) => void; max?: number; decimal?: boolean; label: string }) {
  const v = useRef(value); v.current = value; const t = useRef(0);
  const add = (k: string) => { const c = v.current; if (k === "." ? c.includes(".") : c.replace(".", "").length >= max) return haptic([8, 40, 8]); onChange(k === "." ? `${c || "0"}.` : c === "0" ? k : c + k); };
  const back = () => onChange(v.current.slice(0, -1)); useEffect(() => () => clearTimeout(t.current), []);
  return (
    <div className="keys" role="group" aria-label={label}>
      {"123456789".split("").map((k) => <button key={k} type="button" className="key" {...tap(() => add(k))}>{k}</button>)}
      {decimal ? <button type="button" className="key" data-quiet {...tap(() => add("."))} aria-label="Decimal point">.</button> : <span />}
      <button type="button" className="key" {...tap(() => add("0"))}>0</button>
      <button type="button" className="key" data-quiet aria-label="Delete. Hold to clear" {...tap(back)} onPointerDown={() => { haptic(6); back(); t.current = window.setTimeout(() => { haptic(16); onChange(""); }, 500); }} onPointerUp={() => clearTimeout(t.current)} onPointerLeave={() => clearTimeout(t.current)}><Icon of={Backspace.Line} size={24} /></button>
    </div>
  );
}

/** Digits arrive from the key you pressed (below) and leave the same way. */
export function AmountDisplay({ value, prefix, suffix, placeholder = "0" }: { value: string; prefix?: string; suffix?: string; placeholder?: string }) {
  const [int = "", dec] = value.split("."); const s = Number(int || 0).toLocaleString("en-IN"); const chars = value ? [...(dec === undefined ? s : `${s}.${dec}`)] : [];
  return (
    <div className="flex items-baseline justify-center text-display font-head font-semibold" style={{ letterSpacing: 0, fontVariantNumeric: "tabular-nums", minHeight: "1em" }} aria-label={`${prefix ?? ""}${value || placeholder}${suffix ?? ""}`} role="text">
      {prefix && <span className="text-ink3">{prefix}</span>}
      {chars.length ? <AnimatePresence initial={false} mode="popLayout">{chars.map((c, i) => <m.span key={`${chars.length - i > 0 ? i : 0}${c}`} layout="position" initial={{ opacity: 0, y: 22, scale: 0.9 }} animate={{ opacity: 1, y: 0, scale: 1 }} exit={{ opacity: 0, y: 14, scale: 0.92, transition: T.exit }} transition={T.glide} className="inline-block">{c}</m.span>)}</AnimatePresence> : <span className="text-ink3">{placeholder}</span>}
      {suffix && <span className="text-ink3 text-title pl-1">{suffix}</span>}
    </div>
  );
}

export type ScoreKey = { id: string; label: ReactNode; name: string; tone?: Tone; kind?: "wicket"; wide?: boolean; small?: boolean };
export const CRICKET_KEYS: ScoreKey[] = [
  { id: "0", label: "0", name: "Dot ball" }, { id: "1", label: "1", name: "1 run" }, { id: "2", label: "2", name: "2 runs" }, { id: "3", label: "3", name: "3 runs" },
  { id: "4", label: "4", name: "Four", tone: "accent" }, { id: "6", label: "6", name: "Six", tone: "accent" }, { id: "W", label: "Wicket", name: "Wicket", kind: "wicket", wide: true },
  { id: "wd", label: "Wide", name: "Wide", small: true }, { id: "nb", label: "No-ball", name: "No-ball", small: true }, { id: "b", label: "Bye", name: "Bye", small: true }, { id: "lb", label: "Leg bye", name: "Leg bye", small: true },
];
export const ScorePad = ({ keys = CRICKET_KEYS, onKey, disabled }: { keys?: ScoreKey[]; onKey: (id: string) => void; disabled?: boolean }) => <div className="score" role="group" aria-label="Score this ball">{keys.map((k) => <button key={k.id} type="button" className="key" aria-label={k.name} disabled={disabled} data-tone={k.tone} data-kind={k.kind} data-wide={k.wide || undefined} data-small={k.small || undefined} {...tap(() => onKey(k.id))}>{k.label}</button>)}</div>;
export const Kbd = ({ children }: { children: ReactNode }) => <kbd className="kbd">{children}</kbd>;
