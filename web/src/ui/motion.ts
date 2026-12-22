import { useCallback, useEffect, useRef, useState } from "react";
import { animate, type MotionValue, type Transition } from "motion/react";

export const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));
export const cx = (...c: (string | false | null | undefined)[]) => c.filter(Boolean).join(" ");
export const reduced = () => typeof matchMedia !== "undefined" && matchMedia("(prefers-reduced-motion: reduce)").matches;
export const haptic = (ms: number | number[] = 8) => { try { navigator.userActivation?.hasBeenActive && navigator.vibrate?.(ms); } catch { /* unsupported */ } };

export const EASE = { out: [0.23, 1, 0.32, 1], inOut: [0.77, 0, 0.175, 1], drawer: [0.32, 0.72, 0, 1] } as const;

/** One name per job. Components never invent their own numbers. */
export const T = {
  press: { type: "spring", stiffness: 500, damping: 30, mass: 0.6 },
  glide: { type: "spring", stiffness: 360, damping: 32, mass: 0.6 },
  pop: { type: "spring", stiffness: 480, damping: 24, mass: 0.7 },
  panel: { type: "spring", stiffness: 420, damping: 42, mass: 0.9 },
  morph: { type: "spring", duration: 0.5, bounce: 0.18 },
  loose: { type: "spring", stiffness: 170, damping: 16, mass: 1 },
  enter: { duration: 0.24, ease: EASE.out },
  exit: { duration: 0.16, ease: EASE.out },
  draw: { duration: 0.9, ease: EASE.inOut },
  none: { duration: 0 },
} satisfies Record<string, Transition>;

/** Shrinking gaps, so a group lands as a wave and not a metronome. Capped so nothing waits past 200 ms. */
export const wave = (i: number, step = 0.045) => Math.min(0.2, step * i * (1 - Math.min(i, 8) * 0.045));

/** Past an edge, movement continues with rising friction instead of hitting a wall. */
export const rubber = (over: number, size: number, c = 0.45) => (over * size * c) / (size + c * Math.abs(over));

export const spring = (mv: MotionValue<number>, to: number, t: Transition = T.glide) => animate(mv, to, reduced() ? T.none : t);

export function useControlled<V>(value: V | undefined, initial: V, onChange?: (v: V) => void): [V, (v: V) => void] {
  const [inner, setInner] = useState(initial);
  const cb = useRef(onChange); cb.current = onChange;
  const set = useCallback((v: V) => { setInner(v); cb.current?.(v); }, []);
  return [value === undefined ? inner : value, set];
}

export function useWidth<E extends HTMLElement>() {
  const ref = useRef<E>(null); const [w, setW] = useState(0);
  useEffect(() => {
    if (!ref.current) return;
    const ro = new ResizeObserver(([e]) => setW(e!.contentRect.width));
    ro.observe(ref.current); return () => ro.disconnect();
  }, []);
  return [ref, w] as const;
}

export type DragInfo = { x: number; y: number; dx: number; dy: number; vx: number; vy: number };
/** One finger only, captured, with velocity in px/s measured over the last 80 ms. */
export function startDrag(e: React.PointerEvent, h: { move: (d: DragInfo) => void; end: (d: DragInfo) => void }) {
  if (!e.isPrimary || e.button > 0) return;
  const el = e.currentTarget as HTMLElement, id = e.pointerId, x0 = e.clientX, y0 = e.clientY;
  try { el.setPointerCapture(id); } catch { /* synthetic event */ }
  let pts = [{ x: x0, y: y0, t: e.timeStamp }];
  const info = (ev: PointerEvent): DragInfo => {
    const a = pts[0]!, b = pts[pts.length - 1]!, dt = Math.max(1, b.t - a.t) / 1000, stale = ev.timeStamp - b.t > 80;
    return { x: ev.clientX, y: ev.clientY, dx: ev.clientX - x0, dy: ev.clientY - y0, vx: stale ? 0 : (b.x - a.x) / dt, vy: stale ? 0 : (b.y - a.y) / dt };
  };
  const move = (ev: PointerEvent) => {
    if (ev.pointerId !== id) return;
    pts = [...pts, { x: ev.clientX, y: ev.clientY, t: ev.timeStamp }].filter((p) => ev.timeStamp - p.t < 80);
    h.move(info(ev));
  };
  const end = (ev: PointerEvent) => {
    if (ev.pointerId !== id) return;
    el.removeEventListener("pointermove", move); el.removeEventListener("pointerup", end); el.removeEventListener("pointercancel", end);
    h.end(info(ev));
  };
  el.addEventListener("pointermove", move); el.addEventListener("pointerup", end); el.addEventListener("pointercancel", end);
}
