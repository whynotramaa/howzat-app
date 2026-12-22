import { Fragment, useEffect, useId, useMemo, useRef, useState, type CSSProperties, type ReactNode } from "react";
import { AnimatePresence, useMotionValue } from "motion/react";
import * as m from "motion/react-m";
import { createAvatarDataUri } from "inkfolk";
import { ArrowDown, ArrowUp, ChevronDown, ChevronRight, CircleAlert, CircleCheck, Info, TriangleAlert } from "runeicons-react";
import { Icon, type Glyph, type Tone } from "./icons";
import { T, clamp, cx, startDrag, useWidth } from "./motion";

export const Card = ({ children, className, style }: { children: ReactNode; className?: string; style?: CSSProperties }) => <div className={cx("card", className)} style={style}>{children}</div>;
export const Badge = ({ children, tone = "neutral", icon, outline }: { children: ReactNode; tone?: Tone; icon?: Glyph; outline?: boolean }) => <span className="badge" data-tone={tone} data-outline={outline || undefined}>{icon && <Icon of={icon} size={16} />}{children}</span>;

type Traits = Record<string, string>;
/** Rendered on the device from the person's ID. Never initials, never a network call. */
export function Avatar({ id, name = "", size = 44, look = "folk", square, traits, bg }: { id: string; name?: string; size?: number; look?: "folk" | "ink"; square?: boolean; traits?: Traits; bg?: string }) {
  const src = useMemo(() => createAvatarDataUri({ seed: id, style: look, size: 128, motion: false, shape: "square", ...(traits && { traits }), ...(bg && { background: bg }) } as never), [id, look, traits, bg]);
  return <img className="avatar" data-shape={square ? "square" : undefined} src={src} alt={name} width={size} height={size} style={{ width: size, height: size }} draggable={false} />;
}
export const AvatarStack = ({ people, max = 4, size = 32, bg }: { people: { id: string; name: string }[]; max?: number; size?: number; bg?: string }) => <span className="stack" style={{ "--stack-bg": bg } as CSSProperties} role="img" aria-label={`${people.length} people: ${people.slice(0, 3).map((p) => p.name).join(", ")}`}>{people.slice(0, max).map((p) => <Avatar key={p.id} id={p.id} size={size} />)}{people.length > max && <span className="more" style={{ width: size, height: size }}>+{people.length - max}</span>}</span>;

export const Items = ({ children, inset = 0 }: { children: ReactNode; inset?: number }) => <div className="items" style={{ "--inset": `${inset}px` } as CSSProperties}>{children}</div>;
export function Item({ lead, title, sub, end, onClick, chevron }: { lead?: ReactNode; title: ReactNode; sub?: ReactNode; end?: ReactNode; onClick?: () => void; chevron?: boolean }) {
  const body = <>{lead}<span className="t"><b>{title}</b>{sub && <span>{sub}</span>}</span>{end}{chevron && <Icon of={ChevronRight} size={20} className="text-ink3" />}</>;
  return onClick ? <button type="button" className="item" onClick={onClick}>{body}</button> : <div className="item">{body}</div>;
}
export const Separator = ({ dash, vertical }: { dash?: boolean; vertical?: boolean }) => <div role="separator" className="rule" data-dash={dash || undefined} data-v={vertical || undefined} />;

export function Collapsible({ open, children }: { open: boolean; children: ReactNode }) {
  return <AnimatePresence initial={false}>{open && <m.div className="fold" initial={{ height: 0, opacity: 0 }} animate={{ height: "auto", opacity: 1 }} exit={{ height: 0, opacity: 0, transition: { duration: 0.18, ease: T.exit.ease } }} transition={T.enter}>{children}</m.div>}</AnimatePresence>;
}
export function Accordion({ items }: { items: { title: string; body: ReactNode }[] }) {
  const [open, setOpen] = useState(-1); const id = useId();
  return <div>{items.map((it, i) => <div key={it.title} className="acc"><button type="button" aria-expanded={open === i} aria-controls={`${id}${i}`} onClick={() => setOpen(open === i ? -1 : i)}>{it.title}<Icon of={ChevronDown} size={20} /></button><div id={`${id}${i}`}><Collapsible open={open === i}><div className="text-ink2 pb-5">{it.body}</div></Collapsible></div></div>)}</div>;
}

