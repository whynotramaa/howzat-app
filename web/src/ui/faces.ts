import { createAvatarDataUri } from "inkfolk";
import { useLayoutEffect } from "react";
import { createStore, useStore } from "../lib/store";

type Lineup = { sport: string; roles: Record<string, string> };

const portraits = import.meta.glob<string>("../../../design/avatars/art/*/*.webp", {
  eager: true,
  import: "default",
  query: "?url&no-inline",
});

const drawn: Record<string, Record<string, string[]>> = {};
for (const [path, url] of Object.entries(portraits).sort(([a], [b]) => a.localeCompare(b))) {
  const [, sport = "", role = ""] = path.match(/art\/(\w+)\/(\w+)-\d+\.webp$/) ?? [];
  drawn[sport] ??= {};
  drawn[sport][role] ??= [];
  drawn[sport][role].push(url);
}

const lineup = createStore<Lineup>({ sport: "", roles: {} });
const sketches = new Map<string, string>();
const cuts = ["crop", "curls", "coils", "spiky", "afro", "mohawk", "beanie", "bald"] as const;

function hashOf(text: string): number {
  let hash = 2166136261;
  for (const letter of text) hash = Math.imul(hash ^ letter.charCodeAt(0), 16777619) >>> 0;
  hash = Math.imul(hash ^ (hash >>> 15), 2246822507) >>> 0;
  return (hash ^ (hash >>> 13)) >>> 0;
}

function sketchOf(seed: string): string {
  let face = sketches.get(seed);
  if (!face) {
    const hash = hashOf(seed);
    face = createAvatarDataUri({
      style: "folk",
      seed,
      size: 96,
      shape: "circle",
      motion: false,
      traits: {
        gender: "masculine",
        hair: cuts[hash % cuts.length] ?? "crop",
        extra: hash % 7 === 0 ? "headphones" : "none",
      },
    });
    sketches.set(seed, face);
  }
  return face;
}

export const setLineup = (sport: string, roles: Record<string, string>) =>
  lineup.set({ sport, roles });

export const useLineup = () => useStore(lineup);

type Cast = { sport: string; players: { id: string; role?: string }[] };

export function useCast(cast?: Cast) {
  useLayoutEffect(() => {
    if (cast)
      setLineup(cast.sport, Object.fromEntries(cast.players.map((p) => [p.id, p.role ?? ""])));
  }, [cast]);
}

export function faceOf(id: string): string {
  const { sport, roles } = lineup.get();
  const sets = drawn[sport];
  if (!sets) return sketchOf(id);
  const choices = sets[roles[id] ?? ""] ?? Object.values(sets).flat();
  return choices[hashOf(id) % choices.length] ?? sketchOf(id);
}
