import { useState } from "react";
import * as U from "../all";
import { ArrowRight, Eye, EyeOff, IndianRupee, Mail, Minus, Pencil, Plus, Send, Share2, Trash, UserPlus } from "./rune";
import { Note, Row, Spec, Stack } from "./kit";
import { TODAY, people, teams } from "./data";

function Busy() { const [s, setS] = useState<"idle" | "busy" | "done">("idle"); return <U.Button variant="primary" size="lg" block status={s} onClick={() => { if (s !== "idle") return; setS("busy"); setTimeout(() => setS("done"), 1300); setTimeout(() => setS("idle"), 3000); }}>Save line-up</U.Button>; }
export function Actions() {
  const [t, setT] = useState<("bat" | "bowl" | "keep")[]>(["bat"]); const [slid, setSlid] = useState(0); const toast = U.useToast(); const [n, setN] = useState(3);
  return (
    <div className="cols">
      <Spec name="Button" note="One primary on a screen. Everything else steps back."><Stack gap={12}><U.Button variant="primary" size="lg" block iconEnd={ArrowRight}>Start scoring</U.Button><U.Button variant="inverse" size="lg" block>Continue with Google</U.Button><Row><U.Button icon={Share2}>Share</U.Button><U.Button variant="ghost">Skip</U.Button><U.Button variant="danger" icon={Trash}>Remove</U.Button></Row></Stack></Spec>
      <Spec name="Button status" note="Same width throughout, so nothing beside it moves."><Stack gap={12}><Busy /><Row><U.Button variant="primary" disabled>Not ready</U.Button><U.Button disabled>Not ready</U.Button></Row></Stack></Spec>
      <Spec name="Sizes" note="36, 48 and 56 tall. The small one still has a 48 tap area."><Row><U.Button size="sm">Watch</U.Button><U.Button>Watch</U.Button><U.Button size="lg">Watch</U.Button></Row></Spec>
      <Spec name="Icon button" note="Always labelled for screen readers. Hover or hold for the tip."><Row gap={12}><U.Tooltip tip="Invite a player"><U.IconButton icon={UserPlus} label="Invite a player" /></U.Tooltip><U.Tooltip tip="Edit"><U.IconButton icon={Pencil} label="Edit" /></U.Tooltip><U.Tooltip tip="Send"><U.IconButton variant="primary" icon={Send} label="Send" /></U.Tooltip><U.IconButton size="sm" icon={Plus} label="Add" /></Row></Spec>
      <Spec name="Button group" note="Actions that belong to the same object."><Row gap={16}><U.ButtonGroup label="Overs"><U.IconButton icon={Minus} label="One less" onClick={() => setN(Math.max(1, n - 1))} /><U.Button style={{ minWidth: 104 }}><U.Roll value={n} /> overs</U.Button><U.IconButton icon={Plus} label="One more" onClick={() => setN(n + 1)} /></U.ButtonGroup></Row></Spec>
      <Spec name="Hold to confirm" note="Fills at a steady speed. Let go early and it drains fast."><U.HoldButton block holdingLabel="Keep holding" onConfirm={() => toast.good("Innings ended")}>Hold to end innings</U.HoldButton></Spec>
      <Spec name="Slide to confirm" note="For things that cannot be undone. The thumb has weight."><U.SlideToConfirm key={slid} label="Slide to publish result" doneLabel="Published" onConfirm={() => setTimeout(() => setSlid((x) => x + 1), 1800)} /></Spec>
      <Spec name="Toggle and toggle group" note="Pick one or several. Pressed reads without colour."><Stack gap={12}><U.ToggleGroup multi label="Role" value={t} onChange={setT} options={[{ value: "bat", label: "Bats" }, { value: "bowl", label: "Bowls" }, { value: "keep", label: "Keeps" }]} /><Row><U.Toggle icon={U.Flame}>Form</U.Toggle><U.Toggle defaultPressed icon={U.Target}>Accuracy</U.Toggle></Row></Stack></Spec>
      <Spec name="Copy" note="The label answers, so no toast is needed."><Row><U.CopyButton text="HOWZAT-TIG-42" label="Copy invite code" /></Row></Spec>
    </div>
  );
}