export type Column<R> = { key: string; label: string; get: (r: R) => ReactNode; sort?: (r: R) => number | string; abbr?: string };
export function DataTable<R extends { id: string }>({ rows, cols, initial, caption }: { rows: R[]; cols: Column<R>[]; initial?: { key: string; desc: boolean }; caption: string }) {
  const [s, setS] = useState(initial); const col = cols.find((c) => c.key === s?.key);
  const list = useMemo(() => (col?.sort ? [...rows].sort((a, b) => { const x = col.sort!(a), y = col.sort!(b); return (x < y ? -1 : x > y ? 1 : 0) * (s!.desc ? -1 : 1); }) : rows), [rows, s]);
  return (
    <table className="tbl"><caption className="sr">{caption}</caption><thead><tr>{cols.map((c) => <th key={c.key} scope="col" aria-sort={s?.key === c.key ? (s.desc ? "descending" : "ascending") : undefined}>{c.sort ? <button type="button" onClick={() => setS({ key: c.key, desc: s?.key === c.key ? !s.desc : true })}><abbr title={c.abbr ?? c.label} style={{ textDecoration: "none" }}>{c.label}</abbr>{s?.key === c.key && <Icon of={s.desc ? ArrowDown : ArrowUp} size={12} />}</button> : c.label}</th>)}</tr></thead>
      <tbody>{list.map((r) => <m.tr key={r.id} layout="position" transition={T.glide}>{cols.map((c) => <td key={c.key}>{c.get(r)}</td>)}</m.tr>)}</tbody></table>
  );
}

export function Carousel({ children, label }: { children: ReactNode[]; label: string }) {
  const ref = useRef<HTMLDivElement>(null); const [i, setI] = useState(0);
  return <div className="grid gap-4" role="region" aria-label={label}><div className="carousel" ref={ref} tabIndex={0} onScroll={() => { const e = ref.current!, k = [...e.children] as HTMLElement[]; const n = e.scrollLeft + e.clientWidth >= e.scrollWidth - 4 ? k.length - 1 : k.findIndex((c) => c.offsetLeft + c.offsetWidth / 2 > e.scrollLeft + e.offsetLeft); if (n !== i && n >= 0) setI(n); }}>{children}</div><div className="dots" aria-hidden>{children.map((_, n) => <i key={n} data-on={n === i || undefined} />)}</div></div>;
}
export const AspectRatio = ({ ratio, children }: { ratio: number; children: ReactNode }) => <div style={{ aspectRatio: ratio, position: "relative", overflow: "hidden", borderRadius: "var(--r-card)" }}>{children}</div>;
/** The fade says "there is more". It goes away at the end, because then there is not. */
export function ScrollFade({ children, height, size = 80, className }: { children: ReactNode; height?: number | string; size?: number; className?: string }) {
  const ref = useRef<HTMLDivElement>(null); const [end, setEnd] = useState(false); const fit = () => { const e = ref.current!; setEnd(e.scrollTop + e.clientHeight >= e.scrollHeight - 6); };
  useEffect(() => { const ro = new ResizeObserver(fit); ro.observe(ref.current!); [...ref.current!.children].forEach((c) => ro.observe(c)); return () => ro.disconnect(); }, []);
  return <div ref={ref} className={cx("scroll-y", !end && "fade-b", className)} style={{ height, "--fade": `${size}px` } as CSSProperties} onScroll={fit}>{children}</div>;
}
export const Skeleton = ({ w = "100%", h = 16, r }: { w?: number | string; h?: number | string; r?: number }) => <span className="skel block" aria-hidden style={{ width: w, height: h, borderRadius: r }} />;
export const Spinner = ({ label = "Loading" }: { label?: string }) => <span role="status" aria-label={label}><i className="spin" /></span>;
export const Progress = ({ value, tone, label }: { value: number; tone?: Tone; label: string }) => <div className="prog" data-tone={tone} role="progressbar" aria-label={label} aria-valuenow={Math.round(value * 100)} aria-valuemin={0} aria-valuemax={100}><i style={{ transform: `scaleX(${clamp(value, 0, 1)})` }} /></div>;

const ALERT = { accent: Info, neutral: Info, good: CircleCheck, warn: TriangleAlert, live: CircleAlert };
export const Alert = ({ tone = "neutral", title, children, action }: { tone?: Tone; title: string; children?: ReactNode; action?: ReactNode }) => <div className="alert" data-tone={tone} role={tone === "live" ? "alert" : "status"}><Icon of={ALERT[tone]} size={24} /><div className="flex-1 min-w-0"><b>{title}</b>{children && <p>{children}</p>}{action && <div className="pt-3">{action}</div>}</div></div>;
export const Empty = ({ art, title, children, action }: { art?: ReactNode; title: string; children: ReactNode; action?: ReactNode }) => <div className="grid justify-items-center text-center gap-1 py-8 px-6">{art}<h3 className="text-heading pt-3">{title}</h3><p className="text-ink2" style={{ maxWidth: 300 }}>{children}</p>{action && <div className="pt-5">{action}</div>}</div>;

