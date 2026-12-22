import { useEffect, useRef, useState, type CSSProperties } from "react";
import { animate, useInView, useMotionValue, useMotionValueEvent } from "motion/react";
import * as m from "motion/react-m";
import { EASE, T, haptic, reduced, startDrag } from "./motion";

const files = import.meta.glob<string>("../art/*.webp", { eager: true, query: "?url", import: "default" });
const url = (n: string) => files[`../art/${n}.webp`] ?? "";
export type ArtName = "cricket" | "football" | "basketball" | "volleyball" | "trophy" | "medal" | "stumps" | "mic" | "whistle" | "gavel" | "stopwatch" | "coins" | "calendar" | "bell" | "tier-gold" | "tier-silver" | "tier-bronze" | "tier-locked" | "podium" | "ground";
export const Art = ({ name, size = 96, alt = "", style }: { name: ArtName; size?: number; alt?: string; style?: CSSProperties }) => <img className="art" src={url(name)} alt={alt} width={size} style={{ width: size, height: "auto", ...style }} draggable={false} />;

const COLS = 8;
export const REELS = { cricket: 48, football: 48, "cricket-drop": 48, "football-drop": 48, coin: 24, trophy: 32, "tier-gold": 32, stumps: 28, gavel: 24, bell: 24, stopwatch: 24, podium: 18 } as const;
export type ReelName = keyof typeof REELS;
const mod = (a: number, n: number) => ((a % n) + n) % n;
const RATIO: Partial<Record<ReelName, number>> = { podium: 388 / 273 };

/** A strip of pre-rendered frames. `frame` is any number, wrapped into range, so it can be driven by time, a spring or a finger. */
function useReel(name: ReelName) {
  const n = REELS[name], rows = Math.ceil(n / COLS), frame = useMotionValue(0), ref = useRef<HTMLDivElement>(null);
  const paint = (v: number) => { const f = Math.floor(mod(v + 1e-4, n)); if (ref.current) ref.current.style.backgroundPosition = `${((f % COLS) / (COLS - 1)) * 100}% ${rows === 1 ? 0 : (Math.floor(f / COLS) / (rows - 1)) * 100}%`; };
  useMotionValueEvent(frame, "change", paint); useEffect(() => paint(frame.get()), []);
  const style = (size: number): CSSProperties => ({ width: size, height: size / (RATIO[name] ?? 1), backgroundImage: `url(${url(`${name}-reel`)})`, backgroundSize: `${COLS * 100}% ${rows * 100}%` });
  return { n, frame, ref, style };
}

/** `once` plays when it first appears or when `replay` changes. Loops stop when off screen. */
export function Reel({ name, size = 128, play = "once", replay = 0, seconds, hold = 0, alt = "", onDone, fadeTop }: { name: ReelName; size?: number; play?: "once" | "loop" | "still"; replay?: number; seconds?: number; hold?: number; alt?: string; onDone?: () => void; fadeTop?: boolean }) {
  const { n, frame, ref, style } = useReel(name); const seen = useInView(ref, { amount: 0.4 }); const done = useRef(onDone); done.current = onDone;
  useEffect(() => {
    if (play === "still") { frame.set(hold); return; }
    if (!seen) return; if (reduced()) { frame.set(play === "once" ? n - 1 : 0); done.current?.(); return; }
    frame.set(0); const a = animate(frame, play === "loop" ? n : n - 1, { duration: seconds ?? n / 30, ease: "linear", repeat: play === "loop" ? Infinity : 0, onComplete: () => done.current?.() });
    return () => a.stop();
  }, [seen, play, replay, hold]);
  return <div ref={ref} role={alt ? "img" : undefined} aria-label={alt || undefined} aria-hidden={alt ? undefined : true} style={{ ...style(size), flex: "none", ...(fadeTop && { maskImage: "linear-gradient(transparent, #000 26%)" }) }} />;
}

