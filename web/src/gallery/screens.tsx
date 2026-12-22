import { useEffect, useRef, useState, type ReactNode } from "react";
import { AnimatePresence, useMotionValue } from "motion/react";
import * as m from "motion/react-m";
import { ArrowLeft, Calendar as CalI, CalendarDuotone, ChartBar, ChevronDown, Ellipsis } from "./rune";
import { Clock, ClockDuotone, House, HouseDuotone, Inbox, InboxDuotone, MapPinDuotone, Mic, MicDuotone, RotateCcw, Search, Users, UsersDuotone, ChartBarDuotone, ListFilter, Settings } from "./rune";
import * as U from "../all";
import { TODAY, ghost, over, people, teams, you } from "./data";

const { Icon } = U;
export function Phone({ children, theme, accent }: { children: ReactNode; theme?: "lights" | "day"; accent?: string }) {
  const zoom = Math.min(1, (window.innerWidth - 32) / 408);
  return <U.Host scope="frame" className="phone" theme={theme} accent={accent} style={{ zoom }}><U.Toaster><div className="absolute inset-0 flex flex-col"><StatusBar />{children}</div></U.Toaster></U.Host>;
}
const StatusBar = () => <div className="flex justify-between items-center shrink-0 relative" aria-hidden style={{ height: 54, padding: "14px 30px 0 38px", zIndex: 2 }}><b className="num font-semibold">9:41</b><span className="flex items-center gap-2"><svg width="18" height="12" viewBox="0 0 18 12" fill="currentColor"><rect y="8" width="3" height="4" rx="1" /><rect x="5" y="5.500" width="3" height="6.500" rx="1" /><rect x="10" y="3" width="3" height="9" rx="1" /><rect x="15" width="3" height="12" rx="1" opacity=".35" /></svg><svg width="26" height="13" viewBox="0 0 26 13" fill="none"><rect x=".5" y=".5" width="22" height="12" rx="4" stroke="currentColor" opacity=".4" /><rect x="2" y="2" width="16" height="9" rx="2.500" fill="currentColor" /><path d="M24 4.500v4c.9-.3 1.500-1.100 1.500-2s-.6-1.700-1.500-2z" fill="currentColor" opacity=".5" /></svg></span></div>; // lint-ok: copies the phone
export const HomeBar = () => <div className="grid place-items-center shrink-0" style={{ height: 22 }} aria-hidden><i style={{ width: 134, height: 5, borderRadius: 9, background: "var(--ink)" }} /></div>;

const PLAYER_TABS: U.NavTab[] = [{ id: "home", label: "Home", icon: House, active: HouseDuotone }, { id: "matches", label: "Matches", icon: CalI, active: CalendarDuotone }, { id: "progress", label: "Progress", icon: ChartBar, active: ChartBarDuotone }, { id: "inbox", label: "Inbox", icon: Inbox, active: InboxDuotone, dot: true }];
const COACH_TABS: U.NavTab[] = [{ id: "today", label: "Today", icon: House, active: HouseDuotone }, { id: "squad", label: "Squad", icon: Users, active: UsersDuotone }, { id: "matches", label: "Matches", icon: CalI, active: CalendarDuotone }, { id: "inbox", label: "Inbox", icon: Inbox, active: InboxDuotone }];

