import { createContext, useContext, useId, useMemo, useRef, useState, type InputHTMLAttributes, type ReactNode, type TextareaHTMLAttributes } from "react";
import { useMotionValue } from "motion/react";
import * as m from "motion/react-m";
import { ChevronDown, CircleAlert, CloudUpload, Check, Minus, Plus, Search } from "runeicons-react";
import { Close } from "./glyphs";
import { Icon, type Glyph } from "./icons";
import { Popover } from "./overlay";
import { Roll } from "./display";
import { T, cx, haptic, spring, startDrag, useControlled } from "./motion";

const FieldCtx = createContext<{ id: string; bad: boolean } | null>(null);
const useField = () => useContext(FieldCtx);

export function Field({ label, hint, error, children }: { label: string; hint?: string; error?: string; children: ReactNode }) {
  const id = useId(); const v = useMemo(() => ({ id, bad: !!error }), [id, error]);
  return (
    <FieldCtx.Provider value={v}>
      <div className="field"><label htmlFor={id}>{label}</label>{children}
        {error ? <p className="hint err" id={`${id}h`} role="alert"><Icon of={CircleAlert} size={16} />{error}</p> : hint && <p className="hint" id={`${id}h`}>{hint}</p>}
      </div>
    </FieldCtx.Provider>
  );
}
const aria = (f: ReturnType<typeof useField>) => ({ id: f?.id, "aria-describedby": f ? `${f.id}h` : undefined, "aria-invalid": f?.bad || undefined });

/** Input group: anything before, anything after. */
export function Input({ before, after, icon, ...p }: InputHTMLAttributes<HTMLInputElement> & { before?: ReactNode; after?: ReactNode; icon?: Glyph }) {
  const f = useField();
  return <div className="input" data-invalid={f?.bad || undefined}>{icon && <span className="aff"><Icon of={icon} size={20} /></span>}{before && <span className="aff">{before}</span>}<input {...aria(f)} {...p} />{after && <span className="aff">{after}</span>}</div>;
}
export function Textarea({ max, value, defaultValue = "", onChange, ...p }: TextareaHTMLAttributes<HTMLTextAreaElement> & { max?: number }) {
  const f = useField(); const [n, setN] = useState(String(value ?? defaultValue).length);
  return <div className="input" data-invalid={f?.bad || undefined} style={{ alignItems: "end" }}><textarea {...aria(f)} maxLength={max} value={value} defaultValue={value === undefined ? defaultValue : undefined} onChange={(e) => { setN(e.target.value.length); onChange?.(e); }} {...p} />{max && <span className="aff text-label num pb-4">{max - n}</span>}</div>;
}
export function SearchField({ value, onChange, placeholder = "Search" }: { value: string; onChange: (v: string) => void; placeholder?: string }) {
  return <Input icon={Search} type="search" enterKeyHint="search" aria-label={placeholder} placeholder={placeholder} value={value} onChange={(e) => onChange(e.target.value)} after={value && <button type="button" aria-label="Clear" className="grid place-items-center" style={{ width: 40, height: 40, marginRight: -10 }} onClick={() => onChange("")}><Icon of={Close} size={20} /></button>} />;
}

/** One real input under six cells, so paste, autofill and screen readers behave. */
export function CodeInput({ length = 6, value, onChange, label }: { length?: number; value: string; onChange: (v: string) => void; label: string }) {
  return (
    <div className="otp"><input aria-label={label} autoComplete="one-time-code" autoCapitalize="characters" maxLength={length} value={value} onChange={(e) => onChange(e.target.value.toUpperCase().replace(/[^A-Z0-9]/g, "").slice(0, length))} />
      {Array.from({ length }, (_, i) => <span key={i} className="cell" aria-hidden data-active={i === Math.min(value.length, length - 1) || undefined}>{value[i] && <m.b key={value[i]} initial={{ opacity: 0, y: 8, scale: 0.9 }} animate={{ opacity: 1, y: 0, scale: 1 }} transition={T.pop}>{value[i]}</m.b>}</span>)}
    </div>
  );
}

