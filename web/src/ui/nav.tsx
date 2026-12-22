import { useEffect, useId, useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { useMotionTemplate, useMotionValue } from "motion/react";
import * as m from "motion/react-m";
import { ChevronLeft, ChevronRight } from "runeicons-react";
import { Icon, type Glyph } from "./icons";
import { T, haptic, spring } from "./motion";

type Tab<V extends string> = { value: V; label: string; icon?: Glyph };
type TabP<V extends string> = { options: Tab<V>[]; value: V; onChange: (v: V) => void; label: string };
const tabKeys = (e: React.KeyboardEvent<HTMLElement>) => { const d = { ArrowRight: 1, ArrowLeft: -1 }[e.key]; if (!d) return; e.preventDefault(); const f = [...e.currentTarget.querySelectorAll<HTMLElement>('[role="tab"]')], n = f[(f.indexOf(document.activeElement as HTMLElement) + d + f.length) % f.length]; n?.focus(); n?.click(); };

/** Two copies of the labels. The lit copy is clipped to the active slot, so text and pill change colour as one. */
export function Segmented<V extends string>({ options, value, onChange, label, solid }: TabP<V> & { solid?: boolean }) {
  const n = options.length, i = Math.max(0, options.findIndex((o) => o.value === value)); const ref = useRef<HTMLDivElement>(null);
  const l = useMotionValue(0), r = useMotionValue(0); const clip = useMotionTemplate`inset(4px ${r}px 4px ${l}px round 999px)`; const ready = useRef(false);
  useLayoutEffect(() => { const fit = () => { const w = ref.current!.clientWidth - 8, s = w / n, L = 4 + s * i, R = 4 + s * (n - 1 - i); if (!ready.current) { l.set(L); r.set(R); ready.current = true; return; } const fwd = L > l.get(); spring(l, L, { ...T.glide, damping: fwd ? 36 : 30 }); spring(r, R, { ...T.glide, damping: fwd ? 30 : 36 }); }; fit(); const ro = new ResizeObserver(() => { ready.current = false; fit(); }); ro.observe(ref.current!); return () => ro.disconnect(); }, [i, n]);
  const body = (o: Tab<V>) => <>{o.icon && <Icon of={o.icon} size={20} />}{o.label}</>;
  return <div className="seg" ref={ref} role="tablist" aria-label={label} data-solid={solid || undefined} onKeyDown={tabKeys}>{options.map((o) => <button key={o.value} type="button" role="tab" aria-selected={o.value === value} tabIndex={o.value === value ? 0 : -1} onClick={() => { if (o.value !== value) haptic(4); onChange(o.value); }}>{body(o)}</button>)}<m.div className="on" aria-hidden style={{ clipPath: clip }}>{options.map((o) => <span key={o.value}>{body(o)}</span>)}</m.div></div>;
}

export function Tabs<V extends string>({ options, value, onChange, label }: TabP<V>) {
  const id = useId();
  return <div className="under" role="tablist" aria-label={label} onKeyDown={tabKeys}>{options.map((o) => <button key={o.value} type="button" role="tab" aria-selected={o.value === value} tabIndex={o.value === value ? 0 : -1} style={{ position: "relative" }} onClick={() => onChange(o.value)}>{o.label}{o.value === value && <m.i layoutId={`${id}u`} transition={T.glide} style={{ position: "absolute", left: 0, right: 0, bottom: 0, height: 2, borderRadius: 2, background: "var(--accent-text)" }} />}</button>)}</div>;
}

/** A tab that is physically part of the panel it opens. */
export function FolderTabs<V extends string>({ options, value, onChange, label, children }: TabP<V> & { children: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null); const x = useMotionValue(0); const [w, setW] = useState(0); const i = options.findIndex((o) => o.value === value); const first = useRef(true);
  useEffect(() => { const fit = () => { const s = (ref.current!.clientWidth - 24) / options.length; setW(s); if (first.current) { x.set(12 + s * i); first.current = false; } else spring(x, 12 + s * i); }; fit(); const ro = new ResizeObserver(fit); ro.observe(ref.current!); return () => ro.disconnect(); }, [i]);
  const R = 14, F = 12, H = 44;
  return (
    <div className="folder"><div className="tabs" ref={ref} role="tablist" aria-label={label} onKeyDown={tabKeys}>
      <m.svg className="tab-bg" style={{ x: x, marginLeft: -F }} width={w + F * 2} height={H} aria-hidden>{w > 0 && <path fill="currentColor" d={`M0 ${H} Q${F} ${H} ${F} ${H - F} V${R} Q${F} 0 ${F + R} 0 H${F + w - R} Q${F + w} 0 ${F + w} ${R} V${H - F} Q${F + w} ${H} ${w + F * 2} ${H} Z`} />}</m.svg>
      {options.map((o) => <button key={o.value} type="button" role="tab" aria-selected={o.value === value} tabIndex={o.value === value ? 0 : -1} onClick={() => onChange(o.value)}>{o.label}</button>)}
    </div><div className="panel" role="tabpanel">{children}</div></div>
  );
}

export type NavTab = { id: string; label: string; icon: Glyph; active?: Glyph; dot?: boolean };
/** Outline when resting, duotone when current. Position never changes, so thumbs can learn it. */
export function BottomNav({ tabs, value, onChange, record }: { tabs: NavTab[]; value: string; onChange: (id: string) => void; record?: { icon: Glyph; label: string; onPress: () => void } }) {
  const mid = Math.ceil(tabs.length / 2);
  const tab = (t: NavTab) => <button key={t.id} type="button" aria-current={t.id === value ? "page" : undefined} onClick={() => { haptic(4); onChange(t.id); }}><Icon of={t.id === value ? t.active ?? t.icon : t.icon} size={24} />{t.dot && <i className="dot" aria-label="New" />}<span>{t.label}</span></button>;
  return <nav className="tabbar" aria-label="Main">{tabs.slice(0, record ? mid : undefined).map(tab)}{record && <m.button type="button" className="rec" style={{ transition: "none" }} whileTap={{ scale: 0.92 }} transition={T.press} aria-label={record.label} onClick={() => { haptic(8); record.onPress(); }}><Icon of={record.icon} size={24} /></m.button>}{record && tabs.slice(mid).map(tab)}</nav>;
}
export const RoundButton = ({ icon, label, onClick, dot }: { icon: Glyph; label: string; onClick?: () => void; dot?: boolean }) => <button type="button" className="round" aria-label={dot ? `${label}, new` : label} onClick={onClick}><Icon of={icon} size={24} />{dot && <i className="dot" />}</button>;
export const TopBar = ({ title, sub, left, right, center }: { title?: string; sub?: string; left?: ReactNode; right?: ReactNode; center?: boolean }) => <header className="topbar">{left ?? (center && <span style={{ width: 48 }} />)}<div className={center ? "flex-1 text-center min-w-0" : "flex-1 min-w-0"}>{title && <h2 className="text-heading truncate">{title}</h2>}{sub && <p className="text-label text-ink3">{sub}</p>}</div>{right ?? (center && <span style={{ width: 48 }} />)}</header>;

export const Breadcrumb = ({ path }: { path: { label: string; href?: string }[] }) => <nav aria-label="You are here"><ol className="crumbs">{path.map((p, i) => <li key={p.label} className="flex items-center gap-2">{i > 0 && <Icon of={ChevronRight} size={16} />}{i === path.length - 1 ? <span aria-current="page">{p.label}</span> : <a href={p.href ?? "#"} onClick={(e) => !p.href && e.preventDefault()}>{p.label}</a>}</li>)}</ol></nav>;
export function Pagination({ page, pages, onChange }: { page: number; pages: number; onChange: (p: number) => void }) {
  const s = Math.max(1, Math.min(page - 1, pages - 2)), list = Array.from({ length: Math.min(3, pages) }, (_, i) => s + i);
  return <nav className="pager" aria-label="Pages"><button type="button" aria-label="Previous" disabled={page === 1} onClick={() => onChange(page - 1)}><Icon of={ChevronLeft} size={20} /></button>{list.map((p) => <button key={p} type="button" aria-current={p === page ? "page" : undefined} onClick={() => onChange(p)}>{p}</button>)}<button type="button" aria-label="Next" disabled={page === pages} onClick={() => onChange(page + 1)}><Icon of={ChevronRight} size={20} /></button></nav>;
}
export const Steps = ({ at, of, label }: { at: number; of: number; label: string }) => <div className="steps" role="progressbar" aria-label={label} aria-valuemin={1} aria-valuemax={of} aria-valuenow={at}>{Array.from({ length: of }, (_, i) => <i key={i} data-on={i < at || undefined} />)}</div>;
export const Sidebar = ({ items, value, onChange, label }: { items: { id: string; label: string; icon?: Glyph; end?: ReactNode }[]; value: string; onChange: (id: string) => void; label: string }) => <nav className="sidenav" aria-label={label}>{items.map((i) => <button key={i.id} type="button" aria-current={i.id === value ? "page" : undefined} onClick={() => onChange(i.id)}>{i.icon && <Icon of={i.icon} size={20} />}{i.label}{i.end && <span className="ml-auto text-ink3">{i.end}</span>}</button>)}</nav>;

/** Horizontal rounds: Group, Quarter, Semi, Final. */
export const RoundStrip = ({ items, value, onChange }: { items: { id: string; top: string; main: string }[]; value: string; onChange: (id: string) => void }) => <div className="dates" role="group" aria-label="Round">{items.map((i) => <button key={i.id} type="button" aria-pressed={i.id === value} style={{ flexBasis: 72 }} onClick={() => onChange(i.id)}><small>{i.top}</small><span className="num">{i.main}</span></button>)}</div>;
