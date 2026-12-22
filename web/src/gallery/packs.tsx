import { useState } from "react";
import * as U from "../all";
import { Row, Spec, Stack } from "./kit";
import { chat, news, posts, txns, who } from "./samples";
import { TOOLS } from "./apps";
import { ArrowDownLeft, ArrowUpRight, FileText, Plus, ThumbsUp } from "./rune";

export function Social() {
  const [mine, setMine] = useState<U.PostT[]>([]); const [f, setF] = useState(0.6); const [seen, setSeen] = useState(false);
  return <div className="cols">
    <Spec name="Post" note="Like it. The heart crouches before it jumps."><U.Post p={posts[0]!}><U.MediaGrid items={[{ seed: "ridge-3", alt: "Ridge", hue: 40 }, { seed: "ridge-8", alt: "Tent", hue: 210 }, { seed: "ridge-5", alt: "Path", hue: 130 }]} /></U.Post></Spec>
    <Spec name="Composer" note="The ring only starts counting out loud at 20 left."><Stack><U.Composer me={who[0]!} tools={TOOLS} onPost={(t) => setMine((x) => [{ id: `${Date.now()}`, by: who[0]!, at: "now", text: t, replies: 0, reposts: 0, likes: 0 }, ...x])} />{mine.map((p) => <U.Post key={p.id} p={p} />)}</Stack></Spec>
    <Spec name="Thread" note="One line ties the answers to the question."><div><U.Post thread p={posts[2]!} /><U.Post thread p={{ ...posts[1]!, id: "r1", text: "And on the days there isn't any?", at: "4h", replies: 2, reposts: 0, likes: 41, liked: false }} /><U.Post p={{ ...posts[2]!, id: "r2", text: "Those are the days I count mud.", at: "4h", replies: 5, reposts: 9, likes: 612 }} /></div></Spec>
    <Spec name="Poll" note="Results stay hidden until you vote."><U.Poll total={1284} left="6 hours left" options={[{ label: "Window seat", n: 702 }, { label: "Aisle", n: 471 }, { label: "Middle, somehow", n: 111 }]} /></Spec>
    <Spec name="Stories"><div style={{ "--gutter": "20px" } as React.CSSProperties}><U.StoryRail you={who[0]} people={who.slice(1).map((p, i) => ({ ...p, seen: i > 3, live: i === 1 }))} /></div></Spec>
    <Spec name="Story viewer" note="Tap the right side for next, the left for back. Hold to pause." bare><div className="mx-auto" style={{ maxWidth: 320 }}><U.StoryViewer by={who[1]!} slides={[{ seed: "ridge-3", hue: 40, text: "Four in the morning" }, { seed: "ridge-8", hue: 210, text: "The tent held, mostly" }, { seed: "ridge-5", hue: 130, text: "And then this" }]} /></div></Spec>
    <Spec name="Quote and link"><Stack gap={12}><U.Quoted p={who[2]!} at="5h">People keep asking what a harbour engineer does all day. Mostly I count water.</U.Quoted><U.LinkCard seed="marsh-2" hue={150} site="theharbour.example" title="The marsh nobody wanted just saved 1,900 homes" /></Stack></Spec>
    <Spec name="Picture grid" note="Two, three, four or more, with no holes."><Stack gap={8}><U.MediaGrid items={[{ seed: "g1", alt: "", hue: 20 }, { seed: "g2", alt: "", hue: 260 }]} /><U.MediaGrid items={["m1", "m2", "m3", "m4", "m5", "m6"].map((s, i) => ({ seed: s, alt: "", hue: i * 60 }))} /></Stack></Spec>
    <Spec name="Profile"><U.ProfileHead p={who[2]!} cover="marsh-9" bio="Harbour engineer. I count water and sometimes mud." stats={[{ n: 318, label: "following" }, { n: 48210, label: "followers" }]} mutual={who.slice(3, 7)} /></Spec>
    <Spec list name="People to follow"><U.Items inset={60}>{who.slice(3, 6).map((p, i) => <U.PersonRow key={p.id} p={p} note={["Followed by Mateo", "In your contacts", "Lives near you"][i]} />)}</U.Items></Spec>
    <Spec name="Conversation" note="Bubbles join up while one person is talking." bare><div style={{ border: "1px solid var(--line)", borderRadius: 28, overflow: "hidden" }}><ChatDemo /></div></Spec>
    <Spec name="Attachment" note="In a message or waiting to be sent."><Stack gap={12}><U.Attachment name="Route map.pdf" size="2.4 MB" progress={f} onRemove={() => setF(f >= 1 ? 0.3 : 1)} /><U.Attachment name="Packing list.txt" size="4 KB" icon={FileText} /></Stack></Spec>
    <Spec name="Reactions"><U.Reactions list={[{ emoji: ThumbsUp, n: 12, label: "Like" }, { emoji: U.Flame, n: 8, label: "Fire" }, { emoji: U.Trophy, n: 3, label: "Winner" }]} /></Spec>
    <Spec name="New posts" note="The feed never moves unless you ask it to."><div className="relative" style={{ height: 56 }}><U.NewPosts show={!seen} people={who.slice(1, 4)} onClick={() => { setSeen(true); setTimeout(() => setSeen(false), 1500); }} /></div></Spec>
  </div>;
}
function ChatDemo() { const [m, setM] = useState(chat); return <div className="flex flex-col" style={{ height: 460 }}><U.MessageList me="me" items={m} typing={who[3]} /><U.MessageBar onAttach={() => undefined} onSend={(t) => setM([...m, { id: `${Date.now()}`, from: "me", text: t, state: "sent" }])} /></div>; }

