import {
  createRootRoute,
  createRoute,
  createRouter,
  lazyRouteComponent,
  Outlet,
} from "@tanstack/react-router";
import { t } from "../strings.en";
import { Button } from "../ui/controls";
import { Empty } from "../ui/layout";
import { Toaster } from "../ui/toast";
import { PublicPage } from "./public";
import { SignedIn } from "./session";
import { Shell } from "./shell";

const Broken = () => (
  <main>
    <Empty
      icon="CircleAlert"
      title={t.states.broken}
      action={<Button onClick={() => location.reload()}>{t.states.reload}</Button>}
    >
      {t.states.brokenHelp}
    </Empty>
  </main>
);

type Screens = Record<string, unknown>;

function lazy<M extends Screens>(load: () => Promise<M>, name: keyof M & string) {
  return lazyRouteComponent(load as () => Promise<Record<string, never>>, name);
}

const root = createRootRoute({
  component: () => (
    <>
      <Outlet />
      <Toaster />
    </>
  ),
  notFoundComponent: () => (
    <PublicPage title={t.states.missing}>
      <Empty icon="Search" title={t.states.missing}>
        {t.states.missingHelp}
      </Empty>
    </PublicPage>
  ),
});

const signedIn = createRoute({ getParentRoute: () => root, id: "signed-in", component: SignedIn });
const inside = createRoute({ getParentRoute: () => signedIn, id: "inside", component: Shell });
const focus = createRoute({
  getParentRoute: () => signedIn,
  id: "focus",
  component: () => <Shell bare />,
});

type Parent = typeof root | typeof signedIn | typeof inside | typeof focus;

function under<P extends Parent>(parent: P) {
  return <M extends Screens>(path: string, load: () => Promise<M>, name: keyof M & string) =>
    createRoute({
      getParentRoute: () => parent as typeof root,
      path,
      component: lazy(load, name),
    });
}

const open = under(root);
const linked = under(signedIn);
const tabbed = under(inside);
const alone = under(focus);

const start = () => import("../features/entry/start");
const signIn = () => import("../features/entry/sign-in");
const signUp = () => import("../features/entry/sign-up");
const forgot = () => import("../features/entry/forgot");
const links = () => import("../features/entry/links");
const legal = () => import("../features/entry/legal");
const welcome = () => import("../features/onboarding/welcome");
const settings = () => import("../features/settings/settings");
const syncing = () => import("../features/settings/sync");
const home = () => import("../features/home/home");
const schedule = () => import("../features/schedule/schedule");
const session = () => import("../features/schedule/session");
const plans = () => import("../features/schedule/plans");
const inbox = () => import("../features/inbox/inbox");
const notes = () => import("../features/notes/notes");
const record = () => import("../features/record/record");
const review = () => import("../features/record/review");
const squad = () => import("../features/squad/squad");
const person = () => import("../features/squad/person");
const analysis = () => import("../features/analysis/hub");
const compare = () => import("../features/squad/compare");
const progress = () => import("../features/progress/progress");
const matchList = () => import("../features/matches/list");
const match = () => import("../features/matches/match");
const matchForm = () => import("../features/matches/form");
const publicMatch = () => import("../features/matches/public");
const score = () => import("../features/scoring/score");
const cups = () => import("../features/tournaments/list");
const cupForm = () => import("../features/tournaments/form");
const cup = () => import("../features/tournaments/tournament");
const publicCup = () => import("../features/tournaments/public");
const auctionPlan = () => import("../features/auction/plan");
const auctionRoom = () => import("../features/auction/room");
const auctionScreen = () => import("../features/auction/screen");
const admin = () => import("../features/admin/admin");
const teams = () => import("../features/teams/teams");
const myReports = () => import("../features/reports/mine");
const reportCards = () => import("../features/reports/cards");
const myFees = () => import("../features/fees/mine");
const fees = () => import("../features/fees/office");
const academy = () => import("../features/academy/overview");
const requests = () => import("../features/academy/requests");
const batches = () => import("../features/academy/batches");
const students = () => import("../features/academy/students");
const coaches = () => import("../features/academy/coaches");
const timetable = () => import("../features/academy/timetable");
const office = () => import("../features/academy/office");