export function HomeScreen() {
  const [tab, setTab] = useState("home"); const [going, setGoing] = useState<"in" | "out">("in"); const [seen, setSeen] = useState(false); const toast = U.useToast();
  return (
    <>
      <U.ScrollFade className="flex-1 relative" size={70}><div className="px-5 pb-8 grid gap-8">
        <div className="flex items-center gap-3 pt-2"><U.Avatar id={people[0]!.id} size={48} /><div className="flex-1"><p className="text-ink2">Tuesday, 22 Dec</p><h2 className="text-heading">Evening, Aarav</h2></div><U.RoundButton icon={Search} label="Search" /></div>
        <div><p className="text-ink2 font-medium">Runs this season</p><div className="flex items-end justify-between pt-2"><U.Figure value="412" /><div className="text-right pb-1"><U.Badge tone="good" icon={U.Flame}>Best in 3 seasons</U.Badge></div></div>
          <div className="pt-6"><U.BarChart height={104} label="Runs in the last nine innings" data={[{ label: "8 Nov", value: 21 }, { label: "15", value: 8 }, { label: "22", value: 44 }, { label: "29", value: 17 }, { label: "2 Dec", value: 34 }, { label: "6", value: 12 }, { label: "9", value: 51, note: "not out" }, { label: "13", value: 8 }, { label: "19", value: 27 }]} format={(v) => `${v} runs`} /></div></div>
        <U.Card className="p-5"><div className="flex items-center gap-4"><U.Art name="stopwatch" size={58} /><div className="flex-1"><b className="font-semibold block">Net session</b><span className="text-ink2">Today, 5:30 pm. Ground 2</span></div></div><div className="pt-4"><U.Segmented label="Are you coming?" value={going} onChange={(v) => { setGoing(v); toast.show({ title: v === "in" ? "You're in" : "You're out", body: "Coach Leena can see this", kind: "good", ms: 2600 }); }} options={[{ value: "in", label: "I'm in" }, { value: "out", label: "I'm out" }]} /></div></U.Card>
        <U.Card className="p-5 grid gap-4"><div className="flex items-start justify-between"><U.SkillTag skill="Footwork" dir="improving" /><span className="text-ink3">Leena, Sun</span></div><U.NotePlayer id="n1" seconds={9} label="note on footwork" /><span className="flex items-center gap-1 text-ink2 font-medium" style={{ marginLeft: -10 }}><U.Checkbox round checked={seen} onChange={setSeen} label="Understood" />{seen ? "Understood" : "Mark as understood"}</span></U.Card>
      </div></U.ScrollFade>
      <U.BottomNav tabs={PLAYER_TABS} value={tab} onChange={setTab} /><HomeBar /></>
  );
}

