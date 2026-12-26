import {
  createRootRoute,
  createRoute,
  createRouter,
  lazyRouteComponent,
  Outlet,
} from "@tanstack/react-router";
import { t } from "../strings.en";
import { Empty, Page } from "../ui/layout";
import { Toaster } from "../ui/toast";
import { SignedIn } from "./session";
import { Shell } from "./shell";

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
    <Page title={t.states.missing} back="/" heading={null}>
      <Empty icon="Search" title={t.states.missing}>
        {t.states.missingHelp}
      </Empty>
    </Page>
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

const entry = () => import("../features/entry/sign-in");
const links = () => import("../features/entry/links");
const legal = () => import("../features/entry/legal");
const welcome = () => import("../features/onboarding/welcome");
const settings = () => import("../features/settings/settings");
const syncing = () => import("../features/settings/sync");
const home = () => import("../features/home/home");

const routes = root.addChildren([
  open("/sign-in", entry, "SignIn"),
  open("/sign-up", entry, "SignUp"),
  open("/forgot", entry, "Forgot"),
  open("/reset", entry, "Reset"),
  open("/consent/$token", links, "Consent"),
  open("/privacy", legal, "Privacy"),
  open("/terms", legal, "Terms"),
  signedIn.addChildren([
    linked("/invite/$token", links, "Invite"),
    inside.addChildren([
      tabbed("/", home, "Home"),
      tabbed("/settings", settings, "Settings"),
      tabbed("/settings/profile", settings, "Profile"),
      tabbed("/settings/notifications", settings, "Notifications"),
      tabbed("/settings/data", settings, "YourData"),
      tabbed("/settings/report", settings, "Report"),
      tabbed("/settings/about", settings, "About"),
      tabbed("/settings/sync", syncing, "SyncScreen"),
    ]),
    focus.addChildren([
      alone("/welcome", welcome, "Welcome"),
      alone("/join", links, "Join"),
      alone("/join/$code", links, "Join"),
    ]),
  ]),
]);

export const router = createRouter({
  routeTree: routes,
  defaultPreload: "intent",
  scrollRestoration: true,
});
