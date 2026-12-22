import { useEffect, useLayoutEffect, useState, type ComponentType, type ReactNode } from "react";
import * as U from "../all";
import { Moon, PanelLeft, Search, Sun } from "./rune";
import { Actions, Inputs, Keypads, Pickers } from "./controls";
import { Display, Feedback, Navigation, Overlays } from "./surfaces";
import { Assets, Charts, Sport } from "./data-pages";
import { Money, News, School, Social } from "./packs";
import { Colour, Motion, Space, Type } from "./foundations";
import * as A from "./apps";
import * as S from "./screens";

type Page = { id: string; title: string; lead: string; C: ComponentType };
const phones = (list: ComponentType[]) => () => <div className="phones">{list.map((C, i) => <S.Phone key={i}><C /></S.Phone>)}</div>;
const GROUPS: { name: string; pages: Page[] }[] = [
  { name: "Foundations", pages: [{ id: "colour", title: "Colour", lead: "Neutral ground, and one accent you choose.", C: () => null }, { id: "type", title: "Type", lead: "Five sizes and two families.", C: Type }, { id: "space", title: "Space", lead: "Distance shows what belongs together.", C: Space }, { id: "motion", title: "Motion", lead: "Movement explains what changed, then stops.", C: Motion }, { id: "art", title: "Icons and art", lead: "Line and duotone icons, and objects with weight.", C: Assets }] },
  { name: "Core", pages: [{ id: "actions", title: "Actions", lead: "Buttons, and the ways to be sure someone meant it.", C: Actions }, { id: "inputs", title: "Inputs", lead: "Everything you type, tick or choose.", C: Inputs }, { id: "pickers", title: "Pickers", lead: "Amounts, dates and times by feel.", C: Pickers }, { id: "keypads", title: "Keypads", lead: "For when the phone's keyboard is the wrong tool.", C: Keypads }, { id: "navigation", title: "Navigation", lead: "Where you are and what is next to you.", C: Navigation }, { id: "overlays", title: "Overlays", lead: "Sheets, menus, dialogs and messages.", C: Overlays }, { id: "feedback", title: "Feedback", lead: "Loading, empty, offline, failed and done.", C: Feedback }, { id: "display", title: "Display", lead: "Numbers, lists, tables and pictures.", C: Display }, { id: "charts", title: "Charts", lead: "Ten forms, all of them touchable.", C: Charts }] },
  { name: "Packs", pages: [{ id: "social", title: "Social and chat", lead: "Posts, threads, stories and conversations.", C: Social }, { id: "news", title: "News", lead: "Front pages, reading and live updates.", C: News }, { id: "money", title: "Money", lead: "Balances, cards, transfers and splitting.", C: Money }, { id: "school", title: "School", lead: "Timetables, quizzes, homework and marks.", C: School }, { id: "sport", title: "Sport", lead: "Scoring, tickets, podiums and auctions.", C: Sport }] },
  { name: "Whole screens", pages: [{ id: "apps", title: "Every kind of app", lead: "The same parts doing five other jobs.", C: phones([A.SocialFeed, A.MoneyHome, A.NewsFront, A.SchoolToday, A.ChatScreen, A.MoneySend, A.NewsArticle, A.SchoolLearn]) }, { id: "howzat", title: "Howzat", lead: "The academy app this started from.", C: phones([S.WelcomeScreen, S.HomeScreen, S.ScoringScreen, S.MatchesScreen, S.GhostScreen, S.LeaderScreen, S.RecordScreen, S.AuctionScreen, S.ScheduleScreen]) }] },
];
const PAGES = GROUPS.flatMap((g) => g.pages); const hash = () => location.hash.slice(1).split("/")[0] || "colour";
const saved = (k: string, d: string) => { try { return localStorage.getItem(k) ?? d; } catch { return d; } }; const keep = (k: string, v: string) => { try { localStorage.setItem(k, v); } catch { /* private window */ } };
type Mode = "lights" | "day"; const HOSTED: Record<string, Mode> = { dark: "lights", light: "day" };

