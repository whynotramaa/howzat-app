import { createContext, useCallback, useContext, useEffect, useId, useLayoutEffect, useMemo, useRef, useState, useSyncExternalStore, type ReactNode, type RefObject } from "react";
import { AnimatePresence, useMotionValue, useTransform } from "motion/react";
import * as m from "motion/react-m";
import { Check, CircleAlert, CircleCheck, Search } from "runeicons-react";
import { Close } from "./glyphs";
import { Icon, type Glyph } from "./icons";
import { Portal, useLayer } from "./host";
import { T, clamp, haptic, rubber, spring, startDrag } from "./motion";

const FOCUS = 'button:not(:disabled),[href],input:not(:disabled),select,textarea,[tabindex]:not([tabindex="-1"])';

/** Focus moves in, stays in, and returns to where it came from. */
function useTrap(ref: RefObject<HTMLElement | null>, onClose: () => void, trap = true) {
  const cb = useRef(onClose); cb.current = onClose;
  useEffect(() => {
    const el = ref.current; if (!el) return;
    const back = document.activeElement as HTMLElement | null;
    if (!el.contains(back)) (el.querySelector<HTMLElement>("[data-autofocus]") ?? el).focus({ preventScroll: true });
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") { e.stopPropagation(); cb.current(); }
      if (e.key !== "Tab" || !trap) return;
      const f = [...el.querySelectorAll<HTMLElement>(FOCUS)]; if (!f.length) return e.preventDefault();
      const i = f.indexOf(document.activeElement as HTMLElement);
      if (e.shiftKey && i <= 0) { e.preventDefault(); f[f.length - 1]!.focus(); } else if (!e.shiftKey && i === f.length - 1) { e.preventDefault(); f[0]!.focus(); }
    };
    el.addEventListener("keydown", key);
    return () => { el.removeEventListener("keydown", key); if (el.contains(document.activeElement) || document.activeElement === document.body) back?.focus?.({ preventScroll: true }); };
  }, [ref, trap]);
}

type Modal = { open: boolean; onClose: () => void; title: string; children: ReactNode; description?: string };

function SheetBody({ onClose, title, children, foot, hideTitle }: Omit<Modal, "open"> & { foot?: ReactNode; hideTitle?: boolean }) {
  const ref = useRef<HTMLDivElement>(null), body = useRef<HTMLDivElement>(null); const id = useId();
  const y = useMotionValue(0); const h = useRef(600);
  const dim = useTransform(y, (v) => clamp(1 - v / h.current, 0, 1));
  useTrap(ref, onClose);
  useLayoutEffect(() => { h.current = ref.current!.offsetHeight; y.set(h.current); const a = spring(y, 0, T.panel); return () => a.stop(); }, [y]);
  const drag = (e: React.PointerEvent) => {
    const s = y.get();
    startDrag(e, { move: (d) => { const v = s + d.dy; y.set(v < 0 ? rubber(v, 120) : v); }, end: (d) => (d.vy > 480 || y.get() > h.current * 0.42 ? onClose() : spring(y, 0, { ...T.panel, velocity: d.vy })) });
  };
  return (
    <>
      <m.div className="scrim" style={{ opacity: dim }} exit={{ opacity: 0 }} transition={T.exit} onClick={onClose} />
      <m.div className="sheet" ref={ref} role="dialog" aria-modal aria-labelledby={id} tabIndex={-1} style={{ y }} exit={{ y: "100%" }} transition={{ type: "tween", duration: 0.26, ease: T.exit.ease }}>
        <div className="grab" onPointerDown={drag}>
          <div className={hideTitle ? "sr" : "flex items-center justify-between pb-4"}><h2 id={id} className="text-heading">{title}</h2>
            <button type="button" className="round" style={{ width: 36, height: 36, background: "var(--s2)" }} aria-label="Close" onPointerDown={(e) => e.stopPropagation()} onClick={onClose}><Icon of={Close} size={20} /></button></div>
        </div>
        <div className="body" ref={body}>{children}</div>
        {foot && <div className="foot">{foot}</div>}
      </m.div>
    </>
  );
}
export function Sheet({ open, ...p }: Modal & { foot?: ReactNode; hideTitle?: boolean }) {
  return <Portal><AnimatePresence>{open && <SheetBody key="s" {...p} />}</AnimatePresence></Portal>;
}