export function Checkbox({ checked, onChange, label, round }: { checked: boolean | "mixed"; onChange: (v: boolean) => void; label: string; round?: boolean }) {
  return <button type="button" role="checkbox" className="check" data-round={round || undefined} aria-checked={checked} aria-label={label} onClick={() => { haptic(4); onChange(checked !== true); }}><svg viewBox="0 0 24 24"><path d={checked === "mixed" ? "M6 12h12" : "M5 12.5l4.5 4.5L19 7.5"} /></svg></button>;
}
export function Switch({ checked, defaultChecked = false, onChange, label }: { checked?: boolean; defaultChecked?: boolean; onChange?: (v: boolean) => void; label: string }) {
  const [on, set] = useControlled(checked, defaultChecked, onChange); const [down, setDown] = useState(false); const f = useField();
  return (
    <button type="button" role="switch" id={f?.id} className="switch" aria-checked={on} aria-label={label} onClick={() => { haptic(5); set(!on); }} onPointerDown={() => setDown(true)} onPointerUp={() => setDown(false)} onPointerLeave={() => setDown(false)} onPointerCancel={() => setDown(false)}>
      <m.i initial={false} animate={{ x: on ? (down ? 17 : 22) : 0, width: down ? 31 : 26 }} transition={T.glide} />
    </button>
  );
}

const arrows = (e: React.KeyboardEvent<HTMLElement>) => {
  const d = { ArrowDown: 1, ArrowRight: 1, ArrowUp: -1, ArrowLeft: -1 }[e.key]; if (!d) return; e.preventDefault();
  const f = [...e.currentTarget.querySelectorAll<HTMLElement>('[role="radio"]:not(:disabled)')], i = f.indexOf(document.activeElement as HTMLElement), n = f[(i + d + f.length) % f.length]; n?.focus(); n?.click();
};
export function RadioGroup<V extends string>({ options, value, onChange, label }: { options: { value: V; label: string }[]; value: V; onChange: (v: V) => void; label: string }) {
  return <div role="radiogroup" aria-label={label} onKeyDown={arrows} className="items">{options.map((o) => <button key={o.value} type="button" role="radio" aria-checked={o.value === value} tabIndex={o.value === value ? 0 : -1} className="item" onClick={() => { haptic(4); onChange(o.value); }}><span className="t"><b>{o.label}</b></span><i className="radio" /></button>)}</div>;
}
/** Big choices with a picture. Onboarding uses these. */
export function ChoiceCards<V extends string>({ options, value, onChange, label }: { options: { value: V; label: string; note?: string; lead?: ReactNode; disabled?: boolean }[]; value?: V; onChange: (v: V) => void; label: string }) {
  return (
    <div role="radiogroup" aria-label={label} className="grid gap-2" onKeyDown={arrows}>
      {options.map((o, i) => <button key={o.value} type="button" role="radio" className="choice" disabled={o.disabled} aria-checked={o.value === value} tabIndex={o.value === value || (!value && i === 0) ? 0 : -1} onClick={() => { haptic(6); onChange(o.value); }}>{o.lead}<span className="flex-1"><b className="block font-semibold">{o.label}</b>{o.note && <span className="text-ink2 block">{o.note}</span>}</span>{!o.disabled && <i className="radio" data-on={o.value === value} />}</button>)}
    </div>
  );
}

