import { useEffect, useRef, useState, type ButtonHTMLAttributes, type ReactNode } from "react";
import { useMotionTemplate, useMotionValue, useTransform, type HTMLMotionProps } from "motion/react";
import * as m from "motion/react-m";
import { Check, ChevronRight, Copy } from "runeicons-react";
import { Icon, type Glyph, type Tone } from "./icons";
import { T, clamp, haptic, rubber, spring, startDrag, useControlled } from "./motion";

type BtnBase = { variant?: "primary" | "inverse" | "soft" | "ghost" | "danger"; size?: "sm" | "md" | "lg"; block?: boolean; icon?: Glyph; iconEnd?: Glyph; status?: "idle" | "busy" | "done"; doneLabel?: string };
export type ButtonProps = BtnBase & Omit<HTMLMotionProps<"button">, "children"> & { children?: ReactNode };

export function Button({ variant = "soft", size = "md", block, icon, iconEnd, status = "idle", doneLabel = "Saved", children, disabled, className, ...rest }: ButtonProps) {
  const only = icon && children === undefined;
  return (
    <m.button type="button" className={`btn ${className ?? ""}`} data-variant={variant} data-size={size} data-block={block || undefined} data-icon-only={only || undefined} disabled={disabled} aria-busy={status === "busy" || undefined} whileTap={disabled ? undefined : { scale: only ? 0.93 : 0.97 }} transition={T.press} {...rest}>
      <span className="swap">
        <span data-on={status === "idle"}>{icon && <Icon of={icon} size={size === "sm" ? 16 : 20} />}{children}{iconEnd && <Icon of={iconEnd} size={20} />}</span>
        {status !== "idle" && <span data-on={status === "busy"}><i className="spin" /></span>}
        {status !== "idle" && <span data-on={status === "done"}><Icon of={Check} size={20} />{doneLabel}</span>}
      </span>
    </m.button>
  );
}

export const IconButton = ({ icon, label, ...p }: Omit<ButtonProps, "icon" | "children"> & { icon: Glyph; label: string }) => <Button icon={icon} aria-label={label} {...p} />;
export const ButtonGroup = ({ children, label }: { children: ReactNode; label: string }) => <div className="btn-group" role="group" aria-label={label}>{children}</div>;

/** Slow while the person decides, quick when they let go. Space and Enter work the same way. */
export function HoldButton({ children, holdingLabel, onConfirm, ms = 1200, icon, block }: { children: ReactNode; holdingLabel: string; onConfirm: () => void; ms?: number; icon?: Glyph; block?: boolean }) {
  const [on, setOn] = useState(false); const t = useRef(0);
  const start = () => { if (on) return; setOn(true); haptic(6); t.current = window.setTimeout(() => { setOn(false); haptic([12, 40, 18]); onConfirm(); }, ms); };
  const stop = () => { clearTimeout(t.current); setOn(false); };
  useEffect(() => () => clearTimeout(t.current), []);
  const key = (e: React.KeyboardEvent, f: () => void) => { if (e.key === " " || e.key === "Enter") { e.preventDefault(); if (!e.repeat) f(); } };
  return (
    <m.button type="button" className="btn hold" data-variant="danger" data-size="lg" data-block={block || undefined} data-holding={on || undefined} style={{ "--hold": `${ms}ms` } as never} animate={{ scale: on ? 0.97 : 1 }} transition={T.press}
      onPointerDown={start} onPointerUp={stop} onPointerLeave={stop} onPointerCancel={stop} onKeyDown={(e) => key(e, start)} onKeyUp={(e) => key(e, stop)} onBlur={stop} onContextMenu={(e) => e.preventDefault()}>
      {icon && <Icon of={icon} size={20} />}{children}
      <span className="fill" aria-hidden>{holdingLabel}</span>
    </m.button>
  );
}