type Sc = { runs: number; wk: number; balls: number; marks: U.Mark[]; s: [number, number]; n: [number, number]; onA: boolean; bw: number };
const START: Sc = { runs: 84, wk: 3, balls: 69, marks: over, s: [41, 30], n: [12, 9], onA: true, bw: 14 };
export function ScoringScreen() {
  const [h, setH] = useState<Sc[]>([START]); const s = h[h.length - 1]!; const [wk, setWk] = useState(false); const [more, setMore] = useState(false); const [pending, setPending] = useState(0); const [flash, setFlash] = useState(0); const toast = U.useToast(); const n = useRef(0);
  useEffect(() => { if (!pending) return; const t = setTimeout(() => setPending(0), 1300); return () => clearTimeout(t); }, [pending, s]);
  const push = (id: string) => {
    if (id === "W") return setWk(true); const ex = ["wd", "nb"].includes(id), by = ["b", "lb"].includes(id), r = ex || by ? 1 : Number(id); const id2 = `m${n.current++}`;
    const mk: U.Mark = ex || by ? { id: id2, k: ex ? "extra" : "run", text: ex ? id : `${id}1`, name: id } : id === "0" ? { id: id2, k: "dot", text: "", name: "Dot ball" } : { id: id2, k: id === "4" ? "four" : id === "6" ? "six" : "run", text: id, name: `${id} runs` }; add(s, mk, r, !ex, !ex && !by, false);
  };
  const add = (s: Sc, mk: U.Mark, r: number, legal: boolean, bat: boolean, out: boolean) => { const balls = s.balls + (legal ? 1 : 0), end = legal && balls % 6 === 0; const cur: [number, number] = [...(s.onA ? s.s : s.n)]; if (legal) cur[1]++; if (bat) cur[0] += r; const fresh: [number, number] = out ? [0, 0] : cur; const flip = (r % 2 === 1 && mk.k !== "extra") !== end; setPending((p) => p + 1); setH([...h, { runs: s.runs + r, wk: s.wk + (out ? 1 : 0), balls, marks: s.balls % 6 === 0 && s.marks.filter((x) => x.k !== "extra").length >= 6 ? [mk] : [...s.marks, mk], s: s.onA ? fresh : s.s, n: s.onA ? s.n : fresh, onA: flip ? !s.onA : s.onA, bw: s.bw + r }]); };
  const last = s.marks[s.marks.length - 1]; const ov = (b: number) => `${Math.floor(b / 6)}.${b % 6}`;
  const bat = (name: string, v: [number, number], on: boolean, id: string) => <div className="flex items-center gap-3" style={{ height: 44 }}><U.Avatar id={id} size={32} /><span className={on ? "font-semibold" : "text-ink2"}>{name}</span>{on && <i style={{ width: 7, height: 7, borderRadius: 9, background: "var(--accent)" }} aria-label="On strike" />}<span className="ml-auto num text-heading font-semibold" style={{ color: on ? undefined : "var(--ink2)" }}><U.Roll value={v[0]} /></span><span className="num text-ink3 text-right" style={{ width: 28 }}>{v[1]}</span></div>;
  return (
    <><div className="flex-1 flex flex-col px-5 relative min-h-0">
        <div className="flex items-center justify-between pt-1"><span className="flex items-center gap-3 font-semibold"><U.Crest team={teams.tigers} size={24} />Tigers</span><U.SyncPill pending={pending} /></div>
        <div className="flex items-end justify-between pt-6"><span className="font-head font-semibold text-display flex items-baseline" style={{ letterSpacing: 0, fontVariantNumeric: "tabular-nums", lineHeight: 1 }}><U.Roll value={s.runs} /><span className="text-ink3 font-medium px-0.5">/</span><U.Roll value={s.wk} /></span><div className="text-right"><p className="num text-heading font-semibold"><U.Roll value={ov(s.balls)} /><span className="text-ink3 font-medium"> of 20</span></p><p className="text-ink2">Need <b className="num font-semibold text-ink">{146 - s.runs}</b> from <b className="num font-semibold text-ink">{120 - s.balls}</b></p></div></div>
        <div className="pt-6"><U.Strip marks={s.marks} label="This over" onMark={(x) => toast.show({ title: `Correct ${x.name.toLowerCase()}`, body: "The score is rebuilt from this ball" })} /></div>
        <div className="grid pt-5">{bat("Rohan", s.s, s.onA, people[4]!.id)}<div className="rule" />{bat("Dev", s.n, !s.onA, people[8]!.id)}<div className="rule" /><div className="flex items-center gap-3 text-ink2" style={{ height: 44 }}><U.Avatar id={people[10]!.id} size={32} /><span>Arjun, bowling</span><span className="ml-auto num">1/<U.Roll value={s.bw} /></span></div></div>
        <div className="mt-auto pt-4" style={{ "--key-h": "88px" } as React.CSSProperties}><U.ScorePad onKey={push} /></div>
        <div className="flex gap-2 pt-3 pb-1"><U.Button block icon={RotateCcw} disabled={h.length < 2} onClick={() => { setH(h.slice(0, -1)); U.haptic(10); }}>{h.length < 2 ? "Undo" : `Undo ${last?.name.toLowerCase()}`}</U.Button><U.IconButton icon={Ellipsis} label="More" onClick={() => setMore(true)} /></div>
      </div><HomeBar />
      <U.Sheet open={wk} onClose={() => setWk(false)} title="How was Rohan out?"><div className="grid grid-cols-2 gap-2">{["Bowled", "Caught", "lbw", "Run out", "Stumped", "Hit wicket"].map((k) => <U.Button key={k} size="lg" onClick={() => { setWk(false); setFlash((f) => f + 1); add(s, { id: `w${n.current++}`, k: "wicket", text: "W", name: k }, 0, true, false, true); }}>{k}</U.Button>)}</div></U.Sheet>
      <U.Sheet open={more} onClose={() => setMore(false)} title="More"><U.Items>{["Change bowler", "Penalty runs", "Revised target", "Hand over scoring"].map((x) => <U.Item key={x} title={x} chevron onClick={() => setMore(false)} />)}</U.Items><div className="pt-3"><U.HoldButton block holdingLabel="Keep holding" onConfirm={() => setMore(false)}>Hold to end innings</U.HoldButton></div></U.Sheet>
      <AnimatePresence>{flash > 0 && <WicketMoment key={flash} name="Rohan" runs={h[h.length - 2]?.onA ? h[h.length - 2]!.s[0] : 41} balls={31} close={() => setFlash(0)} />}</AnimatePresence></>
  );
}
export const WicketMoment = ({ name, runs, balls, close }: { name: string; runs: number; balls: number; close?: () => void }) => <m.button type="button" className="absolute inset-0 grid content-center justify-items-center" style={{ background: "color-mix(in oklab, var(--canvas) 94%, transparent)", zIndex: 30 }} initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0, transition: T0 }} transition={T0} onClick={close}><U.Glow tone="var(--live)" height={420} strength={0.55} /><U.Reel name="stumps" size={300} seconds={1.05} onDone={close && (() => setTimeout(close, 700))} /><h2 className="text-title pt-2">Wicket</h2><p className="text-ink2 pt-1">{name}, {runs} from {balls}</p></m.button>;
const T0 = { duration: 0.16 };