export function News() {
  const [t, setT] = useState("Science"); const [z, setZ] = useState(1); const [up, setUp] = useState<U.Update[]>([{ id: "3", at: "14:20", title: "Vote opens", body: "All 61 members are in the chamber.", key: true }, { id: "2", at: "13:55", title: "Engineers take questions" }, { id: "1", at: "13:30", title: "Doors open to the public", body: "The queue reached the harbour wall." }]);
  return <div className="cols">
    <Spec name="Lead story" note="One per screen."><U.LeadStory s={{ ...news[0]!, live: true }} /></Spec>
    <Spec list name="Story row"><div>{news.slice(1, 4).map((s) => <U.StoryRow key={s.id} s={s} />)}</div></Spec>
    <Spec name="Reading" note="18 on a 1.6 line, never wider than 66 characters."><Stack gap={20}><U.TextSize value={z} onChange={setZ} /><U.Article scale={z}><p>For forty years the salt marsh east of the harbour was treated as spare land. Boats were dumped there.</p><U.PullQuote by="Ama Boateng, harbour engineer">We spent years pricing a wall. The marsh was already doing the job.</U.PullQuote><p>The finding changes the sums.</p></U.Article></Stack></Spec>
    <Spec list name="Most read"><U.Ranked10 items={news.slice(2, 5)} /></Spec>
    <Spec name="Live updates" note="New lines push down once, then hold still."><Stack gap={8}><U.Button block icon={Plus} onClick={() => setUp((x) => [{ id: `${Date.now()}`, at: `14:${32 + x.length}`, title: "First count is in", body: "Thirty for, nineteen against.", key: true }, ...x].slice(0, 6))}>Add an update</U.Button><U.LiveBlog items={up} /></Stack></Spec>
    <Spec name="Topics"><div style={{ "--gutter": "20px" } as React.CSSProperties}><U.Topics all={["Top", "World", "Business", "Science", "Sport", "Culture", "Local"]} value={t} onChange={setT} /></div></Spec>
    <Spec name="Breaking"><U.Breaking>Ferry service resumes after four-day storm closure</U.Breaking></Spec>
    <Spec name="Listen"><U.ListenRow mins={6} /></Spec>
    <Spec name="Fact box"><U.FactBox title="What was measured" items={["Water height at 14 points, every ten seconds", "Two surges, in October and November", "Results checked by a second team"]} /></Spec>
    <Spec name="Cover" note="Drawn from the story's ID until a photo loads, or when there isn't one."><div className="grid grid-cols-3 gap-2">{["c1", "c22", "c3", "c44", "c5", "c66"].map((s) => <U.Cover key={s} seed={s} ratio={1} style={{ borderRadius: 16 }} />)}</div></Spec>
  </div>;
}

