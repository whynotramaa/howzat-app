import { useId, useEffect, useRef, useState, type CSSProperties, type ReactNode } from "react";
import { AnimatePresence, useMotionTemplate, useMotionValue } from "motion/react";
import * as m from "motion/react-m";
import { ArrowUp, Check } from "runeicons-react";
import { Icon, type Tone } from "../ui/icons";
import { Avatar, Badge, Figure, Roll } from "../ui/display";
import { LivePill } from "../ui/status";
import { Reel } from "../ui/art";
import { T, haptic, spring } from "../ui/motion";

export type Team = { id: string; name: string; short: string; color: string };
/** Validated for colour-blind separation in this order. Team names always travel with the colour. */
export const TEAM_COLORS = ["#3987e5", "#d95926", "#199e70", "#c98500", "#d55181", "#008300", "#9085e9", "#e66767"];
const hash = (s: string) => [...s].reduce((a, c) => Math.imul(a ^ c.charCodeAt(0), 16777619) >>> 0, 2166136261);
/** Six heraldic divisions picked from the team ID. Guest teams get a crest without uploading one. */
export function Crest({ team, size = 48 }: { team: Team; size?: number }) {
  const k = hash(team.id) % 6, id = useId(); const light = `color-mix(in oklab, ${team.color}, white 72%)`;
  const p = [<path key="a" d="M24 0h24v56H24z" />, <path key="b" d="M0 20h48v13H0z" />, <path key="c" d="M0 44L48 6v15L0 59z" />, <path key="d" d="M24 24L48 44v14L24 38 0 58V44z" />, <path key="e" d="M10 0h8v56h-8zM30 0h8v56h-8z" />, <path key="f" d="M24 10l13 16-13 16-13-16z" />][k];
  return <svg width={size} height={size * 1.12} viewBox="0 0 48 54" role="img" aria-label={team.name} style={{ flex: "none" }}><clipPath id={id}><path d="M24 1.5L45 7v19c0 13-8.500 21.500-21 26.500C11.500 47.500 3 39 3 26V7z" /></clipPath><g clipPath={`url(#${id})`}><rect width="48" height="56" fill={team.color} /><g fill={light}>{p}</g></g></svg>;
}

export type Mark = { id: string; k: "dot" | "run" | "four" | "six" | "wicket" | "extra"; text: string; name: string };
/** The event log, drawn the way a scorebook draws it. Tap a mark to correct it. */
export function Strip({ marks, slots = 6, onMark, label }: { marks: Mark[]; slots?: number; onMark?: (m: Mark) => void; label: string }) {
  const legal = marks.filter((x) => x.k !== "extra").length; const first = useRef(new Set(marks.map((x) => x.id)));
  return <div className="strip" role="group" aria-label={label} style={{ overflowX: "auto", scrollbarWidth: "none" }}><AnimatePresence initial={false} mode="popLayout">{marks.map((x) => <m.button type="button" layout="position" key={x.id} className="mark" data-k={x.k} aria-label={x.name} disabled={!onMark} onClick={() => onMark?.(x)} initial={first.current.has(x.id) ? false : { opacity: 0, y: -18, scale: 0.7 }} animate={{ opacity: 1, y: 0, scale: 1 }} exit={{ opacity: 0, scale: 0.8, y: -8, transition: T.exit }} transition={T.pop}>{x.k === "dot" ? null : x.text}</m.button>)}</AnimatePresence>{Array.from({ length: Math.max(0, slots - legal) }, (_, i) => <span key={`s${i}`} className="mark" data-k={i === 0 ? "next" : undefined} style={i ? { background: "transparent", border: "1px solid var(--line)" } : undefined} aria-hidden />)}</div>;
}