/** For the one action that cannot be a mis-tap: ending a match, starting an auction. */
export function SlideToConfirm({ label, doneLabel, onConfirm, tone }: { label: string; doneLabel: string; onConfirm: () => void; tone?: Tone }) {
  const ref = useRef<HTMLDivElement>(null); const x = useMotionValue(0); const [done, setDone] = useState(false);
  const max = () => (ref.current?.clientWidth ?? 300) - 62;
  const right = useTransform(x, (v) => (done ? 0 : Math.max(0, (ref.current?.clientWidth ?? 300) - v - 62)));
  const clip = useMotionTemplate`inset(0 ${right}px 0 0 round 999px)`;
  const fade = useTransform(x, (v) => clamp(1 - v / (max() * 0.55), 0, 1));
  const finish = () => { setDone(true); spring(x, max(), T.glide); haptic([10, 30, 16]); onConfirm(); };
  const reset = () => { setDone(false); spring(x, 0); };
  return (
    <div className="slide" ref={ref} data-tone={tone}>
      <m.span className="lbl" style={{ opacity: fade }}>{label}</m.span>
      <m.span className="trail" aria-hidden style={{ clipPath: clip }}><m.span initial={false} animate={{ opacity: done ? 1 : 0, y: done ? 0 : 6 }} transition={T.enter}>{doneLabel}</m.span></m.span>
      <m.button type="button" className="knob" style={{ x }} aria-label={done ? `${doneLabel}. Press to reset` : label}
        onPointerDown={(e) => { if (done) return; const s = x.get(); startDrag(e, { move: (d) => { const v = s + d.dx; x.set(v < 0 ? rubber(v, 80) : v > max() ? max() + rubber(v - max(), 60) : v); }, end: (d) => (x.get() > max() * 0.86 || (d.vx > 900 && x.get() > max() * 0.4) ? finish() : spring(x, 0, T.glide)) }); }}
        onClick={(e) => { if (done) reset(); else if (e.detail === 0) finish(); }}>
        <Icon of={done ? Check : ChevronRight} size={24} />
      </m.button>
    </div>
  );
}

export function Toggle({ pressed, defaultPressed = false, onChange, children, icon, label }: { pressed?: boolean; defaultPressed?: boolean; onChange?: (v: boolean) => void; children?: ReactNode; icon?: Glyph; label?: string }) {
  const [on, set] = useControlled(pressed, defaultPressed, onChange);
  return <button type="button" className="toggle" aria-pressed={on} aria-label={label} onClick={() => { haptic(4); set(!on); }}>{icon && <Icon of={icon} size={20} />}{children}</button>;
}

export function ToggleGroup<V extends string>({ options, value, onChange, multi, label }: { options: { value: V; label: string; icon?: Glyph }[]; value: V[]; onChange: (v: V[]) => void; multi?: boolean; label: string }) {
  return (
    <div className="flex flex-wrap gap-2" role={multi ? "group" : "radiogroup"} aria-label={label}>
      {options.map((o) => {
        const on = value.includes(o.value);
        return <button key={o.value} type="button" className="toggle" {...(multi ? { "aria-pressed": on } : { role: "radio", "aria-checked": on })} onClick={() => { haptic(4); onChange(multi ? (on ? value.filter((v) => v !== o.value) : [...value, o.value]) : [o.value]); }}>{o.icon && <Icon of={o.icon} size={20} />}{o.label}</button>;
      })}
    </div>
  );
}

export function CopyButton({ text, label = "Copy" }: { text: string; label?: string }) {
  const [done, setDone] = useState(false);
  useEffect(() => { if (!done) return; const t = setTimeout(() => setDone(false), 1600); return () => clearTimeout(t); }, [done]);
  return (
    <Button size="sm" onClick={() => { void navigator.clipboard?.writeText(text).catch(() => undefined); setDone(true); }}>
      <span className="swap"><span data-on={!done}><Icon of={Copy} size={20} />{label}</span><span data-on={done}><Icon of={Check} size={20} tone="good" />Copied</span></span>
    </Button>
  );
}
export type NativeButton = ButtonHTMLAttributes<HTMLButtonElement>;