function SideBody({ onClose, title, children }: Omit<Modal, "open">) {
  const ref = useRef<HTMLDivElement>(null); useTrap(ref, onClose);
  return (
    <>
      <m.div className="scrim" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} transition={T.enter} onClick={onClose} />
      <m.div className="side" ref={ref} role="dialog" aria-modal aria-label={title} tabIndex={-1} initial={{ x: "100%" }} animate={{ x: 0, transition: { duration: 0.4, ease: [0.32, 0.72, 0, 1] } }} exit={{ x: "100%", transition: { duration: 0.24, ease: T.exit.ease } }}>
        <div className="flex items-center justify-between pb-5"><h2 className="text-heading">{title}</h2><button type="button" className="round" aria-label="Close" onClick={onClose}><Icon of={Close} size={20} /></button></div>
        {children}
      </m.div>
    </>
  );
}
export const Drawer = ({ open, ...p }: Modal) => <Portal><AnimatePresence>{open && <SideBody key="d" {...p} />}</AnimatePresence></Portal>;

function DialogBody({ onClose, title, description, children, alert, art }: Omit<Modal, "open"> & { alert?: boolean; art?: ReactNode }) {
  const ref = useRef<HTMLDivElement>(null); const id = useId(); useTrap(ref, onClose);
  return (
    <>
      <m.div className="scrim" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} transition={T.enter} onClick={alert ? undefined : onClose} />
      <div className="dialog-wrap">
        <m.div className="dialog" ref={ref} role={alert ? "alertdialog" : "dialog"} aria-modal aria-labelledby={id} aria-describedby={`${id}d`} tabIndex={-1} initial={{ opacity: 0, scale: 0.95, y: 10 }} animate={{ opacity: 1, scale: 1, y: 0 }} exit={{ opacity: 0, scale: 0.97, transition: T.exit }} transition={T.panel}>
          {art && <div className="grid place-items-center pb-4">{art}</div>}
          <h2 id={id} className={`text-heading ${art ? "text-center" : ""}`}>{title}</h2>
          {description && <p id={`${id}d`} className={`text-ink2 pt-1 ${art ? "text-center" : ""}`}>{description}</p>}
          <div className="pt-6">{children}</div>
        </m.div>
      </div>
    </>
  );
}
export const Dialog = ({ open, ...p }: Modal & { art?: ReactNode }) => <Portal><AnimatePresence>{open && <DialogBody key="d" {...p} />}</AnimatePresence></Portal>;
/** Tapping outside does nothing here. The person has to choose. */
export const AlertDialog = ({ open, ...p }: Modal & { art?: ReactNode }) => <Portal><AnimatePresence>{open && <DialogBody key="a" alert {...p} />}</AnimatePresence></Portal>;

/* ---------------------------------------------------------------- anchored */
type Place = "top" | "bottom"; type Align = "start" | "center" | "end";
type Anchor = { x: number; y: number; w: number; h: number };

function Pop({ anchor, children, onClose, place = "bottom", align = "start", kind, instant, width, trap = true, role = "dialog", label, id }: { anchor: () => Anchor | null; children: ReactNode; onClose: () => void; place?: Place; align?: Align; kind?: "tip"; instant?: boolean; width?: number | "match"; trap?: boolean; role?: string; label?: string; id?: string }) {
  const ref = useRef<HTMLDivElement>(null); const layer = useLayer(); const [pos, setPos] = useState<{ left: number; top: number; origin: string; max: number; w?: number }>();
  useLayoutEffect(() => {
    const el = ref.current, a = anchor(); if (!el || !a || !layer) return;
    const fit = () => {
      const a = anchor(); if (!a) return; const L = layer.getBoundingClientRect(), gap = kind ? 8 : 6, w = width === "match" ? a.w : width ?? el.offsetWidth, h = el.scrollHeight + 2;
      const ax = a.x - L.x, ay = a.y - L.y, below = L.height - ay - a.h - gap - 8, above = ay - gap - 8;
      const up = place === "top" ? above > Math.min(h, 120) || above > below : below < Math.min(h, 220) && above > below;
      const H = Math.min(h, up ? above : below); const want = align === "start" ? ax : align === "end" ? ax + a.w - w : ax + a.w / 2 - w / 2; const left = clamp(want, 8, Math.max(8, L.width - w - 8));
      setPos({ left, top: up ? ay - gap - H : ay + a.h + gap, max: H, w: width === "match" ? a.w : width, origin: `${clamp(ax + a.w / 2 - left, 0, w)}px ${up ? "100%" : "0%"}` });
    };
    fit(); addEventListener("scroll", fit, true); addEventListener("resize", fit); return () => { removeEventListener("scroll", fit, true); removeEventListener("resize", fit); };
  }, [layer]);
  useEffect(() => {
    if (kind) return; const out = (e: PointerEvent) => { const t = e.target as Element; if (!ref.current?.contains(t) && !t.closest?.(".pop")) { e.stopPropagation(); onClose(); } };
    const r = setTimeout(() => document.addEventListener("pointerdown", out, true)); return () => { clearTimeout(r); document.removeEventListener("pointerdown", out, true); };
  }, []);
  const noop = useRef<HTMLDivElement>(null); useTrap(kind || !trap ? noop : ref, onClose, trap);
  return (
    <m.div className="pop" ref={ref} id={id} data-kind={kind} role={role} aria-label={label} tabIndex={kind ? undefined : -1} style={{ left: pos?.left ?? 0, top: pos?.top ?? 0, width: pos?.w, maxHeight: pos?.max, transformOrigin: pos?.origin }}
      initial={instant ? false : { opacity: 0, scale: 0.95 }} animate={{ opacity: 1, scale: 1 }} exit={instant ? { opacity: 0, transition: T.none } : { opacity: 0, scale: 0.97, transition: { duration: 0.12, ease: T.exit.ease } }} transition={{ duration: kind ? 0.13 : 0.19, ease: T.enter.ease }}>
      {children}
    </m.div>
  );
}