export function Inputs() {
  const [name, setName] = useState("Zo"); const [show, setShow] = useState(false); const [q, setQ] = useState("Tig"); const [code, setCode] = useState("482"); const [c, setC] = useState<boolean | "mixed">(true); const [c2, setC2] = useState(false); const [h, setH] = useState<"l" | "r">("r"); const [sp, setSp] = useState<"cricket" | "football" | "basketball" | undefined>("cricket"); const [n, setN] = useState(11); const [r, setR] = useState(3); const [tm, setTm] = useState<string>(); const [pl, setPl] = useState<string>(); const [ns, setNs] = useState("14"); const toast = U.useToast();
  const [rows, setRows] = useState(people.slice(4, 7));
  return (
    <div className="cols">
      <Spec name="Field" note="Label above, help below. The error takes the help's place so the form never jumps."><Stack><U.Field label="Player name" hint="As it should appear on the scorecard" error={name.trim().length < 3 ? "Use at least 3 letters" : undefined}><U.Input value={name} onChange={(e) => setName(e.target.value)} /></U.Field><U.Field label="Parent's email"><U.Input icon={Mail} type="email" placeholder="name@example.com" /></U.Field><U.Field label="Password"><U.Input type={show ? "text" : "password"} defaultValue="howzat123" after={<button type="button" className="grid place-items-center" style={{ width: 48, height: 48, marginRight: -12 }} aria-label={show ? "Hide password" : "Show password"} onClick={() => setShow(!show)}><U.Icon of={show ? EyeOff : Eye} size={20} /></button>} /></U.Field></Stack></Spec>
      <Spec name="Input group" note="Fixed parts are quiet, typed parts are not."><Stack><U.Field label="Monthly fee"><U.Input inputMode="numeric" defaultValue="2,400" icon={IndianRupee} after={<span className="text-ink3">a month</span>} /></U.Field><U.Field label="Academy link"><U.Input before={<span className="text-ink3">howzat.app/</span>} defaultValue="northside" /></U.Field></Stack></Spec>
      <Spec name="Text area" note="Grows with the words. The count shows up when it starts to matter."><U.Field label="Match note"><U.Textarea max={140} defaultValue="Good length for three overs, then drifted onto leg stump. Keep the front arm up." /></U.Field></Spec>
      <Spec name="Search"><U.SearchField value={q} onChange={setQ} placeholder="Players, teams, matches" /></Spec>
      <Spec name="One-time code" note="Paste works. So does the code your phone suggests."><U.CodeInput label="Code from your email" value={code} onChange={setCode} /></Spec>
      <Spec name="Select" note="Opens from the field, at the field's width."><Stack><U.Field label="Team"><U.Select label="Team" value={tm} onChange={setTm} placeholder="Choose a team" options={Object.values(teams).map((t) => ({ value: t.id, label: t.name, lead: <U.Crest team={t} size={20} /> }))} /></U.Field><U.Field label="Captain" hint="Type to filter"><U.Combobox label="Captain" value={pl} onChange={setPl} placeholder="Choose a player" options={people.map((p) => ({ value: p.id, label: p.name, lead: <U.Avatar id={p.id} size={26} /> }))} /></U.Field><U.Field label="Age group" hint="The phone's own picker"><U.NativeSelect label="Age group" value={ns} onChange={setNs} options={["12", "14", "16", "19"].map((v) => ({ value: v, label: `Under ${v}s` }))} /></U.Field></Stack></Spec>
      <Spec list name="Checkbox, switch and radio" note="The tick draws itself. The switch thumb stretches under your finger."><Stack gap={8}><div><U.Setting title="Send to parents too"><U.Checkbox checked={c} onChange={setC} label="Send to parents too" /></U.Setting><U.Setting title="Everyone in the squad" sub="9 of 16 picked"><U.Checkbox checked={c2 ? true : "mixed"} onChange={setC2} label="Everyone in the squad" /></U.Setting><U.Setting title="Match reminders" sub="The evening before"><U.Switch defaultChecked label="Match reminders" /></U.Setting></div><div className="pt-3"><U.RadioGroup label="Batting hand" value={h} onChange={setH} options={[{ value: "r", label: "Right-handed" }, { value: "l", label: "Left-handed" }]} /></div></Stack></Spec>
      <Spec name="Choice cards" note="When the choice deserves a picture."><U.ChoiceCards label="Sport" value={sp} onChange={setSp} options={[{ value: "cricket", label: "Cricket", lead: <U.Art name="cricket" size={48} /> }, { value: "football", label: "Football", lead: <U.Art name="football" size={48} /> }, { value: "basketball", label: "Basketball", note: "Coming soon", disabled: true, lead: <U.Art name="basketball" size={48} /> }]} /></Spec>
      <Spec name="Number stepper" note="Hold to speed up. It pushes back at the limits."><U.NumberStepper label="Players a side" value={n} onChange={setN} min={5} max={11} /></Spec>
      <Spec name="Rating"><U.Rating label="How did the session go?" value={r} onChange={setR} /></Spec>
      <Spec name="File" note="Drop on a computer, tap on a phone."><U.FileDrop accept=".csv" label="Add your player list" hint="CSV, up to 500 players" onFile={(f) => toast.good("List added", f.name)} /></Spec>
      <Spec list name="Swipe row" note="Right for good, left for change. The same two buttons sit in the row."><Stack gap={6}><U.AnimateList>{rows.map((p) => <U.SwipeRow key={p.id} left={{ label: "Send", run: () => setRows((x) => x.filter((y) => y.id !== p.id)) }} right={{ label: "Change", run: () => undefined }}><U.Item lead={<U.Avatar id={p.id} size={40} />} title={p.name} sub="Head position, improving" end={<U.IconButton size="sm" icon={Send} label={`Send to ${p.name}`} onClick={() => setRows((x) => x.filter((y) => y.id !== p.id))} />} /></U.SwipeRow>)}</U.AnimateList>{!rows.length && <U.Button block onClick={() => setRows(people.slice(4, 7))}>Bring them back</U.Button>}</Stack></Spec>
    </div>
  );
}