export function MatchesScreen() {
  const [r, setR] = useState("sf"); const [tab, setTab] = useState("matches");
  return (
    <><U.ScrollFade className="flex-1 relative" size={90}><div className="px-5 pb-12 grid gap-5">
      <div className="flex items-center justify-between pt-2"><h2 className="text-title">Winter Cup</h2><div className="flex gap-2"><U.RoundButton icon={ListFilter} label="Filter" /></div></div>
      <U.RoundStrip value={r} onChange={setR} items={[{ id: "g1", top: "Group", main: "A" }, { id: "g2", top: "Group", main: "B" }, { id: "qf", top: "Last", main: "8" }, { id: "sf", top: "Semi", main: "4" }, { id: "f", top: "The", main: "Final" }]} />
      <U.MatchTicket live a={teams.tigers} b={teams.falcons} aSub="84/3" bSub="145/7" title="First semi-final" when="Ground 1"><div className="flex items-center justify-between"><div><p className="text-ink2 pb-2">Tigers need 62 from 51</p><U.AvatarStack people={people.slice(0, 16)} size={30} /></div><U.Button variant="inverse" size="sm">Watch</U.Button></div></U.MatchTicket>
      <U.MatchTicket a={teams.royals} b={teams.hawks} aSub="5 won" bSub="4 won" title="Second semi-final" when="Today" time="6:30 pm"><div className="flex items-center justify-between"><span className="flex items-center gap-2 text-ink2"><Icon of={MapPinDuotone} size={20} />Ground 2, north end</span><U.Button size="sm">Remind me</U.Button></div></U.MatchTicket>
      <div><h3 className="text-heading pb-1">Finished</h3><U.Items>{[["Tigers beat Stars", "By 4 wickets", "20 Dec"], ["Falcons beat Kings", "By 22 runs", "20 Dec"]].map(([a, b, c]) => <U.Item key={a} title={a} sub={b} end={<span className="text-ink3">{c}</span>} onClick={() => undefined} />)}</U.Items></div>
    </div></U.ScrollFade><U.BottomNav tabs={PLAYER_TABS} value={tab} onChange={setTab} /><HomeBar /></>
  );
}

export function GhostScreen() {
  const [f, setF] = useState<"you" | "shots">("you");
  return (
    <><U.ScrollFade className="flex-1 relative" size={90}><div className="px-5 pb-12 grid gap-6">
      <U.TopBar center title="Ghost" left={<U.RoundButton icon={ArrowLeft} label="Back" />} right={<U.RoundButton icon={Settings} label="Choose ghost" />} />
      <div className="text-center grid justify-items-center"><p className="text-ink2 font-medium">Ahead of your best by</p><div className="pt-3"><U.Figure pre="+" value="18" /></div><p className="text-ink2 pt-3">after 26 balls</p></div>
      <U.Segmented label="View" value={f} onChange={setF} options={[{ value: "you", label: "Race" }, { value: "shots", label: "Shots" }]} />
      {f === "you" ? <U.LineChart label="Runs by balls faced" height={196} series={[{ name: "Today", points: you }, { name: "9 Dec, 51*", points: ghost, ghost: true }]} xLabel={(i) => (i === 0 ? "0" : `${i} balls`)} xTicks={3} /> : <U.ShotMap label="Runs by zone" zones={[{ name: "Long on", runs: 9 }, { name: "Midwicket", runs: 14 }, { name: "Square leg", runs: 6 }, { name: "Fine leg", runs: 3 }, { name: "Third man", runs: 2 }, { name: "Point", runs: 5 }, { name: "Cover", runs: 8 }, { name: "Long off", runs: 4 }]} />}
      <U.Card className="p-5 grid gap-3"><div className="flex justify-between items-baseline"><span className="font-medium">Strike rate</span><span className="num font-semibold text-heading">196</span></div><U.UsualRange label="Strike rate" value={196} usual={[112, 158]} min={60} max={220} /><U.ChartKey>Your usual range</U.ChartKey></U.Card>
    </div></U.ScrollFade><HomeBar /></>
  );
}

