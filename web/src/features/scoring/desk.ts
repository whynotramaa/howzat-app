import type { Crest } from "../../data/gen/api";
import type { Event, Player, Snapshot } from "../../data/gen/engine";

export type Side = {
  id: string;
  name: string;
  crest?: Crest;
  players: Player[];
};

export type Desk<S> = {
  sport: string;
  state: S;
  snapshot: Snapshot;
  sides: [Side, Side];
  face: (player: string) => string;
  short: (player: string) => string;
  enter: (type: string, payload: unknown, at?: Date) => Promise<string | undefined>;
  problems: (type: string, payloads: unknown[]) => string[];
  lastOf: (type: string) => { id: string; payload: unknown } | undefined;
  amend: (target: string, type: string, payload: unknown) => Promise<string | undefined>;
  fixing?: Event;
  stopFixing: () => void;
};

export type PanelProps<S> = { desk: Desk<S>; close: () => void };

export function shortNames(players: Player[]): Map<string, string> {
  const first = (name: string) => name.trim().split(/\s+/)[0] ?? name;
  const seen = new Map<string, number>();
  for (const p of players) seen.set(first(p.name), (seen.get(first(p.name)) ?? 0) + 1);
  return new Map(
    players.map((p) => {
      const [one = p.name, two] = p.name.trim().split(/\s+/);
      return [p.id, two && (seen.get(one) ?? 0) > 1 ? `${one} ${two[0]}` : one];
    }),
  );
}