export function Pickers() {
  const [o, setO] = useState(20); const [a, setA] = useState<[number, number]>([12, 16]); const [w, setW] = useState(62); const [t, setT] = useState(17 * 60 + 30); const [t2, setT2] = useState(6 * 60 + 45); const [d, setD] = useState(new Date(2026, 11, 24)); const [d2, setD2] = useState<Date | undefined>(new Date(2026, 11, 26)); const [rg, setRg] = useState<[Date, Date?]>([new Date(2026, 11, 28), new Date(2027, 0, 2)]); const [d3, setD3] = useState<Date>(); const [ov, setOv] = useState<number>(20);
  return (
    <div className="cols">
      <Spec name="Slider" note="Rubber at both ends. Arrow keys work."><Stack gap={20}><div className="flex justify-between items-baseline"><span className="text-ink2">Overs a side</span><U.Figure size="title" value={o} roll /></div><U.Slider label="Overs a side" min={5} max={50} step={5} value={o} onChange={setO} /></Stack></Spec>
      <Spec name="Range slider" note="The nearer thumb moves."><Stack gap={20}><div className="flex justify-between items-baseline"><span className="text-ink2">Age group</span><U.Figure size="title" value={`${a[0]} to ${a[1]}`} /></div><U.RangeSlider label="Age" min={6} max={21} value={a} onChange={setA} /></Stack></Spec>
      <Spec name="Ruler" note="The scale moves and the needle stays, so your thumb never hides the number."><div className="grid justify-items-center gap-3"><U.Figure value={w} unit="kg" roll /><div className="w-full"><U.Ruler label="Weight" min={30} max={120} major={10} value={w} onChange={setW} format={(v) => `${v} kilograms`} /></div></div></Spec>
      <Spec name="Wheel" note="Spin it. It lands on a value, never between two."><U.WheelSet label="Overs"><U.Wheel label="Overs" options={[5, 10, 15, 20, 25, 30, 40, 50]} value={ov} onChange={setOv} format={(v) => `${v} overs`} /></U.WheelSet></Spec>
      <Spec name="Time wheels" note="Quick for a rough time."><U.TimeWheels value={t} onChange={setT} /></Spec>
      <Spec name="Clock" note="Drag the hand. Hours first, then it moves on to minutes."><U.ClockDial value={t2} onChange={setT2} /></Spec>
      <Spec name="Day strip" note="For the next two weeks, which is most of the time."><U.DateStrip start={TODAY} value={d} onChange={setD} marked={(x) => x.getDay() === 6 || x.getDay() === 3} /></Spec>
      <Spec name="Calendar" note="A dot means there is already something on."><U.Calendar today={TODAY} value={d2} onChange={setD2} marked={(x) => x.getDay() === 6} disabled={(x) => x < TODAY} /></Spec>
      <Spec name="Calendar range" note="First tap starts, second tap ends."><U.Calendar range today={TODAY} value={rg} onChange={setRg} /></Spec>
      <Spec name="Date picker"><U.Field label="First session"><U.DatePicker label="First session" today={TODAY} value={d3} onChange={setD3} /></U.Field></Spec>
    </div>
  );
}

export function Keypads() {
  const [amt, setAmt] = useState("2400"); const [log, setLog] = useState<string[]>([]); const [pin, setPin] = useState("");
  return (
    <div className="cols">
      <Spec name="Amount and keypad" note="Digits arrive from below as you type them. A full field shakes its head."><Stack gap={24}><div className="grid justify-items-center pt-3 gap-3"><U.AmountDisplay prefix="₹" value={amt} /><U.Badge>Fee for January</U.Badge></div><U.Keypad label="Amount" value={amt} onChange={setAmt} max={6} /></Stack></Spec>
      <Spec name="Scoring pad" note="Counts on touch, not on release. Every key is at least 64 tall."><Stack gap={14}><p className="num text-ink2" aria-live="polite">{log.length ? `Last: ${log.slice(-6).join("  ")}` : "Tap a result"}</p><U.ScorePad onKey={(k) => setLog((l) => [...l, k])} /></Stack></Spec>
      <Spec name="PIN" note="Keypad with a masked readout."><Stack gap={20}><div className="flex justify-center gap-4" role="img" aria-label={`${pin.length} of 4 entered`}>{[0, 1, 2, 3].map((i) => <i key={i} style={{ width: 14, height: 14, borderRadius: 9, background: i < pin.length ? "var(--ink)" : "var(--track)", transition: "background-color 120ms" }} />)}</div><U.Keypad label="PIN" value={pin} max={4} onChange={setPin} /></Stack></Spec>
      <Spec name="Keyboard hint"><Row><span className="text-ink2">Find anything</span><U.Kbd>Ctrl</U.Kbd><U.Kbd>K</U.Kbd></Row></Spec>
      <Note>All keypads fire on touch down and never animate the result in a way that delays the next key.</Note>
    </div>
  );
}