export function RecordScreen() {
  const level = useMotionValue(0); const [note, setNote] = useState<number | null>(null); const [who, setWho] = useState(people[3]!.id); const raf = useRef(0);
  const sim = () => { const t0 = performance.now(); const go = (n: number) => { const t = (n - t0) / 1000; level.set(Math.max(0, Math.sin(t * 7) * 0.4 + Math.sin(t * 17.3) * 0.3 + 0.35)); raf.current = requestAnimationFrame(go); }; raf.current = requestAnimationFrame(go); };
  useEffect(() => () => cancelAnimationFrame(raf.current), []); const p = people.find((x) => x.id === who)!; const [tab, setTab] = useState("squad"); const [pick, setPick] = useState("Footwork");
  return (
    <><div className="flex-1 flex flex-col px-5 min-h-0 relative"><U.TopBar center title="Voice note" sub="Under 14s, 16 players" left={<U.RoundButton icon={ArrowLeft} label="Back" />} right={<U.RoundButton icon={Inbox} label="To review" dot />} />
      <div className="dates mt-6" style={{ gap: 12, padding: "4px 2px" }}>{people.slice(0, 9).map((x) => <button key={x.id} type="button" aria-pressed={x.id === who} style={{ background: "none", border: 0, height: 92, flex: "0 0 64px", gap: 8 }} onClick={() => setWho(x.id)}><span style={{ borderRadius: 99, border: `2.500px solid ${x.id === who ? "var(--accent)" : "transparent"}`, padding: 2 }}><U.Avatar id={x.id} size={54} /></span><small style={{ color: x.id === who ? "var(--ink)" : undefined }}>{x.first}</small></button>)}</div>
      <div className="flex-1 grid content-center"><U.VoiceRecorder level={level} onStart={sim} onDone={(s) => { cancelAnimationFrame(raf.current); level.set(0); setNote(s); }} /></div>
      <div className="flex items-center justify-between pb-3"><span className="text-ink2">For <b className="font-semibold text-ink">{p.name}</b></span><U.SyncPill pending={2} /></div></div>
      <U.BottomNav tabs={COACH_TABS} value={tab} onChange={setTab} record={{ icon: MicDuotone, label: "Record a note", onPress: () => undefined }} /><HomeBar />
      <U.Sheet open={note !== null} onClose={() => setNote(null)} title={`Note for ${p.first}`} foot={<div className="flex gap-2"><U.Button size="lg" onClick={() => setNote(null)}>Private</U.Button><U.Button size="lg" variant="primary" block onClick={() => setNote(null)}>Send to {p.first}</U.Button></div>}><div className="grid gap-5"><U.NotePlayer id={who} seconds={Math.max(1, Math.round(note ?? 6))} label="your note" /><p className="text-ink2">"Not <mark style={{ background: "color-mix(in oklab, var(--accent) 24%, transparent)", color: "var(--ink)", borderRadius: 5, padding: "1px 4px" }}>late on the front foot</mark> anymore, keep that up."</p><U.ToggleGroup label="Skill" value={[pick]} onChange={(v) => setPick(v[0]!)} options={["Footwork", "Timing", "Balance"].map((v) => ({ value: v, label: v }))} /></div></U.Sheet></>
  );
}

const R = (i: number, v: string, note?: string): U.Ranked => ({ id: people[i]!.id, name: people[i]!.first, value: v, note });
export function LeaderScreen() {
  const [k, setK] = useState<"runs" | "wkts" | "catch">("runs"); const data = { runs: [R(4, "214"), R(8, "198"), R(1, "176"), R(10, "161", "Falcons"), R(0, "148", "Tigers"), R(6, "139", "Royals"), R(12, "120", "Stars")], wkts: [R(10, "11"), R(3, "9"), R(12, "9"), R(7, "8", "Hawks"), R(5, "7", "Kings"), R(0, "6", "Tigers"), R(2, "5", "Royals")], catch: [R(1, "7"), R(0, "6"), R(9, "5"), R(4, "5", "Tigers"), R(13, "4", "Royals"), R(2, "4", "Hawks"), R(14, "3", "Stars")] }[k];
  return (
    <><div className="px-5 relative"><U.TopBar center title="Winter Cup" sub="After 14 matches" left={<U.RoundButton icon={ArrowLeft} label="Back" />} right={<U.RoundButton icon={ChartBar} label="Table" />} /></div>
      <div className="relative pt-5" key={k}><U.Podium top={[data[0]!, data[1]!, data[2]!]} width={340} /></div>
      <div className="flex-1 min-h-0 relative" style={{ marginTop: -14 }}><U.FolderTabs label="Award" value={k} onChange={setK} options={[{ value: "runs", label: "Runs" }, { value: "wkts", label: "Wickets" }, { value: "catch", label: "Catches" }]}><U.ScrollFade height={274} size={96}><U.Items inset={56}>{data.slice(3).map((p, i) => <div key={p.id} className="relative"><U.LeaderRow rank={i + 4} p={p} you={p.id === people[0]!.id} /></div>)}</U.Items></U.ScrollFade></U.FolderTabs></div><HomeBar /></>
  );
}

