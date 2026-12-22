import { useState } from "react";
import { animate, useMotionValue } from "motion/react";
import * as m from "motion/react-m";
import * as U from "../all";
import { Note, Row, Spec, Stack } from "./kit";
import { news } from "./samples";
import { Calendar, MapPin } from "./rune";

const LONG: Record<string, string> = { amber: "The default", denim: "From Givry and Denim", lime: "Lime Glow, Emerald Pine on white", vanilla: "Vanilla Cream, Midnight Indigo on white", lilac: "Light Purple, Dark Indigo on white", orange: "From Space Cadet", court: "A green for clubs", ink: "No colour at all" };
export function AccentPicker({ accent, setAccent }: { accent: string; setAccent: (a: string) => void }) {
  return <div className="accents" role="radiogroup" aria-label="Accent">{U.ACCENTS.map((a) => <button key={a.id} type="button" role="radio" aria-checked={accent === a.id} data-accent={a.id} className="accentpick" onClick={() => setAccent(a.id)}><i /><span className="grid gap-0.5"><b className="font-semibold">{a.name}</b><span className="text-ink3 text-label">{LONG[a.id]}</span></span></button>)}</div>;
}
export function Colour({ accent, setAccent, mode }: { accent: string; setAccent: (a: string) => void; mode: "lights" | "day" }) {
  const [hex, setHex] = useState(accent.startsWith("#") ? accent : "#ff7a45"); const n = U.neutral(mode), a = U.accentIn(mode, accent.startsWith("#") ? { hex: accent } : U.ACCENTS.find((x) => x.id === accent)!); const cr = (c: string) => U.contrast(c, n["--canvas"]!).toFixed(1); const [on, setOn] = useState(true), [seg, setSeg] = useState("w"), [v, setV] = useState(60);
  return <Stack gap={48}>
    <section className="grid gap-4"><U.Col gap="hair"><h3 className="text-heading">Choose an accent</h3><p className="text-ink3">The ground stays black or white. Only what you act on, what is selected and what is measured takes the colour.</p></U.Col><AccentPicker {...{ accent, setAccent }} /></section>
    <div className="cols">
      <Spec name="Where the accent goes" note="And nowhere else."><Stack gap={20}><U.Button variant="primary" block>Send</U.Button><div className="flex items-center justify-between"><U.IconText icon={U.Bell} tone="accent">Remind me</U.IconText><U.Switch label="Remind me" checked={on} onChange={setOn} /></div><U.Slider label="Amount" min={0} max={100} value={v} onChange={setV} /><U.BarChart label="Example" height={96} data={[28, 41, 33, 62, 48, 55, 71].map((value, i) => ({ value, label: "MTWTFSS"[i]! }))} /><U.Segmented label="Period" value={seg} onChange={setSeg} options={[{ value: "w", label: "Week" }, { value: "m", label: "Month" }]} /></Stack></Spec>
      <Spec name="Use your own" note="Any colour works. The text and chart versions are worked out so they stay readable."><label className="flex items-center gap-4"><input type="color" className="pickc" value={hex} onChange={(e) => { setHex(e.target.value); setAccent(e.target.value); }} aria-label="Your accent" /><span className="grid gap-0.5"><b className="font-semibold">Your colour</b><span className="text-ink3 num">{hex}</span></span><span className="ml-auto"><U.Button size="sm" onClick={() => setAccent(hex)}>Use it</U.Button></span></label></Spec>
      <Spec name="Surfaces" note="Depth comes from lighter ground and one hairline. There are no shadows."><div className="grid grid-cols-4 gap-2">{(["canvas", "s1", "s2", "s3"] as const).map((k, i) => <div key={k} className="swatch" style={{ background: `var(--${k})` }}><span className="text-label">{["Page", "Card", "Control", "Raised"][i]}</span></div>)}</div></Spec>
      <Spec list name="Ink" note="Contrast against the page. Text never goes under 4.5."><div>{([["ink", "What matters", n["--ink"]], ["ink2", "What supports it", n["--ink2"]], ["ink3", "What you look up", n["--ink3"]], ["accent-text", "What you can act on", a["--accent-text"]]] as const).map(([k, l, c]) => <div key={k} className="flex justify-between items-center" style={{ height: 48, borderBottom: "1px solid var(--line)" }}><span className="text-heading font-head font-semibold" style={{ color: `var(--${k})` }}>{l}</span><span className="num text-ink3">{cr(c!)}</span></div>)}</div></Spec>
      <Spec name="Status" note="Always with a word. With an orange accent, failures turn pink so the two never look alike."><Row><U.Badge tone="good">Paid</U.Badge><U.Badge tone="warn">Due today</U.Badge><U.Badge tone="live">Failed</U.Badge><U.Badge tone="accent">New</U.Badge><U.Badge>Draft</U.Badge></Row></Spec>
      <Spec name="Data colours" note="Eight, in a fixed order, for when a chart has to tell things apart."><div className="flex gap-1" style={{ height: 56 }}>{U.TEAM_COLORS.map((c) => <i key={c} className="flex-1" style={{ background: c, borderRadius: 8 }} />)}</div></Spec>
      <Spec name="Glow" note="One per screen. Drawn with a dither so it never bands."><div className="relative overflow-hidden" style={{ height: 220, margin: "-24px -20px", borderRadius: 27 }}><U.Glow height={220} strength={0.5} /></div></Spec>
    </div></Stack>;
}
export function Type() {
  return <div className="cols">
    <Spec name="Five sizes" note="A screen uses four at most."><Stack gap={24}>{([["display", "56", "84,206"], ["title", "28", "The marsh saved 1,900 homes"], ["heading", "18", "Schedule clash"], ["body", "15", "Bring the tent, mine has a hole"], ["label", "12", "Tuesday, 22 Dec"]] as const).map(([k, px, t]) => <div key={k} className="grid gap-2"><span className="text-label text-ink3">{k} {px}</span><span className={`text-${k} ${k === "body" || k === "label" ? "" : "font-head font-semibold"}`} style={{ letterSpacing: k === "display" ? "0" : k === "title" ? "-0.015em" : undefined }}>{t}</span></div>)}</Stack></Spec>
    <Spec name="Two families" note="Stack Sans Headline for headings and every number. DM Sans for reading."><Stack gap={20}><div className="font-head font-semibold text-title">Aa Gg Rr 0123456789</div><div style={{ fontSize: "var(--t-heading)" }}>Aa Gg Rr The quick brown fox</div></Stack></Spec>
    <Spec name="Figures" note="Loud number, quiet unit. Columns line up."><Row gap={32}><U.Figure value="86" unit="%" /><U.Figure pre="€" value="125" /></Row></Spec>
    <Spec name="In use"><U.LeadStory s={news[0]!} /></Spec>
  </div>;
}
export function Space() {
  return <div className="cols">
    <Spec name="Nine distances" note="Nothing between them exists in the build."><Stack gap={12}>{[2, 4, 8, 12, 16, 20, 24, 32, 48].map((n) => <div key={n} className="flex items-center gap-4"><span className="num text-ink3" style={{ width: 24 }}>{n}</span><i style={{ width: n * 4, height: 16, borderRadius: 4, background: "var(--mark)" }} /></div>)}</Stack></Spec>
    <Spec list name="Pick the relation" note="Closer means more related. You never choose a number."><Stack gap={0}>{([["hair", "a title and its subtitle"], ["snug", "a number and its unit"], ["tight", "an icon and its label"], ["row", "a picture and its text"], ["group", "parts of one card"], ["block", "cards in a set"], ["section", "separate ideas"]] as const).map(([k, l]) => <div key={k} className="flex items-center" style={{ height: 48, borderBottom: "1px solid var(--line)" }}><span className="flex items-center" style={{ gap: U.GAP[k], width: 88 }}><i style={{ width: 20, height: 20, borderRadius: 6, background: "var(--s3)" }} /><i style={{ width: 20, height: 20, borderRadius: 6, background: "var(--mark)" }} /></span><b className="font-semibold" style={{ width: 76 }}>{k}</b><span className="text-ink2">{l}</span></div>)}</Stack></Spec>
    <Spec name="Icon with text" note="The icon centres on the first line, however long the text runs."><Stack><U.IconText icon={MapPin}>Ground 2</U.IconText><U.IconText icon={Calendar}>Saturday 26 December, from 5:30 in the evening until about seven, weather allowing and lights permitting</U.IconText><span className="text-label"><U.IconText icon={MapPin} size={16} gap="snug">Small, with a 16 icon</U.IconText></span></Stack></Spec>
    <Spec name="Icon sizes" note="Four, each tied to a text size."><div className="flex justify-between items-end">{([16, 20, 24, 32] as const).map((s, i) => <span key={s} className="grid justify-items-center gap-2"><U.Icon of={U.Trophy} size={s} /><span className="text-label text-ink3">{s}</span><span className="text-label">{["Label", "Body", "Alone", "Picture"][i]}</span></span>)}</div></Spec>
    <Spec name="Corners" note="An inner corner is the outer one minus the gap, so curves run parallel."><div style={{ padding: 8, borderRadius: 32, background: "var(--s1)", border: "1px solid var(--line)" }}><div style={{ padding: 8, borderRadius: 24, background: "var(--s2)" }}><div style={{ height: 80, borderRadius: 16, background: "var(--s3)" }} /></div></div></Spec>
  </div>;
}
export function Motion() {
  const names = ["press", "pop", "glide", "panel", "morph", "loose"] as const; const [w, setW] = useState(280);
  const xs = [useMotionValue(0), useMotionValue(0), useMotionValue(0), useMotionValue(0), useMotionValue(0), useMotionValue(0)]; const [on, setOn] = useState(false);
  const race = () => { names.forEach((n, i) => animate(xs[i]!, on ? 0 : w - 32, U.T[n])); setOn(!on); };
  return <div className="cols">
    <Spec name="Springs" note="Six. Things you touch are quick, things that travel are heavier."><div ref={(e) => { if (e && e.clientWidth !== w) setW(e.clientWidth); }}><Stack>{names.map((n, i) => <div key={n} className="grid gap-2"><span className="text-label text-ink3">{n}: {["a button under a finger", "something small arriving", "a pill sliding between tabs", "a sheet or a card turning", "one shape becoming another", "decoration and drift"][i]}</span><div style={{ height: 32, borderRadius: 99, background: "var(--s1)" }}><m.i className="block" style={{ x: xs[i], width: 32, height: 32, borderRadius: 99, background: "var(--mark)" }} /></div></div>)}<U.Button block onClick={race}>Race them</U.Button></Stack></div></Spec>
    <Spec list name="When not to move" note="The more often you do something, the less it should animate."><div>{([["Hundreds of times a day", "Nothing. Typing, scoring, the command menu"], ["Tens of times", "A press and a colour. Under 160 ms"], ["Now and then", "A sheet, a menu. 200 to 300 ms"], ["Once in a while", "Let it be fun. A win, a first visit"]] as const).map(([a, b]) => <div key={a} className="grid gap-0.5" style={{ padding: "12px 0", borderBottom: "1px solid var(--line)" }}><b className="font-semibold">{a}</b><span className="text-ink2">{b}</span></div>)}</div></Spec>
    <Spec name="Squash, stretch and settle" note="Try the heart, the coin, the switch and the drop."><Row gap={24}><Like /><U.Switch label="Try it" /><U.Reel name="coin" size={64} play="loop" seconds={1.6} /></Row></Spec>
    <Note>With reduced motion on, movement goes and fades stay.</Note>
  </div>;
}
function Like() { const [l, s] = useState(false); return <U.LikeButton n={128 + (l ? 1 : 0)} liked={l} onChange={s} />; }
