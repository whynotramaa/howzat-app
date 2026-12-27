import { useQuery } from "@tanstack/react-query";
import { Navigate, Outlet, useLocation } from "@tanstack/react-router";
import { createContext, type ReactNode, useContext, useEffect } from "react";
import type { Me, MyAcademy } from "../data/gen/identity";
import { signedOut } from "../data/problems";
import { read } from "../data/queries";
import { paintBars } from "../lib/phone";
import { createStore, useStore } from "../lib/store";
import { contrast, inkOn } from "../ui/brand";
import { Loaded } from "../ui/layout";
import { opened } from "./opening";

export type Side = "player" | "coach" | "head";
export type Place = { key: string; side: Side; academy?: MyAcademy };

const placeKey = "howzat-place";
const themeKey = "howzat-theme";
const chosen = createStore(localStorage.getItem(placeKey) ?? "");

export function choosePlace(key: string) {
  localStorage.setItem(placeKey, key);
  chosen.set(key);
}

export function placesOf(me: Me): Place[] {
  const places = me.academies.flatMap((academy) => {
    const sides: Side[] = [];
    if (academy.roles.includes("head")) sides.push("head");
    else if (academy.roles.includes("coach")) sides.push("coach");
    if (academy.roles.includes("player")) sides.push("player");
    return sides.map((side) => ({ key: `${academy.id}/${side}`, side, academy }));
  });
  return places.length > 0 ? places : [{ key: "solo", side: "player" }];
}

const MeContext = createContext<Me | undefined>(undefined);

export function useMe(): Me {
  const me = useContext(MeContext);
  if (!me) throw new Error("no signed-in person");
  return me;
}

export function usePlace(): Place {
  const me = useMe();
  const key = useStore(chosen);
  const places = placesOf(me);
  return places.find((place) => place.key === key) ?? (places[0] as Place);
}

export function useAcademy(): MyAcademy & { path: string } {
  const { academy } = usePlace();
  if (!academy) throw new Error("no academy here");
  return { ...academy, path: `/academies/${academy.id}` };
}

export const useSport = () => {
  const me = useMe();
  const { academy } = usePlace();
  return academy?.sport ?? me.sports[0]?.sport ?? "cricket";
};

const nightPaper = "#08090B";

function lighten(hex: string): string {
  let color = hex;
  while (contrast(color, nightPaper) < 4.5)
    color = `#${[1, 3, 5]
      .map((i) => {
        const part = Number.parseInt(color.slice(i, i + 2), 16);
        return Math.min(255, Math.round(part + (255 - part) * 0.12) + 1)
          .toString(16)
          .padStart(2, "0");
      })
      .join("")}`;
  return color;
}

export function useTheme(theme: string, accent = "") {
  useEffect(() => {
    const root = document.documentElement;
    if (theme === "light" || theme === "dark") root.dataset.theme = theme;
    else delete root.dataset.theme;
    localStorage.setItem(themeKey, theme);
    const color = accent && (theme === "dark" ? lighten(accent) : accent);
    const parts = {
      "--accent": color,
      "--on-accent": color && inkOn(color),
      "--accent-soft": color && `color-mix(in oklab, ${color} 14%, var(--surface))`,
    };
    for (const [name, value] of Object.entries(parts))
      if (value) root.style.setProperty(name, value);
      else root.style.removeProperty(name);
    const paper = getComputedStyle(root).getPropertyValue("--paper").trim();
    void opened.then(() => paintBars(paper));
  }, [theme, accent]);
}

export const savedTheme = () => localStorage.getItem(themeKey) ?? "";

const outside = new Set(["/start", "/sign-in"]);

export function SignedIn({ children = <Outlet /> }: { children?: ReactNode }) {
  const me = useQuery(read<Me>("/me"));
  const { href, pathname } = useLocation();
  if (outside.has(pathname)) return null;
  if (signedOut(me.error) && !me.isFetching)
    return <Navigate to="/start" search={href === "/" ? {} : { next: href }} replace />;
  if (!me.data)
    return (
      <main className="p-4">
        <Loaded from={me}>{() => null}</Loaded>
      </main>
    );
  return <MeContext value={me.data}>{children}</MeContext>;
}