export type TriggerProps = { ref: (e: HTMLElement | null) => void; onClick: (e: React.MouseEvent) => void; "aria-expanded": boolean; "aria-haspopup": "dialog" | "menu" | "listbox" };
/** Opened by keyboard it simply appears. Opened by touch it grows from the thing you touched. */
export function Popover({ trigger, children, place, align, width, kind = "dialog", label, onOpenChange }: { trigger: (p: TriggerProps, open: boolean) => ReactNode; children: (close: () => void) => ReactNode; place?: Place; align?: Align; width?: number | "match"; kind?: "dialog" | "menu" | "listbox"; label?: string; onOpenChange?: (o: boolean) => void }) {
  const [open, setOpen] = useState(false); const el = useRef<HTMLElement | null>(null); const inst = useRef(false);
  const set = (o: boolean) => { setOpen(o); onOpenChange?.(o); }; const close = useCallback(() => set(false), []);
  return (
    <>
      {trigger({ ref: (e) => { el.current = e; }, onClick: (e) => { inst.current = e.detail === 0; set(!open); }, "aria-expanded": open, "aria-haspopup": kind }, open)}
      <Portal><AnimatePresence>{open && <Pop key="p" anchor={() => rect(el.current)} onClose={close} place={place} align={align} width={width} instant={inst.current} role={kind} label={label}>{children(close)}</Pop>}</AnimatePresence></Portal>
    </>
  );
}
const rect = (e: Element | null): Anchor | null => { if (!e) return null; const r = e.getBoundingClientRect(); return { x: r.x, y: r.y, w: r.width, h: r.height }; };

let lastTip = 0;
/** First tooltip waits. Its neighbours, straight after, do not. */
export function Tooltip({ tip, children, place = "top" }: { tip: string; children: ReactNode; place?: Place }) {
  const [open, setOpen] = useState(false); const el = useRef<HTMLSpanElement>(null); const t = useRef(0); const inst = useRef(false); const id = useId();
  const show = (now = false) => { inst.current = now || performance.now() - lastTip < 320; clearTimeout(t.current); t.current = window.setTimeout(() => setOpen(true), inst.current ? 0 : 420); };
  const hide = () => { clearTimeout(t.current); if (open) lastTip = performance.now(); setOpen(false); };
  useEffect(() => () => clearTimeout(t.current), []);
  return (
    <span ref={el} className="inline-flex" aria-describedby={open ? id : undefined} onPointerEnter={(e) => e.pointerType === "mouse" && show()} onPointerLeave={hide} onFocus={(e) => (e.target as Element).matches(":focus-visible") && show(true)} onBlur={hide}>
      {children}
      <Portal><AnimatePresence>{open && <Pop key="t" id={id} kind="tip" role="tooltip" anchor={() => rect(el.current)} onClose={hide} place={place} align="center" instant={inst.current}>{tip}</Pop>}</AnimatePresence></Portal>
    </span>
  );
}

