import { useEffect, useRef, useState, type ReactNode, type RefObject } from "react";
import { useMotionValue, useSpring } from "motion/react";
import * as m from "motion/react-m";
import { Clock, Minus, Plus } from "runeicons-react";
import { Icon } from "../ui/icons";
import { Headphones } from "../ui/glyphs";
import { Cover } from "../ui/cover";
import { clamp, haptic } from "../ui/motion";
import { SaveButton } from "./social";

export type Story = { id: string; title: string; topic: string; source: string; at: string; mins?: number; stand?: string; hue?: number; src?: string; alt?: string; live?: boolean };
export const Meta = ({ s, bare }: { s: Story; bare?: boolean }) => <p className="meta">{!bare && <b>{s.source}</b>}<span>{s.at}</span>{s.mins && <span>{s.mins} min</span>}</p>;
/** One per screen. The headline is the biggest thing on it. */
export function LeadStory({ s, onOpen }: { s: Story; onOpen?: () => void }) {
  const [save, setSave] = useState(false);
  return <article className="grid gap-4"><button type="button" className="press grid gap-4 text-left" onClick={onOpen}><Cover seed={s.id} src={s.src} alt={s.alt} hue={s.hue} ratio={1.5} style={{ borderRadius: "var(--r-card)" }}>{s.live && <span className="absolute" style={{ left: 12, top: 12 }}><span className="badge solid-live"><i className="livedot" />Live</span></span>}</Cover><span className="grid gap-2"><span className="kicker">{s.topic}</span><h2 className="text-title">{s.title}</h2>{s.stand && <span className="text-ink2">{s.stand}</span>}</span></button><div className="flex items-center justify-between"><Meta s={s} /><SaveButton saved={save} onChange={setSave} label="Save story" /></div></article>;
}
export const StoryRow = ({ s, onOpen }: { s: Story; onOpen?: () => void }) => <button type="button" className="storyrow" onClick={onOpen}><span className="grid gap-2 flex-1 min-w-0 content-between"><span className="grid gap-1"><span className="kicker">{s.topic}</span><b>{s.title}</b></span><Meta s={s} /></span><Cover seed={s.id} src={s.src} alt={s.alt} hue={s.hue} ratio={1} style={{ width: 88, borderRadius: "var(--r-control)" }} /></button>;
export const Ranked10 = ({ items, onOpen }: { items: Story[]; onOpen?: (id: string) => void }) => <ol className="ranked">{items.map((s, i) => <li key={s.id}><button type="button" onClick={() => onOpen?.(s.id)}><span className="num text-title text-ink3">{i + 1}</span><span className="grid gap-1"><b>{s.title}</b><Meta s={s} /></span></button></li>)}</ol>;
export const Breaking = ({ children, onOpen }: { children: ReactNode; onOpen?: () => void }) => <button type="button" className="breaking" onClick={onOpen}><span className="flag">Breaking</span><span>{children}</span></button>;
/** Topics you follow come first and stay filled in. */
export function Topics({ all, value, onChange }: { all: string[]; value: string; onChange: (t: string) => void }) { return <div className="topics bleed" role="group" aria-label="Topics">{all.map((t) => <button key={t} type="button" aria-pressed={t === value} onClick={(e) => { haptic(4); onChange(t); const b = e.currentTarget, p = b.parentElement!; p.scrollTo({ left: b.offsetLeft - p.clientWidth / 2 + b.clientWidth / 2, behavior: "smooth" }); }}>{t}</button>)}</div>; }
/** Tied to your scroll, so it can only be right. */
export function ReadingBar({ of }: { of: RefObject<HTMLElement | null> }) { const p = useMotionValue(0), s = useSpring(p, { stiffness: 400, damping: 50, mass: 0.4 }); useEffect(() => { const e = of.current; if (!e) return; const f = () => p.set(clamp(e.scrollTop / Math.max(1, e.scrollHeight - e.clientHeight), 0, 1)); e.addEventListener("scroll", f, { passive: true }); return () => e.removeEventListener("scroll", f); }, []); return <div className="readbar" aria-hidden><m.i style={{ scaleX: s }} /></div>; }
/** Reading text is 18 on a 1.6 line, never wider than 66 characters. */
export const Article = ({ children, scale = 1 }: { children: ReactNode; scale?: number }) => <div className="prose" style={{ zoom: scale }}>{children}</div>;
export const PullQuote = ({ children, by }: { children: ReactNode; by: string }) => <figure className="pull"><blockquote>{children}</blockquote><figcaption>{by}</figcaption></figure>;
export const FactBox = ({ title, items }: { title: string; items: string[] }) => <aside className="facts"><h4 className="text-heading">{title}</h4><ul>{items.map((x) => <li key={x}>{x}</li>)}</ul></aside>;
export function TextSize({ value, onChange }: { value: number; onChange: (v: number) => void }) { const set = (d: number) => { haptic(5); onChange(clamp(+(value + d).toFixed(2), 0.9, 1.3)); }; return <div className="flex items-center gap-3"><button type="button" className="round" aria-label="Smaller text" disabled={value <= 0.9} onClick={() => set(-0.1)}><Icon of={Minus} size={20} /></button><span className="flex-1 text-center font-medium num" aria-live="polite">{Math.round(value * 100)}%</span><button type="button" className="round" aria-label="Larger text" disabled={value >= 1.3} onClick={() => set(0.1)}><Icon of={Plus} size={20} /></button></div>; }
export const ListenRow = ({ mins, onPlay }: { mins: number; onPlay?: () => void }) => <button type="button" className="listen press" onClick={onPlay}><span className="tile"><Icon of={Headphones} size={20} /></span><span className="flex-1 text-left font-medium">Listen to this story</span><span className="flex items-center gap-1 text-ink3 num"><Icon of={Clock} size={16} />{mins} min</span></button>;
export type Update = { id: string; at: string; title: string; body?: string; key?: boolean };
/** Newest at the top. A new entry pushes the others down once, then holds still. */
export const LiveBlog = ({ items }: { items: Update[] }) => { const n = useRef(items.length).current; return <ol className="liveblog">{items.map((u, i) => <m.li key={u.id} layout="position" initial={i < items.length - n ? { opacity: 0, y: -12 } : false} animate={{ opacity: 1, y: 0 }} data-key={u.key || undefined}><time className="num">{u.at}</time><div className="grid gap-1"><b>{u.title}</b>{u.body && <p className="text-ink2">{u.body}</p>}</div></m.li>)}</ol>; };