/** Each digit is a reel. Only the reels that change will turn. */
export function Roll({ value, className }: { value: number | string; className?: string }) {
  const s = String(value); return <span className={cx("roll num", className)} role="text" aria-label={s}>{[...s].map((c, i) => (/\d/.test(c) ? <span key={s.length - i} className="d" aria-hidden><b>0</b><m.span initial={false} animate={{ y: `${-Number(c) * 10}%` }} transition={T.glide}>{"0123456789".split("").map((d) => <i key={d}>{d}</i>)}</m.span></span> : <span key={s.length - i} aria-hidden style={{ lineHeight: 1 }}>{c}</span>))}</span>;
}
/** The number is loud, its unit is quiet. */
export const Figure = ({ value, unit, pre, size = "display", roll, className }: { value: ReactNode; unit?: ReactNode; pre?: ReactNode; size?: "display" | "title" | "heading"; roll?: boolean; className?: string }) => <span className={cx("font-head font-semibold inline-flex items-baseline", size === "display" ? "text-display" : size === "title" ? "text-title" : "text-heading", className)} style={{ letterSpacing: 0, fontVariantNumeric: "tabular-nums", lineHeight: 1 }}>{pre && <span className="text-ink3">{pre}</span>}{roll && (typeof value === "string" || typeof value === "number") ? <Roll value={value} /> : value}{unit && <span className={cx("text-ink3 font-medium", size === "display" ? "text-title pl-1" : "text-body pl-1")} style={{ letterSpacing: "-0.01em" }}>{unit}</span>}</span>;
export const Stat = ({ label, value, unit, delta, good, children }: { label: string; value: ReactNode; unit?: string; delta?: string; good?: boolean; children?: ReactNode }) => <Card className="p-4 grid gap-3 content-between"><div className="flex justify-between items-center gap-2"><span className="text-ink2 font-medium">{label}</span>{delta && <Badge tone={good ? "good" : "warn"} icon={good ? ArrowUp : ArrowDown}>{delta}</Badge>}</div><Figure size="title" value={value} unit={unit} />{children}</Card>;

export function Resizable({ left, right, initial = 0.5 }: { left: ReactNode; right: ReactNode; initial?: number }) {
  const [ref, w] = useWidth<HTMLDivElement>(); const [f, setF] = useState(initial); const s = useRef(f); const mv = useMotionValue(0); void mv;
  return <div className="split" ref={ref}><div style={{ flexBasis: `calc(${f * 100}% - 8px)`, minWidth: 0 }}>{left}</div><div className="bar" role="separator" tabIndex={0} aria-label="Resize" aria-orientation="vertical" aria-valuenow={Math.round(f * 100)} onKeyDown={(e) => { const d = { ArrowLeft: -0.05, ArrowRight: 0.05 }[e.key]; if (d) setF(clamp(f + d, 0.25, 0.75)); }} onPointerDown={(e) => { s.current = f; startDrag(e, { move: (d) => setF(clamp(s.current + d.dx / w, 0.25, 0.75)), end: () => undefined }); }} /><div style={{ flex: 1, minWidth: 0 }}>{right}</div></div>;
}
export const Timeline = ({ items }: { items: { at: string; title: string; note?: string; tone?: Tone }[] }) => <ol className="grid" style={{ gridTemplateColumns: "auto auto 1fr", columnGap: 12 }}>{items.map((x, i) => <Fragment key={x.at}><li className="contents"><time className="num text-ink3 pt-0.5">{x.at}</time><span className="grid justify-items-center" style={{ gridTemplateRows: "24px 1fr" }}><i className="self-center" data-tone={x.tone ?? "neutral"} style={{ width: 10, height: 10, borderRadius: 9, background: "var(--tone-fill)" }} />{i < items.length - 1 && <i style={{ width: 1, background: "var(--line)" }} />}</span><span className="pb-5"><b className="font-medium block">{x.title}</b>{x.note && <span className="text-ink2 block">{x.note}</span>}</span></li></Fragment>)}</ol>;
/** Rows leave towards where they were sent and the rest close the gap. */
export const AnimateList = ({ children }: { children: ReactNode[] }) => <AnimatePresence initial={false} mode="popLayout">{children.map((c, i) => <m.div key={(c as { key?: string }).key ?? i} layout exit={{ opacity: 0, x: 80, transition: T.exit }} transition={T.glide}>{c}</m.div>)}</AnimatePresence>;