export function MatchTicket({ a, b, title, when, time, aSub, bSub, live, children, onOpen }: { a: Team; b: Team; title: string; when: string; time?: string; aSub: ReactNode; bSub: ReactNode; live?: boolean; children?: ReactNode; onOpen?: () => void }) {
  const side = (t: Team, s: ReactNode) => <div className="grid justify-items-center content-start gap-0.5 min-w-0" style={{ width: 72 }}><Crest team={t} size={48} /><b className="font-head font-semibold text-heading pt-2">{t.short}</b><span className="text-ink2 num">{s}</span></div>;
  const ref = useRef<HTMLDivElement>(null), top = useRef<HTMLDivElement>(null); const [cut, setCut] = useState("58%");
  useEffect(() => { const ro = new ResizeObserver(() => setCut(`${top.current!.offsetHeight}px`)); ro.observe(top.current!); return () => ro.disconnect(); }, []);
  return (
    <m.div className="ticket" data-whole={!children || undefined} ref={ref} style={{ "--a": a.color, "--b": b.color, "--cut": cut } as CSSProperties} whileTap={onOpen ? { scale: 0.985 } : undefined} transition={T.press} onClick={onOpen}>
      <div className="shape" /><div className="perf"><div className="rule" data-dash /></div>
      <div className="relative flex justify-between px-4 pt-6 pb-6" ref={top}>{side(a, aSub)}<div className="grid content-center justify-items-center gap-1 text-center min-w-0 flex-1">{live && <LivePill />}<span className="font-medium">{title}</span><span className="text-ink2">{when}</span>{time && <span className="font-medium num">{time}</span>}</div>{side(b, bSub)}</div>
      {children && <div className="relative px-5 pt-5 pb-5">{children}</div>}
    </m.div>
  );
}

export type CardStat = { label: string; value: string; was?: string };
/** Tilts a few degrees towards the finger. Decorative, so it runs on a loose spring and never carries information. */
export function PlayerCard({ id, name, role, academy, stats, unlock, glow }: { id: string; name: string; role: string; academy?: string; stats: CardStat[]; unlock?: { have: number; need: number }; glow?: ReactNode }) {
  const rx = useMotionValue(0), ry = useMotionValue(0), gx = useMotionValue(0), gy = useMotionValue(-120); const shine = useMotionTemplate`translate3d(${gx}px, ${gy}px, 0)`;
  const tilt = (e: React.PointerEvent) => { const r = e.currentTarget.getBoundingClientRect(), x = (e.clientX - r.x) / r.width - 0.5, y = (e.clientY - r.y) / r.height - 0.5; spring(ry, x * 12, T.loose); spring(rx, -y * 9, T.loose); gx.set(x * r.width); gy.set(y * r.height); };
  const rest = () => { spring(rx, 0, T.loose); spring(ry, 0, T.loose); spring(gx, 0, T.loose); spring(gy, -120, T.loose); };
  return (
    <div style={{ perspective: 900 }}><m.article className="player" style={{ rotateX: rx, rotateY: ry }} onPointerMove={tilt} onPointerLeave={rest} onPointerUp={(e) => e.pointerType !== "mouse" && rest()} onPointerCancel={rest} aria-label={`${name}, ${role}`}>
      {glow}<m.div className="shine" style={{ transform: shine }} aria-hidden />
      <div className="relative p-5 pt-6"><div className="flex items-end justify-between"><Avatar id={id} size={104} square bg="#ffc629" /><div className="text-right">{academy && <p className="text-ink2">{academy}</p>}</div></div>
        <h3 className="text-title pt-4">{name}</h3><p className="text-ink2">{role}</p>
        {unlock ? <div className="pt-6"><p className="font-medium pb-3">{unlock.need - unlock.have} more {unlock.need - unlock.have === 1 ? "match" : "matches"} to unlock your card</p><div className="meter" style={{ height: 14 }}>{Array.from({ length: unlock.need }, (_, i) => <i key={i} style={{ background: i < unlock.have ? "var(--accent)" : undefined }} />)}</div></div> : <dl className="grid grid-cols-4 gap-2 pt-6">{stats.map((s) => <div key={s.label}><dd className="font-head font-semibold text-heading"><Roll value={s.value} /></dd><dt className="text-label text-ink2">{s.label}</dt><div className="text-label num" style={{ height: 18, color: "var(--good)" }}>{s.was && s.was !== s.value ? <span className="inline-flex items-center gap-0.5 whitespace-nowrap"><Icon of={ArrowUp} size={12} />{s.was}</span> : null}</div></div>)}</dl>}
      </div></m.article></div>
  );
}

