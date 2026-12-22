import { useEffect, useRef, useState, type ReactNode } from "react";
import { AnimatePresence } from "motion/react";
import * as m from "motion/react-m";
import { ArrowDown, ArrowUp, Check, Clock, FileText, Plus } from "runeicons-react";
import { Icon, type Glyph } from "./icons";
import { Avatar } from "./display";
import { Close } from "./glyphs";
import { T, cx, haptic } from "./motion";

export type Msg = { id: string; from: string; name?: string; text?: ReactNode; at?: string; state?: "sending" | "sent" | "seen" | "failed"; body?: ReactNode; reaction?: string };
/** Corners tell you who is speaking and whether they have finished. */
export const Bubble = ({ mine, first = true, last = true, children }: { mine?: boolean; first?: boolean; last?: boolean; children: ReactNode }) => <div className="bubble" data-mine={mine || undefined} data-first={first || undefined} data-last={last || undefined}>{children}</div>;
export const Marker = ({ children }: { children: ReactNode }) => <p className="marker" role="separator">{children}</p>;
export const Typing = ({ name }: { name: string }) => <div className="bubble typing" role="status" aria-label={`${name} is typing`}>{[0, 1, 2].map((i) => <m.i key={i} animate={{ y: [0, -4, 0], opacity: [0.4, 1, 0.4] }} transition={{ duration: 0.9, repeat: Infinity, delay: i * 0.14, ease: "easeInOut" }} />)}</div>;
export const Attachment = ({ name, size, icon = FileText, onRemove, progress }: { name: string; size: string; icon?: Glyph; onRemove?: () => void; progress?: number }) => <div className="attach"><span className="tile"><Icon of={icon} size={20} /></span><span className="flex-1 min-w-0"><b className="font-medium block truncate">{name}</b><span className="text-label text-ink3 block">{progress !== undefined && progress < 1 ? `${Math.round(progress * 100)}% of ${size}` : size}</span></span>{onRemove && <button type="button" className="hit" aria-label={`Remove ${name}`} onClick={onRemove}><Icon of={Close} size={16} /></button>}</div>;
const STATE = { sending: "Sending", sent: "Sent", seen: "Seen", failed: "Not sent. Tap to retry" };

/** Keeps to the newest message unless you have scrolled up to read. */
export function MessageList({ me, items, typing, height }: { me: string; items: Msg[]; typing?: { id: string; name: string }; height?: number | string }) {
  const ref = useRef<HTMLDivElement>(null); const [away, setAway] = useState(false); const stick = useRef(true);
  const down = (smooth = true) => ref.current?.scrollTo({ top: 1e6, behavior: smooth ? "smooth" : "auto" });
  useEffect(() => { down(false); }, []); useEffect(() => { if (stick.current || items.at(-1)?.from === me) down(); }, [items.length, typing]);
  return (
    <div className="relative min-h-0 flex-1" style={{ height }}><div ref={ref} className="msgs" role="log" aria-label="Conversation" tabIndex={0} onScroll={() => { const e = ref.current!; stick.current = e.scrollHeight - e.scrollTop - e.clientHeight < 60; setAway(!stick.current); }}>
      {items.map((x, i) => { const mine = x.from === me, first = items[i - 1]?.from !== x.from || !!x.at, last = items[i + 1]?.from !== x.from || !!items[i + 1]?.at; return (
        <div key={x.id}>{x.at && <Marker>{x.at}</Marker>}
          <m.div className={cx("msg", mine && "mine")} style={{ marginTop: first && !x.at ? 12 : 2, originX: mine ? 1 : 0, originY: 1 }} initial={i >= items.length - 1 && i > 0 ? { opacity: 0, y: 16, scale: 0.94 } : false} animate={{ opacity: 1, y: 0, scale: 1 }} transition={T.pop}>
            {!mine && <span style={{ width: 28 }}>{last && <Avatar id={x.from} name={x.name} size={28} />}</span>}<div className="grid gap-1" style={{ justifyItems: mine ? "end" : "start", maxWidth: "78%" }}>{!mine && first && x.name && <span className="text-label text-ink3 pl-3">{x.name}</span>}{x.text && <Bubble {...{ mine, first, last }}>{x.text}</Bubble>}{x.body}</div></m.div>
          {mine && last && x.state && <p className="text-label text-ink3 flex items-center justify-end gap-1 pt-1" style={{ color: x.state === "failed" ? "var(--live)" : undefined }}><Icon of={x.state === "sending" ? Clock : Check} size={12} />{STATE[x.state]}</p>}
        </div>); })}
      <AnimatePresence>{typing && <m.div className="msg" style={{ marginTop: 12, originX: 0, originY: 1 }} initial={{ opacity: 0, scale: 0.9 }} animate={{ opacity: 1, scale: 1 }} exit={{ opacity: 0, transition: { duration: 0.1 } }} transition={T.pop}><Avatar id={typing.id} size={28} /><Typing name={typing.name} /></m.div>}</AnimatePresence>
    </div><AnimatePresence>{away && <m.button type="button" className="round absolute" style={{ right: 16, bottom: 12, width: 40, height: 40, background: "var(--s3)" }} aria-label="Newest message" onClick={() => down()} initial={{ opacity: 0, scale: 0.9 }} animate={{ opacity: 1, scale: 1 }} exit={{ opacity: 0, scale: 0.95 }} transition={T.pop}><Icon of={ArrowDown} size={20} /></m.button>}</AnimatePresence></div>
  );
}
/** Send appears where your thumb already is, and only when there is something to send. */
export function MessageBar({ onSend, placeholder = "Message", onAttach, files, end }: { onSend: (t: string) => void; placeholder?: string; onAttach?: () => void; files?: ReactNode; end?: ReactNode }) {
  const [v, setV] = useState(""); const ok = v.trim().length > 0; const go = () => { if (!ok) return; haptic(8); onSend(v.trim()); setV(""); };
  return <div className="msgbar">{files && <div className="flex gap-2 overflow-x-auto pb-2">{files}</div>}<div className="in">{onAttach && <button type="button" className="hit" aria-label="Attach" onClick={onAttach}><Icon of={Plus} size={24} /></button>}<textarea rows={1} value={v} placeholder={placeholder} aria-label={placeholder} onChange={(e) => setV(e.target.value)} onKeyDown={(e) => { if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) { e.preventDefault(); go(); } }} /><AnimatePresence mode="popLayout" initial={false}>{ok ? <m.button key="s" type="button" className="send" aria-label="Send" onClick={go} initial={{ opacity: 0, scale: 0.7 }} animate={{ opacity: 1, scale: 1 }} exit={{ opacity: 0, scale: 0.8, transition: { duration: 0.1 } }} whileTap={{ scale: 0.92 }} transition={T.pop}><Icon of={ArrowUp} size={20} /></m.button> : end && <m.span key="e" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}>{end}</m.span>}</AnimatePresence></div></div>;
}
