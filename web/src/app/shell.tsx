import { useQuery } from "@tanstack/react-query";
import { Link, Navigate, Outlet, useLocation } from "@tanstack/react-router";
import { useEffect, useLayoutEffect } from "react";
import type { Crest as CrestSpec } from "../data/gen/api";
import type { Me } from "../data/gen/identity";
import { read, send, useSave } from "../data/queries";
import { useCoaching } from "../features/record/use-coaching";
import { useStore } from "../lib/store";
import { t } from "../strings.en";
import { Crest } from "../ui/brand";
import { setLineup } from "../ui/faces";
import { Glide } from "../ui/glide";
import { Icon, type IconName } from "../ui/icon";
import { useAppInfo } from "./info";
import { choosePlace, placesOf, type Side, useMe, usePlace, useSport, useTheme } from "./session";
import { sidesFor, spoken } from "./sides";
import { stopViewing, viewing } from "./viewing";

type Tab = { to: string; icon: IconName; label: string; unread?: boolean };

const home = (side: Side): Tab =>
  side === "player"
    ? { to: "/", icon: "House", label: t.nav.home }
    : { to: "/", icon: "Calendar", label: t.nav.today };

const matches: Tab = { to: "/matches", icon: "Trophy", label: t.nav.matches };
const inbox: Tab = { to: "/inbox", icon: "Inbox", label: t.nav.inbox, unread: true };
const squad: Tab = { to: "/squad", icon: "Users", label: t.nav.squad };
const record: Tab = { to: "/record", icon: "Mic", label: t.nav.record };

const tabs: Record<Side, Tab[]> = {
  player: [
    home("player"),
    matches,
    { to: "/progress", icon: "TrendingUp", label: t.nav.progress },
    inbox,
  ],
  coach: [home("coach"), squad, record, matches, inbox],
  head: [
    home("head"),
    squad,
    record,
    matches,
    { to: "/academy", icon: "Shield", label: t.nav.academy },
  ],
};

const extras: Record<Side, Tab[]> = {
  player: [
    { to: "/schedule", icon: "Calendar", label: t.nav.schedule },
    { to: "/tournaments", icon: "Podium", label: t.nav.tournaments },
  ],
  coach: [
    { to: "/schedule", icon: "Calendar", label: t.nav.schedule },
    { to: "/tournaments", icon: "Podium", label: t.nav.tournaments },
  ],
  head: [
    { to: "/schedule", icon: "Calendar", label: t.nav.schedule },
    { to: "/tournaments", icon: "Podium", label: t.nav.tournaments },
    inbox,
  ],
};

const under = (path: string, to: string) =>
  to === "/" ? path === "/" : path === to || path.startsWith(`${to}/`);

function Count({ n }: { n: number }) {
  return n > 0 ? <span className="hz-count n">{n > 99 ? "99+" : n}</span> : null;
}

function Dock({ side, unread }: { side: Side; unread: number }) {
  const { pathname } = useLocation();
  const { live } = useCoaching();
  const shown = tabs[side].filter((tab) => live || tab !== record);
  const current = shown.find((tab) => under(pathname, tab.to));
  return (
    <div className="hz-dock">
      <nav className="hz-tabbar" aria-label={t.nav.main}>
        <Glide at={current?.to} />
        {shown.map((tab) => (
          <Link
            key={tab.to}
            to={tab.to}
            className={tab === record ? "rec" : ""}
            aria-current={tab === current ? "page" : undefined}
            aria-label={tab === record ? tab.label : undefined}
          >
            <Icon name={tab.icon} />
            {tab !== record && <span className="nm">{tab.label}</span>}
            {tab.unread && <Count n={unread} />}
          </Link>
        ))}
      </nav>
    </div>
  );
}

function SideNav({
  side,
  unread,
  name,
  crest,
}: {
  side: Side;
  unread: number;
  name?: string;
  crest?: CrestSpec;
}) {
  const { pathname } = useLocation();
  const { live } = useCoaching();
  const links = [
    ...tabs[side].filter((tab) => live || tab !== record),
    ...extras[side],
    { to: "/settings", icon: "Settings", label: t.nav.settings } as Tab,
  ];
  return (
    <nav className="hz-side" aria-label={t.nav.main}>
      <div className="hz-row p-3 mb-2">
        <Crest name={name ?? t.common.app} crest={crest} size="sm" />
        <b className="hz-trunc">{name ?? t.common.app}</b>
      </div>
      {links.map((tab) => (
        <Link
          key={tab.to}
          to={tab.to}
          className="hz-item"
          aria-current={under(pathname, tab.to) ? "page" : undefined}
        >
          <Icon name={tab.icon} />
          {tab.label}
          {tab.unread && (
            <span className="end">
              <Count n={unread} />
            </span>
          )}
        </Link>
      ))}
    </nav>
  );
}

function Notices({ me }: { me: Me }) {
  const seen = useStore(viewing);
  const stay = useSave(() => send("POST", "/me/keep"), { refresh: ["/me"] });
  return (
    <>
      {seen && (
        <div className="hz-demo view">
          {t.nav.viewing(seen.name)}
          <button type="button" className="hz-link" onClick={stopViewing}>
            {t.nav.stopViewing}
          </button>
        </div>
      )}
      {me.delete_after && !seen && (
        <div className="hz-demo">
          {t.nav.leaving}
          <button type="button" className="hz-link" onClick={() => stay.mutate()}>
            {t.nav.keepAccount}
          </button>
        </div>
      )}
    </>
  );
}

const waiting = (me: Me) => me.minor && me.consent !== "granted";

function useRightSide(me: Me, side: Side, path: string): boolean {
  const allowed = sidesFor(path);
  const wrong = Boolean(allowed && !allowed.includes(side));
  const other = wrong
    ? placesOf(me).find((place) => allowed?.includes(place.side))?.key
    : undefined;
  useEffect(() => {
    if (other) choosePlace(other);
  }, [other]);
  return !wrong || Boolean(other);
}

function useFaces(me: Me) {
  const { academy } = usePlace();
  const sport = useSport();
  const squad = useQuery({
    ...read<Record<string, string>>(`/academies/${academy?.id}/roles`),
    enabled: Boolean(academy),
  });
  const own = me.sports.find((s) => s.sport === sport)?.role ?? "";
  const id = me.person?.id ?? "";
  useLayoutEffect(
    () => setLineup(sport, { ...squad.data, [id]: own }),
    [sport, squad.data, id, own],
  );
}

export function Shell({ bare = false }: { bare?: boolean }) {
  const me = useMe();
  const { side, academy } = usePlace();
  const { pathname } = useLocation();
  const usual = side === "player" ? "dark" : "light";
  const arriving = (!me.onboarded && !me.read_only) || waiting(me);
  const info = useAppInfo();
  const fits =
    useRightSide(me, side, pathname) && !(info.data?.voice === false && spoken(pathname));
  useFaces(me);
  useTheme(arriving ? "light" : me.theme || usual, arriving ? "" : academy?.accent);
  if (arriving && pathname !== "/welcome") return <Navigate to="/welcome" replace />;
  if (arriving && !bare) return null;
  if (!fits) return <Navigate to="/" replace />;
  return (
    <>
      <Notices me={me} />
      <div className={`hz-shell${bare ? " bare" : ""}`}>
        {!bare && (
          <SideNav side={side} unread={me.unread} name={academy?.name} crest={academy?.crest} />
        )}
        <Outlet />
        {!bare && <Dock side={side} unread={me.unread} />}
      </div>
    </>
  );
}