export function HoverCard({ children, card }: { children: ReactNode; card: ReactNode }) {
  const [open, setOpen] = useState(false); const el = useRef<HTMLSpanElement>(null); const t = useRef(0);
  const at = (o: boolean, ms: number) => { clearTimeout(t.current); t.current = window.setTimeout(() => setOpen(o), ms); };
  useEffect(() => () => clearTimeout(t.current), []);
  return (
    <span ref={el} className="inline-flex" onPointerEnter={(e) => e.pointerType === "mouse" && at(true, 320)} onPointerLeave={() => at(false, 160)} onClick={() => setOpen((o) => !o)}>
      {children}
      <Portal><AnimatePresence>{open && <Pop key="h" anchor={() => rect(el.current)} onClose={() => setOpen(false)} trap={false} role="group"><div className="p-3" onPointerEnter={() => clearTimeout(t.current)} onPointerLeave={() => at(false, 120)}>{card}</div></Pop>}</AnimatePresence></Portal>
    </span>
  );
}

/* ---------------------------------------------------------------- menus */
export type MenuItem = { label: string; icon?: Glyph; end?: ReactNode; onSelect?: () => void; danger?: boolean; disabled?: boolean; checked?: boolean } | "-" | { heading: string };
export function MenuList({ items, close }: { items: MenuItem[]; close: () => void }) {
  const ref = useRef<HTMLDivElement>(null); const type = useRef({ s: "", t: 0 });
  useEffect(() => { ref.current?.querySelector<HTMLElement>(".menu-i:not(:disabled)")?.focus({ preventScroll: true }); }, []);
  const key = (e: React.KeyboardEvent) => {
    const f = [...ref.current!.querySelectorAll<HTMLElement>(".menu-i:not(:disabled)")], i = f.indexOf(document.activeElement as HTMLElement);
    const go = (n: number) => { e.preventDefault(); f[(n + f.length) % f.length]?.focus(); };
    if (e.key === "ArrowDown") go(i + 1); else if (e.key === "ArrowUp") go(i - 1); else if (e.key === "Home") go(0); else if (e.key === "End") go(f.length - 1);
    else if (e.key.length === 1 && e.key !== " ") { const k = type.current; k.s = e.timeStamp - k.t > 600 ? e.key : k.s + e.key; k.t = e.timeStamp; f.find((x) => x.textContent?.toLowerCase().startsWith(k.s.toLowerCase()))?.focus(); }
  };
  return (
    <div ref={ref} onKeyDown={key} style={{ minWidth: 210 }}>
      {items.map((it, i) => it === "-" ? <div key={i} className="menu-sep" role="separator" /> : "heading" in it ? <div key={i} className="menu-h">{it.heading}</div> : (
        <button key={i} type="button" role={it.checked === undefined ? "menuitem" : "menuitemcheckbox"} aria-checked={it.checked} tabIndex={-1} className="menu-i" data-danger={it.danger || undefined} disabled={it.disabled} onPointerMove={(e) => e.pointerType === "mouse" && e.currentTarget.focus({ preventScroll: true })} onClick={() => { it.onSelect?.(); close(); }}>
          {it.icon && <Icon of={it.icon} size={20} />}{it.label}<span className="end">{it.checked ? <Icon of={Check} size={20} tone="accent" /> : it.end}</span>
        </button>
      ))}
    </div>
  );
}
export const DropdownMenu = ({ trigger, items, align, label }: { trigger: (p: TriggerProps, open: boolean) => ReactNode; items: MenuItem[]; align?: Align; label: string }) => <Popover kind="menu" align={align} label={label} trigger={trigger}>{(close) => <MenuList items={items} close={close} />}</Popover>;

/** Right click, or press and hold on touch. */
export function ContextMenu({ items, children, label }: { items: MenuItem[]; children: ReactNode; label: string }) {
  const [at, setAt] = useState<Anchor | null>(null); const t = useRef(0); const shown = useRef<Anchor | null>(null); if (at) shown.current = at;
  const open = (x: number, y: number) => { haptic(12); setAt({ x, y, w: 0, h: 0 }); };
  return (
    <div onContextMenu={(e) => { e.preventDefault(); open(e.clientX, e.clientY); }} onPointerDown={(e) => { if (e.pointerType !== "touch") return; const { clientX: x, clientY: y } = e; t.current = window.setTimeout(() => open(x, y), 450); }} onPointerMove={(e) => Math.abs(e.movementX) + Math.abs(e.movementY) > 6 && clearTimeout(t.current)} onPointerUp={() => clearTimeout(t.current)} onPointerCancel={() => clearTimeout(t.current)}>
      {children}
      <Portal><AnimatePresence>{at && <Pop key="c" anchor={() => shown.current} onClose={() => setAt(null)} role="menu" label={label}><MenuList items={items} close={() => setAt(null)} /></Pop>}</AnimatePresence></Portal>
    </div>
  );
}