export function App() {
  const [id, setId] = useState(hash); const [mode, setMode] = useState(() => saved("ds-mode", HOSTED[document.documentElement.dataset.theme ?? ""] ?? "lights") as Mode); const [accent, setAccent] = useState(() => saved("ds-accent", "amber")); const [cmd, setCmd] = useState(false); const [menu, setMenu] = useState(false);
  useEffect(() => { const f = () => { setId(hash()); scrollTo(0, 0); }; addEventListener("hashchange", f); const k = (e: KeyboardEvent) => { if ((e.ctrlKey || e.metaKey) && e.key === "k") { e.preventDefault(); setCmd((x) => !x); } }; addEventListener("keydown", k); return () => { removeEventListener("hashchange", f); removeEventListener("keydown", k); }; }, []);
  useLayoutEffect(() => { const r = document.documentElement; r.dataset.theme = mode; r.removeAttribute("style"); if (accent.startsWith("#")) Object.entries(U.accentVars({ hex: accent })).forEach(([k, v]) => r.style.setProperty(k, v)); else r.dataset.accent = accent; keep("ds-mode", mode); keep("ds-accent", accent); document.querySelector('meta[name="theme-color"]')?.setAttribute("content", getComputedStyle(r).getPropertyValue("--canvas")); }, [mode, accent]);
  // A page that hosts this one may write its own "light" or "dark" on the root.
  useEffect(() => { const r = document.documentElement; const o = new MutationObserver(() => { const m = HOSTED[r.dataset.theme ?? ""]; if (m) { r.dataset.theme = m; setMode(m); } }); o.observe(r, { attributes: true, attributeFilter: ["data-theme"] }); return () => o.disconnect(); }, []);
  const page = PAGES.find((p) => p.id === id) ?? PAGES[0]!; const go = (to: string) => { location.hash = to; setCmd(false); setMenu(false); };
  const nav: ReactNode = GROUPS.map((g) => <U.Col key={g.name} gap="tight"><span className="text-label text-ink3 pl-3">{g.name}</span><U.Sidebar label={g.name} value={page.id} onChange={go} items={g.pages.map((p) => ({ id: p.id, label: p.title }))} /></U.Col>);
  return (
    <U.Host><U.Toaster><div className="page"><aside><U.Line between className="pl-3"><b className="font-head font-semibold text-heading">Floodlight</b></U.Line>{nav}</aside>
      <main><header className="flex items-start gap-4 pb-8"><U.Col gap="snug" className="flex-1 min-w-0"><h1 className="text-title">{page.title}</h1><p className="text-ink2">{page.lead}</p></U.Col><U.Line gap="tight" className="shrink-0"><span className="menu-btn"><U.RoundButton icon={PanelLeft} label="All pages" onClick={() => setMenu(true)} /></span><span className="wide-only"><U.RoundButton icon={Search} label="Search" onClick={() => setCmd(true)} /></span><U.RoundButton icon={mode === "lights" ? Sun : Moon} label={mode === "lights" ? "Use the light side" : "Use the dark side"} onClick={() => setMode(mode === "lights" ? "day" : "lights")} /></U.Line></header>
        {page.id === "colour" ? <Colour {...{ accent, setAccent, mode }} /> : <page.C key={page.id} />}</main></div>
      <U.Sheet open={menu} onClose={() => setMenu(false)} title="All pages"><U.Col gap="block">{nav}</U.Col></U.Sheet>
      <U.Command open={cmd} onClose={() => setCmd(false)} placeholder="Find a page or accent" groups={[...GROUPS.map((g) => ({ heading: g.name, items: g.pages.map((p) => ({ label: p.title, onSelect: () => go(p.id) })) })), { heading: "Accent", items: U.ACCENTS.map((p) => ({ label: p.name, lead: <i style={{ width: 16, height: 16, borderRadius: 99, background: p.hex, border: "1px solid var(--line)" }} />, onSelect: () => { setAccent(p.id); setCmd(false); } })) }]} />
    </U.Toaster></U.Host>
  );
}