export function AuctionScreen() {
  const order = [6, 2, 11]; const [i, setI] = useState(0); const [price, setPrice] = useState(2000); const [lead, setLead] = useState<U.Team>(); const [sold, setSold] = useState(false); const [inc, setInc] = useState<"500" | "1000" | "2500">("500"); const [purse, setPurse] = useState({ tigers: 48000, falcons: 36500, royals: 9000, "hawks-1": 52000 } as Record<string, number>); const p = people[order[i % 3]!]!; const T4 = [teams.tigers, teams.falcons, teams.royals, teams.hawks];
  const bid = (t: U.Team) => { setPrice(lead ? price + Number(inc) : price); setLead(t); };
  return (
    <>{lead && <U.Glow height={360} strength={0.3} tone={lead.color} />}<div className="flex-1 flex flex-col px-5 min-h-0 relative"><U.TopBar center title={`Lot ${14 + i} of 48`} left={<U.RoundButton icon={ArrowLeft} label="Leave" />} right={<U.RoundButton icon={RotateCcw} label="Undo last bid" onClick={() => { if (lead) { setLead(undefined); setPrice(2000); } }} />} />
      <div className="pt-6"><U.LotCard p={p} role="Bowling all-rounder" price={price} leader={lead} /></div>
      <div className="mt-auto grid gap-3"><U.Segmented label="Bid increment" value={inc} onChange={setInc} options={[{ value: "500", label: "+500" }, { value: "1000", label: "+1,000" }, { value: "2500", label: "+2,500" }]} />
        <div className="grid grid-cols-2 gap-2">{T4.map((t) => <U.BidButton key={t.id} team={t} purse={purse[t.id]!} start={60000} leading={lead?.id === t.id} blocked={purse[t.id]! - 6000 < price + Number(inc) ? "Must keep ₹6k" : undefined} onBid={() => bid(t)} />)}</div>
        <div className="flex gap-2 pb-1"><U.Button size="lg" onClick={() => { setI(i + 1); setPrice(2000); setLead(undefined); }}>Unsold</U.Button><U.Button size="lg" block variant="primary" icon={U.Gavel} disabled={!lead} onClick={() => setSold(true)}>{lead ? `Sell to ${lead.name}` : "Sell"}</U.Button></div></div></div><HomeBar />
      <AnimatePresence>{sold && <m.button type="button" className="absolute inset-0 grid content-center justify-items-center" style={{ background: "color-mix(in oklab, var(--canvas) 94%, transparent)", zIndex: 30 }} initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} transition={T0} onClick={() => { setPurse({ ...purse, [lead!.id]: purse[lead!.id]! - price }); setSold(false); setI(i + 1); setPrice(2000); setLead(undefined); }}><U.Glow tone={lead!.color} height={420} strength={0.6} /><U.Reel name="gavel" size={240} seconds={0.8} /><h2 className="text-title">Sold to {lead!.name}</h2><p className="text-ink2 pt-1">{p.name}, ₹{price.toLocaleString("en-IN")}</p></m.button>}</AnimatePresence></>
  );
}