export function Menubar({ menus }: { menus: { label: string; items: MenuItem[] }[] }) {
  return <div role="menubar" className="card inline-flex p-1" style={{ borderRadius: 999 }}>{menus.map((x) => <DropdownMenu key={x.label} label={x.label} items={x.items} trigger={(p, open) => <Button2 {...p} data-open={open}>{x.label}</Button2>} />)}</div>;
}
const Button2 = ({ children, ...p }: TriggerProps & { children: ReactNode; "data-open": boolean }) => <button type="button" role="menuitem" className="press" style={{ height: 40, padding: "0 16px", borderRadius: 999, fontWeight: 500, background: p["data-open"] ? "var(--s3)" : undefined }} {...p}>{children}</button>;

/** No open animation. People who use this use it all day. */
export function Command({ open, onClose, groups, placeholder = "Search" }: { open: boolean; onClose: () => void; placeholder?: string; groups: { heading: string; items: { label: string; hint?: string; icon?: Glyph; lead?: ReactNode; onSelect: () => void }[] }[] }) {
  if (!open) return null;
  return <Portal><CommandBody {...{ onClose, groups, placeholder }} /></Portal>;
}
function CommandBody({ onClose, groups, placeholder }: { onClose: () => void; placeholder: string; groups: { heading: string; items: { label: string; hint?: string; icon?: Glyph; lead?: ReactNode; onSelect: () => void }[] }[] }) {
  const ref = useRef<HTMLDivElement>(null); const [q, setQ] = useState(""); const [i, setI] = useState(0); useTrap(ref, onClose);
  const found = useMemo(() => groups.map((g) => ({ ...g, items: g.items.filter((x) => `${x.label} ${x.hint ?? ""}`.toLowerCase().includes(q.trim().toLowerCase())) })).filter((g) => g.items.length), [groups, q]);
  const flat = found.flatMap((g) => g.items);
  const run = (n: number) => { flat[n]?.onSelect(); onClose(); };
  return (
    <>
      <div className="scrim" onClick={onClose} />
      <div className="dialog-wrap" style={{ alignItems: "start", paddingTop: "12vh" }}>
        <div className="dialog" ref={ref} role="dialog" aria-modal aria-label="Search" tabIndex={-1} style={{ padding: 8, width: "min(100%, 520px)" }} onKeyDown={(e) => { if (e.key === "ArrowDown") { e.preventDefault(); setI((i + 1) % flat.length); } if (e.key === "ArrowUp") { e.preventDefault(); setI((i - 1 + flat.length) % flat.length); } if (e.key === "Enter") { e.preventDefault(); run(i); } }}>
          <div className="input" style={{ background: "transparent", border: 0, outline: 0 }}><span className="aff"><Icon of={Search} size={20} /></span><input data-autofocus placeholder={placeholder} value={q} onChange={(e) => { setQ(e.target.value); setI(0); }} role="combobox" aria-expanded aria-controls="cmd" aria-label={placeholder} /></div>
          <div id="cmd" role="listbox" style={{ maxHeight: 340, overflow: "auto", scrollbarWidth: "none" }}>
            {found.map((g) => <div key={g.heading}><div className="menu-h">{g.heading}</div>{g.items.map((x) => { const n = flat.indexOf(x); return <button key={x.label} type="button" role="option" aria-selected={n === i} tabIndex={-1} className="menu-i" data-active={n === i || undefined} onPointerMove={() => setI(n)} onClick={() => run(n)}>{x.lead}{x.icon && <Icon of={x.icon} size={20} />}{x.label}<span className="end">{x.hint}</span></button>; })}</div>)}
            {!flat.length && <p className="text-ink2 text-center py-12">Nothing matches "{q}"</p>}
          </div>
        </div>
      </div>
    </>
  );
}