export type Ranked = { id: string; name: string; value: string; note?: string };
/** Blocks rise in the order 3, 2, 1. People step on once there is something to stand on. */
export function Podium({ top, width = 350, replay = 0 }: { top: [Ranked, Ranked, Ranked]; width?: number; replay?: number }) {
  const spot = [{ p: top[1], x: 19.500, y: 35, d: 0.42, s: 58 }, { p: top[0], x: 50, y: 14.500, d: 0.58, s: 72 }, { p: top[2], x: 80.500, y: 45, d: 0.3, s: 52 }]; const h = width / (388 / 273);
  return (
    <div className="relative mx-auto" style={{ width, height: h + 84 }}><div className="absolute left-0 right-0 bottom-0 grid justify-items-center"><Reel key={replay} name="podium" size={width} seconds={0.72} /></div>
      {spot.map((q, i) => <m.div key={`${q.p.id}${replay}`} className="absolute grid justify-items-center" initial={{ opacity: 0, y: -22, scale: 0.9 }} whileInView={{ opacity: 1, y: 0, scale: 1 }} viewport={{ once: true }} transition={{ ...T.pop, delay: q.d }} style={{ left: `${q.x}%`, bottom: `${(1 - q.y / 100) * h}px`, translateX: "-50%", width: 112 }}><Avatar id={q.p.id} size={q.s} /><b className="font-medium pt-1 truncate max-w-full">{q.p.name}</b><span className="num text-ink2" style={{ color: i === 1 ? "var(--accent-text)" : undefined }}>{q.p.value}</span></m.div>)}
    </div>
  );
}
export const LeaderRow = ({ rank, p, you, end }: { rank: number; p: Ranked; you?: boolean; end?: ReactNode }) => <m.div layout="position" className="flex items-center gap-3" style={{ minHeight: 68, padding: "0 16px", ...(you && { borderRadius: 20 }), ...(you && { background: "color-mix(in oklab, var(--accent) 10%, transparent)" }) }}><span className={`num font-semibold ${you ? "text-ink2" : "text-ink3"}`} style={{ width: 24 }}>{rank}</span><Avatar id={p.id} size={44} square /><span className="flex-1 min-w-0 grid gap-0.5"><b className="font-medium block truncate">{p.name}{you && <span className="text-accent-text"> (you)</span>}</b>{p.note && <span className={`${you ? "text-ink2" : "text-ink3"} block truncate`}>{p.note}</span>}</span>{end ?? <span className="num font-semibold text-heading">{p.value}</span>}</m.div>;

export type Direction = "needs_work" | "improving" | "good";
export const DIRECTION: Record<Direction, { label: string; tone: Tone }> = { needs_work: { label: "Needs work", tone: "warn" }, improving: { label: "Improving", tone: "good" }, good: { label: "Good", tone: "good" } };
export const SkillTag = ({ skill, dir }: { skill: string; dir: Direction }) => <span className="inline-flex items-center gap-2"><b className="font-semibold">{skill}</b><Badge tone={DIRECTION[dir].tone} icon={dir === "needs_work" ? undefined : dir === "improving" ? ArrowUp : Check}>{DIRECTION[dir].label}</Badge></span>;

export type Tie = { id: string; a: string; b: string; as?: string; bs?: string; win?: "a" | "b" };
export const Bracket = ({ rounds }: { rounds: { name: string; ties: Tie[] }[] }) => <div className="overflow-x-auto" style={{ scrollbarWidth: "none" }} tabIndex={0} role="region" aria-label="Knockout bracket"><div className="bracket pb-3" style={{ gridAutoColumns: "minmax(158px, 1fr)" }}>{rounds.map((r) => <span key={r.name} className="text-ink3 font-medium">{r.name}</span>)}</div><div className="bracket" style={{ gridAutoColumns: "minmax(158px, 1fr)", height: rounds[0]!.ties.length * 104 }}>{rounds.map((r, ri) => <div key={r.name} className="rnd" style={{ "--arm": `calc(${((rounds[0]!.ties.length * 104) / r.ties.length / 2).toFixed(0)}px + ${ri ? 0 : 0}px)` } as CSSProperties}>{r.ties.map((t) => <div key={t.id} className="tie"><p data-win={t.win === "a" || undefined}>{t.a}<span className="num">{t.as}</span></p><p data-win={t.win === "b" || undefined}>{t.b}<span className="num">{t.bs}</span></p></div>)}</div>)}</div></div>;

