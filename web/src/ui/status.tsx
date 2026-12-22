import { type ReactNode } from "react";
import { AnimatePresence } from "motion/react";
import * as m from "motion/react-m";
import { Check, CircleAlert, Clock, CloudUpload } from "runeicons-react";
import { Icon, type Tone } from "./icons";
import { Avatar } from "./display";
import { T, cx, haptic } from "./motion";

export const LivePill = ({ children = "Live" }: { children?: ReactNode }) => <span className="badge" data-tone="live"><i className="livedot" />{children}</span>;
/** The one line that tells a scorer whether the server has their work. */
export function SyncPill({ pending, problem }: { pending: number; problem?: boolean }) {
  const s = problem ? { t: "live" as Tone, i: CircleAlert, l: "Needs attention" } : pending ? { t: "warn" as Tone, i: CloudUpload, l: `${pending} not synced yet` } : { t: "neutral" as Tone, i: Check, l: "All saved" };
  return <span className="badge" data-tone={s.t} role="status"><AnimatePresence mode="popLayout" initial={false}><m.span key={s.l.replace(/\d+/, "")} className="inline-flex items-center gap-2" initial={{ opacity: 0, y: 6 }} animate={{ opacity: 1, y: 0 }} exit={{ opacity: 0, y: -6, transition: T.exit }} transition={T.enter}><Icon of={s.i} size={16} />{s.l}</m.span></AnimatePresence></span>;
}

export type Attend = "here" | "absent" | "late";
const NEXT: Record<Attend, Attend> = { here: "absent", absent: "late", late: "here" };
export function AttendanceGrid({ people, state, onChange }: { people: { id: string; name: string }[]; state: Record<string, Attend>; onChange: (s: Record<string, Attend>) => void }) {
  return <div className="grid grid-cols-4 gap-2" role="group" aria-label="Attendance">{people.map((p) => { const s = state[p.id] ?? "here"; return <button key={p.id} type="button" className="cell" data-s={s} aria-label={`${p.name}, ${s === "here" ? "present" : s}`} onClick={() => { haptic(s === "here" ? 10 : 5); onChange({ ...state, [p.id]: NEXT[s] }); }}><Avatar id={p.id} size={52} /><span className={cx("font-medium truncate max-w-full text-label", s === "absent" && "text-ink3")}>{p.name}</span><AnimatePresence initial={false}>{s !== "here" && <m.span key={s} className="absolute grid place-items-center" style={{ top: 6, right: 8, width: 24, height: 24, borderRadius: 99, background: s === "late" ? "var(--warn)" : "var(--ink)", color: s === "late" ? "#1f0d00" : "var(--canvas)" }} initial={{ scale: 0.6, opacity: 0 }} animate={{ scale: 1, opacity: 1 }} exit={{ scale: 0.8, opacity: 0, transition: { duration: 0.1 } }} transition={T.pop}>{s === "late" ? <Icon of={Clock} size={16} /> : <svg width="12" height="12" viewBox="0 0 12 12" aria-hidden><path d="M2 6h8" stroke="currentColor" strokeWidth="2.200" strokeLinecap="round" /></svg>}</m.span>}</AnimatePresence></button>; })}</div>;
}