/* ---------------------------------------------------------------- toasts */
type ToastT = { id: number; title: string; body?: string; kind: "plain" | "good" | "bad" | "busy"; action?: { label: string; run: () => void }; ms: number };
type Store = { list: ToastT[]; subs: Set<() => void>; n: number };
const Ctx = createContext<Store | null>(null);
export function Toaster({ children }: { children: ReactNode }) {
  const [s] = useState<Store>(() => ({ list: [], subs: new Set(), n: 0 }));
  return <Ctx.Provider value={s}>{children}<Portal><Toasts s={s} /></Portal></Ctx.Provider>;
}
export function useToast() {
  const s = useContext(Ctx)!;
  return useMemo(() => {
    const emit = () => s.subs.forEach((f) => f());
    const put = (t: Partial<ToastT> & { title: string }, id = ++s.n) => { const next = { kind: "plain", ms: 4000, ...t, id } as ToastT; s.list = s.list.some((x) => x.id === id) ? s.list.map((x) => (x.id === id ? next : x)) : [next, ...s.list].slice(0, 4); emit(); return id; };
    return { show: put, good: (title: string, body?: string) => put({ title, body, kind: "good" }), bad: (title: string, body?: string) => put({ title, body, kind: "bad", ms: 7000 }), close: (id: number) => { s.list = s.list.filter((x) => x.id !== id); emit(); },
      /** The same toast changes from working to done, so the eye follows one object. */
      track: async <V,>(p: Promise<V>, t: { busy: string; done: string; fail: string }) => { const id = put({ title: t.busy, kind: "busy", ms: 1e9 }); try { const v = await p; put({ title: t.done, kind: "good" }, id); return v; } catch (e) { put({ title: t.fail, kind: "bad", ms: 7000 }, id); throw e; } } };
  }, [s]);
}
function Toasts({ s }: { s: Store }) {
  const list = useSyncExternalStore((f) => { s.subs.add(f); return () => s.subs.delete(f); }, () => s.list); const [wide, setWide] = useState(false); const { close } = useToast();
  return (
    <div className="toasts" role="region" aria-label="Messages" aria-live="polite" onPointerEnter={(e) => e.pointerType === "mouse" && setWide(true)} onPointerLeave={() => setWide(false)} style={{ height: list.length && wide ? list.length * 72 : undefined, pointerEvents: wide ? "auto" : undefined }}>
      <AnimatePresence>{list.map((t, i) => <ToastItem key={t.id} t={t} i={i} wide={wide} close={() => close(t.id)} />)}</AnimatePresence>
    </div>
  );
}
function ToastItem({ t, i, wide, close }: { t: ToastT; i: number; wide: boolean; close: () => void }) {
  const left = useRef(t.ms); const [held, setHeld] = useState(false);
  useEffect(() => { left.current = t.ms; }, [t]);
  useEffect(() => {
    if (wide || held || t.ms > 1e6) return; let t0 = performance.now(), h = window.setTimeout(close, left.current);
    const vis = () => { if (document.hidden) { clearTimeout(h); left.current -= performance.now() - t0; } else { t0 = performance.now(); h = window.setTimeout(close, left.current); } };
    document.addEventListener("visibilitychange", vis);
    return () => { clearTimeout(h); left.current -= performance.now() - t0; document.removeEventListener("visibilitychange", vis); };
  }, [wide, held, t]);
  const ico = t.kind === "good" ? CircleCheck : t.kind === "bad" ? CircleAlert : null;
  return (
    <m.div className="toast" role={t.kind === "bad" ? "alert" : "status"} style={{ zIndex: 9 - i }} initial={{ y: -90, opacity: 0, scale: 0.96 }} animate={{ y: wide ? i * 70 : i * 9, scale: wide ? 1 : 1 - i * 0.05, opacity: i > 2 ? 0 : 1 }} exit={{ y: -90, opacity: 0, transition: { duration: 0.2, ease: T.exit.ease } }} transition={T.glide}
      drag="y" dragConstraints={{ top: 0, bottom: 0 }} dragElastic={{ top: 0.9, bottom: 0.12 }} dragSnapToOrigin onDragStart={() => setHeld(true)} onDragEnd={(_, d) => { setHeld(false); if (d.offset.y < -28 || d.velocity.y < -220) close(); }}>
      {t.kind === "busy" ? <i className="spin" /> : ico && <Icon of={ico} size={24} tone={t.kind === "good" ? "good" : "live"} />}
      <div className="txt"><b>{t.title}</b>{t.body && <span>{t.body}</span>}</div>
      {t.action ? <button type="button" className="btn" data-size="sm" data-variant="inverse" onClick={() => { t.action!.run(); close(); }}>{t.action.label}</button> : <button type="button" className="btn" data-variant="ghost" data-size="sm" data-icon-only aria-label="Dismiss" onClick={close}><Icon of={Close} size={20} /></button>}
    </m.div>
  );
}