export function NumberStepper({ value, onChange, min = 0, max = 99, label, unit }: { value: number; onChange: (v: number) => void; min?: number; max?: number; label: string; unit?: string }) {
  const t = useRef(0); const v = useRef(value); v.current = value;
  const step = (d: number) => { const n = Math.min(max, Math.max(min, v.current + d)); if (n !== v.current) { haptic(4); onChange(n); } };
  const hold = (d: number) => { const run = (ms: number) => { t.current = window.setTimeout(() => { step(d); run(Math.max(50, ms * 0.82)); }, ms); }; run(420); };
  const btn = (d: number, I: Glyph, n: string) => <button type="button" aria-label={n} disabled={d < 0 ? value <= min : value >= max} onClick={() => step(d)} onPointerDown={() => hold(d)} onPointerUp={() => clearTimeout(t.current)} onPointerLeave={() => clearTimeout(t.current)}><Icon of={I} size={20} /></button>;
  return <div className="stepper" role="group" aria-label={label}>{btn(-1, Minus, `Less, ${label}`)}<span className="num" aria-live="polite"><Roll value={value} />{unit && <span className="text-ink3"> {unit}</span>}</span>{btn(1, Plus, `More, ${label}`)}</div>;
}

/** Drag across the row or tap. Used for skill ratings on a report card. */
export function Rating({ value, onChange, label }: { value: number; onChange: (v: number) => void; label: string }) {
  const at = (e: React.PointerEvent) => { const r = e.currentTarget.getBoundingClientRect(); return Math.min(5, Math.max(1, Math.ceil(((e.clientX - r.x) / r.width) * 5))); };
  return <div className="rate" role="radiogroup" aria-label={label} onKeyDown={arrows} onPointerMove={(e) => { if (e.buttons === 1) { const n = at(e); if (n !== value) { haptic(3); onChange(n); } } }}>{[1, 2, 3, 4, 5].map((n) => <button key={n} type="button" role="radio" aria-checked={n === value} aria-label={`${n} of 5`} tabIndex={n === (value || 1) ? 0 : -1} data-fill={n <= value || undefined} onClick={() => { haptic(4); onChange(n); }}>{n}</button>)}</div>;
}

type Opt<V> = { value: V; label: string; hint?: string; lead?: ReactNode };
export function Select<V extends string>({ options, value, onChange, placeholder = "Choose", label, search }: { options: Opt<V>[]; value?: V; onChange: (v: V) => void; placeholder?: string; label: string; search?: boolean }) {
  const f = useField(); const cur = options.find((o) => o.value === value);
  return (
    <Popover kind="listbox" width="match" label={label} trigger={(p, open) => <button type="button" className="input press" id={f?.id} aria-label={f ? undefined : label} {...p}>{cur?.lead}<span className={cx("val", !cur && "text-ink3")}>{cur?.label ?? placeholder}</span><m.span className="aff" animate={{ rotate: open ? 180 : 0 }} transition={T.glide}><Icon of={ChevronDown} size={20} /></m.span></button>}>
      {(close) => <Options {...{ options, value, search }} pick={(v) => { haptic(4); onChange(v); close(); }} />}
    </Popover>
  );
}
export const Combobox = <V extends string>(p: Parameters<typeof Select<V>>[0]) => <Select {...p} search />;
function Options<V extends string>({ options, value, pick, search }: { options: Opt<V>[]; value?: V; pick: (v: V) => void; search?: boolean }) {
  const [q, setQ] = useState(""); const list = options.filter((o) => `${o.label} ${o.hint ?? ""}`.toLowerCase().includes(q.trim().toLowerCase())); const [i, setI] = useState(Math.max(0, options.findIndex((o) => o.value === value))); const box = useRef<HTMLDivElement>(null);
  const go = (n: number) => { const k = (n + list.length) % list.length; setI(k); box.current?.querySelectorAll(".menu-i")[k]?.scrollIntoView({ block: "nearest" }); };
  return (
    <div onKeyDown={(e) => { if (e.key === "ArrowDown") { e.preventDefault(); go(i + 1); } if (e.key === "ArrowUp") { e.preventDefault(); go(i - 1); } if (e.key === "Enter" && list[i]) { e.preventDefault(); pick(list[i].value); } }}>
      {search && <div className="input" style={{ background: "transparent", border: 0, outline: 0, minHeight: 44, padding: "0 12px" }}><span className="aff"><Icon of={Search} size={20} /></span><input data-autofocus value={q} placeholder="Type to filter" aria-label="Filter" onChange={(e) => { setQ(e.target.value); setI(0); }} /></div>}
      <div ref={box} data-autofocus={search ? undefined : ""} tabIndex={search ? undefined : -1} style={{ outline: "none", maxHeight: 264, overflow: "auto", scrollbarWidth: "none" }}>
        {list.map((o, n) => <button key={o.value} type="button" role="option" aria-selected={o.value === value} tabIndex={-1} className="menu-i" data-active={n === i || undefined} onPointerMove={(e) => e.pointerType === "mouse" && setI(n)} onClick={() => pick(o.value)}>{o.lead}{o.label}<span className="end flex items-center gap-2">{o.hint}{o.value === value && <Icon of={Check} size={20} tone="accent" />}</span></button>)}
        {!list.length && <p className="text-ink2 text-center py-6">No match</p>}
      </div>
    </div>
  );
}
/** The phone's own picker, for long plain lists. */
export function NativeSelect({ options, value, onChange, label }: { options: { value: string; label: string }[]; value: string; onChange: (v: string) => void; label: string }) {
  const f = useField(); return <div className="input"><select id={f?.id} aria-label={label} value={value} onChange={(e) => onChange(e.target.value)} style={{ height: 50 }}>{options.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}</select><span className="aff" style={{ pointerEvents: "none" }}><Icon of={ChevronDown} size={20} /></span></div>;
}