/** Flick it. Momentum carries on and friction wins. */
export function SpinBall({ name, size = 200, label }: { name: "cricket" | "football"; size?: number; label: string }) {
  const { frame, ref, style } = useReel(name); const run = useRef<{ stop: () => void }>(undefined); const k = 0.16;
  useEffect(() => { if (!reduced()) run.current = animate(frame, frame.get() + 40, { duration: 1.8, ease: EASE.out }); return () => run.current?.stop(); }, []);
  return <m.div whileTap={{ scale: 0.97 }} transition={T.press} style={{ touchAction: "pan-y", cursor: "grab", borderRadius: 999, width: size, height: size }} role="img" aria-label={label} onPointerDown={(e) => { run.current?.stop(); const s = frame.get(); startDrag(e, { move: (d) => frame.set(s + (d.dy - d.dx * 0.35) * k), end: (d) => { run.current = animate(frame, frame.get(), { type: "inertia", velocity: (d.vy - d.vx * 0.35) * k, power: 0.9, timeConstant: 620 }); } }); }}><div ref={ref} style={style(size)} /></m.div>;
}

/** The result is chosen first with real randomness. The animation only reveals it. */
export function CoinToss({ size = 132, onResult }: { size?: number; onResult: (r: "Heads" | "Tails") => void }) {
  const { frame, ref, style } = useReel("coin"); const y = useMotionValue(0), sx = useMotionValue(1), sy = useMotionValue(1); const [busy, setBusy] = useState(false);
  const flip = () => {
    if (busy) return; const heads = crypto.getRandomValues(new Uint8Array(1))[0]! % 2 === 0; const from = Math.round(frame.get() / 24) * 24, to = from + 24 * 4 + (heads ? 0 : 12); setBusy(true); haptic(10);
    if (reduced()) { frame.set(heads ? 0 : 12); setBusy(false); return onResult(heads ? "Heads" : "Tails"); }
    animate(sy, [1, 0.86, 1.06, 1, 0.9, 1], { duration: 1.3, times: [0, 0.1, 0.18, 0.4, 0.86, 1] }); animate(sx, [1, 1.08, 0.96, 1, 1.05, 1], { duration: 1.3, times: [0, 0.1, 0.18, 0.4, 0.86, 1] });
    animate(y, [0, 8, -size * 1.05, 0, -14, 0], { duration: 1.3, times: [0, 0.1, 0.46, 0.84, 0.92, 1], ease: ["easeOut", [0.12, 0.7, 0.4, 1], [0.6, 0, 0.88, 0.4], "easeOut", "easeIn"] });
    animate(frame, to, { duration: 1.0, delay: 0.1, ease: [0.2, 0.45, 0.55, 0.9] }).then(() => { haptic([14, 40, 8]); setTimeout(() => { setBusy(false); onResult(heads ? "Heads" : "Tails"); }, 200); });
  };
  return <button type="button" onClick={flip} aria-label="Toss the coin" aria-disabled={busy} style={{ paddingTop: size * 0.95 }}><m.div style={{ y, scaleX: sx, scaleY: sy }}><div ref={ref} style={style(size)} /></m.div></button>;
}

/** Floodlights come on one tower at a time. First run only. */
export function GroundReveal({ width = 340 }: { width?: number }) {
  const [on, setOn] = useState(reduced() ? 3 : 0); const ref = useRef<HTMLDivElement>(null); const seen = useInView(ref, { once: true, amount: 0.4 });
  useEffect(() => { if (!seen || reduced()) return; const t = [500, 820, 1060].map((ms, i) => setTimeout(() => { setOn(i + 1); haptic(6); }, ms)); return () => t.forEach(clearTimeout); }, [seen]);
  return <div ref={ref} className="relative mx-auto" role="img" aria-label="A cricket ground at night as its floodlights come on" style={{ width, aspectRatio: "1.12" }}>{[0, 1, 2, 3].map((i) => <m.img key={i} src={url(`ground-${i}`)} alt="" draggable={false} className="absolute inset-0 w-full" initial={false} animate={{ opacity: i <= on ? 1 : 0 }} transition={{ duration: 0.22, ease: "linear" }} />)}</div>;
}