const routes = root.addChildren([
  open("/start", start, "Start"),
  open("/sign-in", signIn, "SignIn"),
  open("/sign-up", signUp, "SignUp"),
  open("/forgot", forgot, "Forgot"),
  open("/consent/$token", links, "Consent"),
  open("/privacy", legal, "Privacy"),
  open("/terms", legal, "Terms"),
  open("/m/$token", publicMatch, "PublicMatch"),
  open("/t/$token", publicCup, "PublicTournament"),
  open("/a/$token", auctionScreen, "AuctionScreen"),
  signedIn.addChildren([
    linked("/invite/$token", links, "Invite"),
    inside.addChildren([
      tabbed("/", home, "Home"),
      tabbed("/schedule", schedule, "Schedule"),
      tabbed("/schedule/new", session, "NewSession"),
      tabbed("/sessions/$session", session, "SessionScreen"),
      tabbed("/plans", plans, "Plans"),
      tabbed("/inbox", inbox, "Inbox"),
      tabbed("/announcements", inbox, "Announcements"),
      tabbed("/announcements/new", office, "Announce"),
      tabbed("/notes", notes, "Notes"),
      tabbed("/notes/review", review, "ReviewNotes"),
      tabbed("/record", record, "Record"),
      tabbed("/squad", squad, "Squad"),
      tabbed("/analysis", analysis, "AnalysisHub"),
      tabbed("/people/$person", person, "Person"),
      tabbed("/compare/$one/$two", compare, "Compare"),
      tabbed("/progress", progress, "Progress"),
      tabbed("/matches", matchList, "Matches"),
      tabbed("/matches/new", matchForm, "NewMatch"),
      tabbed("/matches/$match", match, "MatchScreen"),
      tabbed("/matches/$match/edit", matchForm, "EditMatch"),
      tabbed("/tournaments", cups, "Tournaments"),
      tabbed("/tournaments/new", cupForm, "NewTournament"),
      tabbed("/tournaments/$tournament", cup, "TournamentScreen"),
      tabbed("/tournaments/$tournament/edit", cupForm, "EditTournament"),
      tabbed("/tournaments/$tournament/auction", auctionPlan, "AuctionPlan"),
      tabbed("/teams", teams, "Teams"),
      tabbed("/teams/new", teams, "NewTeam"),
      tabbed("/teams/$team", teams, "Team"),
      tabbed("/reports", myReports, "MyReports"),
      tabbed("/reports/$report", myReports, "MyReport"),
      tabbed("/report-cards", reportCards, "ReportCards"),
      tabbed("/report-cards/$report", reportCards, "ReportCard"),
      tabbed("/fees", myFees, "MyFees"),
      tabbed("/fees/$fee", myFees, "MyFee"),
      tabbed("/academy", academy, "AcademyHome"),
      tabbed("/academy/requests", requests, "Requests"),
      tabbed("/academy/batches", batches, "Batches"),
      tabbed("/academy/grounds", batches, "Grounds"),
      tabbed("/academy/students", students, "Students"),
      tabbed("/academy/students/new", students, "NewStudent"),
      tabbed("/academy/students/$person", students, "EditStudent"),
      tabbed("/academy/import", students, "ImportStudents"),
      tabbed("/academy/coaches", coaches, "Coaches"),
      tabbed("/academy/timetable", timetable, "Timetable"),
      tabbed("/academy/fees", fees, "Fees"),
      tabbed("/academy/fees/plans", fees, "FeePlans"),
      tabbed("/academy/fees/$fee", fees, "Fee"),
      tabbed("/academy/branding", office, "Branding"),
      tabbed("/academy/exports", office, "Exports"),
      tabbed("/academy/audit", office, "Audit"),
      tabbed("/admin", admin, "Admin"),
      tabbed("/admin/academies/$academy", admin, "AdminAcademy"),
      tabbed("/settings", settings, "Settings"),
      tabbed("/settings/profile", settings, "Profile"),
      tabbed("/settings/notifications", settings, "Notifications"),
      tabbed("/settings/data", settings, "YourData"),
      tabbed("/settings/report", settings, "Report"),
      tabbed("/settings/about", settings, "About"),
      tabbed("/settings/sync", syncing, "SyncScreen"),
    ]),
    focus.addChildren([
      alone("/matches/$match/score", score, "Score"),
      alone("/matches/$match/take/$code", score, "TakeScoring"),
      alone("/auctions/$auction", auctionRoom, "AuctionRoom"),
      alone("/welcome", welcome, "Welcome"),
      alone("/join", links, "Join"),
      alone("/join/$code", links, "Join"),
    ]),
  ]),
]);

declare module "@tanstack/react-router" {
  interface HistoryState {
    email?: string;
  }
}

export const router = createRouter({
  routeTree: routes,
  defaultPreload: "intent",
  scrollRestoration: true,
  defaultErrorComponent: Broken,
});