export function FileDrop({ accept, label, hint, onFile }: { accept: string; label: string; hint: string; onFile: (f: File) => void }) {
  const [over, setOver] = useState(false); const [name, setName] = useState("");
  const take = (f?: File | null) => { if (f) { setName(f.name); onFile(f); } };
  return <label className="drop" data-over={over || undefined} onDragOver={(e) => { e.preventDefault(); setOver(true); }} onDragLeave={() => setOver(false)} onDrop={(e) => { e.preventDefault(); setOver(false); take(e.dataTransfer.files[0]); }}><input type="file" className="sr" accept={accept} onChange={(e) => take(e.target.files?.[0])} /><m.span animate={{ y: over ? -6 : 0 }} transition={T.pop}><Icon of={CloudUpload} size={32} tone={name ? "good" : "accent"} /></m.span><b className="font-semibold pt-1">{name || label}</b><span className="text-ink2">{name ? "Tap to choose a different file" : hint}</span></label>;
}

/** Swipe left or right on a row. A flick is enough. Always pair it with a tappable control for the same action. */
export function SwipeRow({ children, left, right }: { children: ReactNode; left?: { label: string; run: () => void }; right?: { label: string; run: () => void } }) {
  const x = useMotionValue(0); const ref = useRef<HTMLDivElement>(null); const L = useRef<HTMLDivElement>(null), R = useRef<HTMLDivElement>(null);
  const paint = (v: number) => { if (L.current) L.current.style.opacity = v > 0 ? "1" : "0"; if (R.current) R.current.style.opacity = v < 0 ? "1" : "0"; };
  return (
    <div className="swipe" ref={ref}>{left && <div className="under-l" ref={L} aria-hidden>{left.label}</div>}{right && <div className="under-r" ref={R} aria-hidden>{right.label}</div>}
      <m.div className="front" style={{ x }} onPointerDown={(e) => { if ((e.target as Element).closest("button")) return; startDrag(e, { move: (d) => { let v = Math.abs(d.dx) > 6 ? d.dx : 0; if ((v > 0 && !left) || (v < 0 && !right)) v *= 0.15; x.set(v); paint(v); }, end: (d) => { const v = x.get(), w = ref.current!.clientWidth, act = v > 0 ? left : right; const go = act && (Math.abs(v) > w * 0.4 || (Math.abs(d.vx) > 500 && Math.abs(v) > 30)); if (go) { haptic(14); spring(x, Math.sign(v) * w, T.panel).then(() => { act.run(); x.set(0); paint(0); }); } else spring(x, 0, T.glide); } }); }}>{children}</m.div>
    </div>
  );
}