export function WelcomeScreen() {
  const [step, setStep] = useState(0); const [sport, setSport] = useState<"cricket" | "football" | "basketball">();
  return (
    <>
      <AnimatePresence mode="popLayout" initial={false}>
        {step === 0 ? <m.div key="a" className="flex-1 flex flex-col relative" exit={{ opacity: 0, x: -40, transition: U.T.exit }} initial={{ opacity: 0, x: -40 }} animate={{ opacity: 1, x: 0 }} transition={U.T.glide}><div className="flex-1 grid content-center"><U.GroundReveal width={376} /></div>
          <div className="px-5 pb-4 grid gap-6"><div><h2 className="text-title">Every ball counts.<br />Now it counts for you.</h2><p className="text-ink2 pt-3">Score matches, hear your coach, and see yourself get better.</p></div><div className="grid gap-2"><U.Button size="lg" variant="inverse" block onClick={() => setStep(1)}>Continue with Google</U.Button><U.Button size="lg" block onClick={() => setStep(1)}>Use email</U.Button></div></div></m.div>
          : <m.div key="b" className="flex-1 flex flex-col px-5 relative" initial={{ opacity: 0, x: 40 }} animate={{ opacity: 1, x: 0 }} exit={{ opacity: 0, x: 40, transition: U.T.exit }} transition={U.T.glide}><div className="flex items-center gap-4"><U.RoundButton icon={ArrowLeft} label="Back" onClick={() => setStep(0)} /><div className="flex-1"><U.Steps at={2} of={4} label="Step 2 of 4" /></div><span style={{ width: 48 }} /></div><h2 className="text-title pt-12 pb-6">What do you play?</h2><U.ChoiceCards label="Sport" value={sport} onChange={setSport} options={[{ value: "cricket", label: "Cricket", lead: <U.Art name="cricket" size={52} /> }, { value: "football", label: "Football", lead: <U.Art name="football" size={52} /> }, { value: "basketball", label: "Basketball", note: "Coming soon", disabled: true, lead: <U.Art name="basketball" size={52} /> }]} /><div className="mt-auto pb-4"><U.Button size="lg" variant="primary" block disabled={!sport} onClick={() => setStep(0)}>Continue</U.Button></div></m.div>}
      </AnimatePresence><HomeBar /></>
  );
}

export function ScheduleScreen() {
  const [open, setOpen] = useState("time"); const [d, setD] = useState(new Date(2026, 11, 26)); const [t, setT] = useState(17 * 60 + 30); const [mins, setMins] = useState(90); const [style, setStyle] = useState<"wheel" | "clock">("wheel");
  const row = (id: string, icon: U.Glyph, name: string, val: string, body: ReactNode) => <U.Card className="overflow-hidden"><button type="button" className="w-full flex items-center gap-3 px-5" style={{ height: 62 }} aria-expanded={open === id} onClick={() => setOpen(open === id ? "" : id)}><Icon of={icon} size={20} className="text-ink2" /><span className="text-ink2 font-medium">{name}</span><span className="ml-auto font-semibold num">{val}</span><m.span animate={{ rotate: open === id ? 180 : 0 }} transition={U.T.glide}><Icon of={ChevronDown} size={20} className="text-ink3" /></m.span></button><U.Collapsible open={open === id}><div className="px-4 pb-5">{body}</div></U.Collapsible></U.Card>;
  return (
    <><div className="px-5"><U.TopBar center title="New session" left={<U.RoundButton icon={U.Close} label="Cancel" />} /></div><U.ScrollFade className="flex-1" size={70}><div className="px-5 pt-5 pb-12 grid gap-2">
      {row("day", CalendarDuotone, "Day", U.fmtDay(d), <U.DateStrip start={TODAY} value={d} onChange={setD} marked={(x) => x.getDay() === 6} />)}
      {row("time", ClockDuotone, "Starts", U.fmtTime(t), <div className="grid gap-4"><U.Segmented label="Picker" value={style} onChange={setStyle} options={[{ value: "wheel", label: "Wheel" }, { value: "clock", label: "Clock" }]} />{style === "wheel" ? <U.TimeWheels value={t} onChange={setT} /> : <U.ClockDial value={t} onChange={setT} />}</div>)}
      {row("len", Clock, "Lasts", `${mins} min`, <div className="grid justify-items-center gap-1"><U.Figure value={mins} unit="min" roll /><div className="w-full"><U.Ruler label="Length" min={30} max={240} step={5} major={6} value={mins} onChange={setMins} format={(v) => `${v} minutes`} /></div></div>)}
      <U.Card className="px-5"><U.Item title="Under 14s" sub="Batch" end={<U.AvatarStack people={people} size={28} max={3} />} /></U.Card>
    </div></U.ScrollFade><div className="px-5 pb-2 pt-2"><U.Button size="lg" block variant="primary" >Add to schedule</U.Button></div><HomeBar /></>
  );
}
export { Mic };