export type Pos = { id: string; name: string; x: number; y: number };
/** Tap one, tap another, they trade places. Works with a wet thumb where dragging does not. */
export function Formation({ players, onChange, field = "football" }: { players: Pos[]; onChange: (p: Pos[]) => void; field?: "football" | "cricket" }) {
  const [sel, setSel] = useState<string | null>(null);
  const tap = (id: string) => { haptic(6); if (!sel) return setSel(id); if (sel !== id) { const a = players.find((p) => p.id === sel)!, b = players.find((p) => p.id === id)!; onChange(players.map((p) => (p.id === a.id ? { ...p, x: b.x, y: b.y } : p.id === b.id ? { ...p, x: a.x, y: a.y } : p))); } setSel(null); };
  return (
    <div className="pitch" role="group" aria-label="Line-up. Tap two players to swap them"><svg viewBox="0 0 100 120" fill="none" stroke="var(--ink)" strokeOpacity="0.2" strokeWidth="0.500" aria-hidden>{field === "football" ? <><path d="M5 5H95V115H5ZM5 60H95M28 5V20H72V5M28 115V100H72V115" /><circle cx="50" cy="60" r="12" /></> : <><ellipse cx="50" cy="60" rx="45" ry="55" /><ellipse cx="50" cy="60" rx="24" ry="31" /><rect x="46" y="48" width="8" height="24" /></>}</svg>
      {players.map((p) => <m.button key={p.id} type="button" className="pos" data-sel={sel === p.id || undefined} aria-pressed={sel === p.id} style={{ transition: "none" }} initial={false} animate={{ left: `${p.x}%`, top: `${p.y}%`, scale: sel === p.id ? 1.08 : 1 }} transition={T.glide} onClick={() => tap(p.id)}><Avatar id={p.id} size={44} /><span>{p.name}</span></m.button>)}</div>
  );
}

export function LotCard({ p, role, price, leader, currency = "₹" }: { p: { id: string; name: string }; role: string; price: number; leader?: Team; currency?: string }) {
  return (
    <div className="grid justify-items-center text-center gap-1"><AnimatePresence mode="popLayout" initial={false}><m.div key={p.id} className="grid justify-items-center gap-1" initial={{ opacity: 0, x: 60 }} animate={{ opacity: 1, x: 0 }} exit={{ opacity: 0, x: -60, transition: T.exit }} transition={T.glide}><Avatar id={p.id} size={112} square /><h3 className="text-heading pt-2">{p.name}</h3><p className="text-ink2">{role}</p></m.div></AnimatePresence>
      <div className="pt-4"><Figure pre={currency} value={price.toLocaleString("en-IN")} roll /></div>
      <div style={{ height: 34 }} className="pt-1"><AnimatePresence mode="popLayout" initial={false}><m.span key={leader?.id ?? "none"} className="inline-flex items-center gap-2 font-medium" initial={{ opacity: 0, y: 10 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -10, transition: T.exit }} transition={T.glide}>{leader ? <><Crest team={leader} size={20} />{leader.name} lead</> : <span className="text-ink2">Base price. No bids yet</span>}</m.span></AnimatePresence></div></div>
  );
}
/** A team that cannot legally bid is shown as unable, with the reason, before anyone taps it. */
export const BidButton = ({ team, purse, start, leading, blocked, onBid }: { team: Team; purse: number; start: number; leading?: boolean; blocked?: string; onBid: () => void }) => <m.button type="button" className="card" disabled={!!blocked || leading} whileTap={{ scale: 0.97 }} transition={T.press} onClick={() => { haptic(8); onBid(); }} style={{ padding: 12, borderRadius: 22, textAlign: "left", borderColor: leading ? "var(--accent-text)" : undefined, opacity: blocked ? 0.5 : 1 }}><span className="flex items-center gap-3"><Crest team={team} size={26} /><b className="font-semibold truncate">{team.name}</b></span><span className="block pt-3 num text-ink2">{blocked ?? (leading ? "Leading" : `₹${(purse / 1000).toFixed(0)}k left`)}</span><span className="prog block mt-2" style={{ height: 5 }}><i style={{ background: team.color, transform: `scaleX(${purse / start})` }} /></span></m.button>;

export const TierBadge = ({ name, tier, note, size = 88 }: { name: string; tier: ReactNode; note: string; size?: number }) => <div className="grid justify-items-center text-center gap-0.5" style={{ width: size + 24 }}>{tier}<b className="font-medium pt-2">{name}</b><span className="text-label text-ink3">{note}</span></div>;