export function Money() {
  const [fz, setFz] = useState(false); const [to, setTo] = useState<string>(who[3]!.id); const [at, setAt] = useState(1); const [r, setR] = useState<"w" | "m" | "y">("m"); const series = { w: [102, 104, 101, 106, 108, 107, 111], m: [88, 91, 90, 94, 92, 97, 99, 96, 101, 104, 102, 108, 111], y: [60, 66, 63, 71, 78, 74, 82, 80, 91, 97, 102, 111] }[r];
  return <div className="cols">
    <Spec name="Balance" note="Tap to hide. It blurs in place, so the page keeps its shape."><U.Balance value={84206.5} /></Spec>
    <Spec name="Card" note="Tap to turn it over. Freezing is one switch away."><Stack><U.PayCard brand="Harbour" name="Noor Haddad" last4="4021" exp="09/29" number="4000 1234 5678 4021" cvv="318" frozen={fz} /><div className="flex items-center justify-between"><U.IconText icon={U.Snow}>Freeze card</U.IconText><U.Switch label="Freeze card" checked={fz} onChange={setFz} /></div></Stack></Spec>
    <Spec name="Quick actions"><U.QuickActions items={[{ icon: ArrowUpRight, label: "Send", primary: true }, { icon: ArrowDownLeft, label: "Ask" }, { icon: U.QrCode.Line, label: "Scan" }, { icon: Plus, label: "Add" }]} /></Spec>
    <Spec name="Activity" note="Money in is green and has a plus. Money out is plain."><U.TxnDay day="Today" total="-₹1,264">{[...txns.slice(0, 4), { id: "9", name: "Night Cinema", note: "", amount: -320, icon: U.Film, state: "failed" as const }].map((t) => <U.TxnRow key={t.id} t={t} />)}</U.TxnDay></Spec>
    <Spec name="Pay someone"><div style={{ "--gutter": "20px" } as React.CSSProperties}><U.PayTo people={who.slice(1)} value={to} onChange={setTo} /></div></Spec>
    <Spec name="Exchange" note="Type on either side."><U.Exchange rate={0.0101} a={{ code: "INR", sign: "₹", have: "84,206 available" }} b={{ code: "EUR", sign: "€", have: "120 available" }} /></Spec>
    <Spec name="Receipt" bare><U.Receipt amount="₹1,250" to="Kenji Mori" rows={[["From", "Savings •••• 4021"], ["When", "Today, 9:41 am"], ["Fee", "Free"]]} /></Spec>
    <Spec name="Split a bill" note="Set one share and the rest rebalance."><U.SplitBill total={2400} people={who.slice(0, 3)} /></Spec>
    <Spec name="Value over time"><Stack gap={20}><div className="flex items-end justify-between"><U.Figure value="1.11" pre="₹" unit="lakh" /><U.Badge tone="good" icon={ArrowUpRight}>{r === "w" ? "8.8%" : r === "m" ? "26%" : "85%"}</U.Badge></div><U.LineChart key={r} label="Value" series={[{ name: "Value, thousands", points: series }]} xLabel={(i) => `${i + 1}`} xTicks={3} height={150} /><U.Segmented label="Period" value={r} onChange={setR} options={[{ value: "w", label: "Week" }, { value: "m", label: "Month" }, { value: "y", label: "Year" }]} /></Stack></Spec>
    <Spec name="Budgets"><Stack gap={20}><U.Budget icon={U.Fork} name="Eating out" spent={4200} of={6000} /><U.Budget icon={U.Bus} name="Transport" spent={2350} of={2000} /><U.Budget icon={U.Rent} name="Rent" spent={18000} of={18000} /></Stack></Spec>
    <Spec name="Where the money is"><Stack><U.Tracker at={at} steps={[{ label: "You sent it", note: "Today, 9:41 am" }, { label: "Our bank has it", note: "Usually a few minutes" }, { label: "Their bank has it" }, { label: "It arrives" }]} /><Row><U.Button size="sm" onClick={() => setAt((at + 1) % 5)}>Move it on</U.Button></Row></Stack></Spec>
    <Spec name="QR code" note="A real one. Point a phone at it."><div className="grid justify-items-center"><U.QrView size={208} label="Payment link" value="https://example.com/pay/noorh?a=1250" /></div></Spec>
  </div>;
}

export function School() {
  const [d, setD] = useState([false, true, false]);
  return <div className="cols">
    <Spec name="Timetable" note="Height is time. The line is now."><U.Timetable from={540} to={810} now={625} items={[{ id: "1", from: 540, to: 595, name: "Physics", room: "Lab 2", tone: "#3987e5" }, { id: "2", from: 600, to: 655, name: "History", room: "Room 14", tone: "#d95926" }, { id: "3", from: 670, to: 725, name: "Art", room: "Studio", tone: "#d55181", off: true }, { id: "4", from: 735, to: 800, name: "Maths", room: "Room 9", tone: "#199e70" }]} /></Spec>
    <Spec name="Quiz" note="Wrong shakes its head. Both answers say so in words."><U.Quiz question="A pendulum's string is made four times longer. What happens to its period?" options={[{ id: "a", text: "It stays the same" }, { id: "b", text: "It doubles" }, { id: "c", text: "It is four times longer" }]} right="b" why="The period grows with the square root of the length, and the square root of four is two." /></Spec>
    <Spec name="Flash card" bare><U.FlashCard front="Photosynthesis" back="Light, water and carbon dioxide become sugar and oxygen" hint="Tap to turn over" /></Spec>
    <Spec name="Streak"><U.StreakWeek count={12} days={["done", "done", "done", "today", "next", "next", "next"]} /></Spec>
    <Spec name="Lesson path"><U.LessonPath nodes={[{ id: "1", name: "Forces", state: "done" }, { id: "2", name: "Motion", state: "done" }, { id: "3", name: "Pendulums", state: "now" }, { id: "4", name: "Waves", state: "next" }, { id: "5", name: "Sound", state: "next" }]} /></Spec>
    <Spec list name="Homework" note="Ticking it draws the line through."><div>{([["Physics", "Lab report on pendulums", "Tomorrow", "warn", U.Atom], ["Maths", "Exercise 7B", "Fri", "neutral", U.TextAa], ["Geography", "Read chapter 4", "Mon", "neutral", U.Globe2]] as const).map(([s, t, w, tone, ic], i) => <U.Homework key={t} subject={s} title={t} due={w} tone={tone} icon={ic} done={d[i]!} onDone={(v) => setD(d.map((x, k) => (k === i ? v : x)))} />)}</div></Spec>
    <Spec list name="Marks" note="The needle is your usual mark."><div><U.GradeRow subject="Physics" mark={84} usual={76} note="Pendulum test" /><U.GradeRow subject="History" mark={61} usual={70} note="Essay, first draft" /></div></Spec>
  </div>;
}
