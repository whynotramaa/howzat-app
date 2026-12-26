import Dexie, { type EntityTable, liveQuery } from "dexie";
import { useEffect, useState } from "react";
import type { Event } from "./gen/engine";
import type { View } from "./gen/matches";

export type Waiting = "waiting" | "stuck";

export type Parcel = {
  order: number;
  id: string;
  lane: string;
  label: string;
  method: string;
  path: string;
  body?: unknown;
  blob?: Blob;
  refresh: string[];
  at: string;
  state: Waiting;
  problem: string;
};

export type Entry = {
  id: string;
  match_id: string;
  seq: number;
  event: Event;
  state: Waiting;
  problem: string;
};

export type Game = {
  id: string;
  view: View;
  events: Event[];
  epoch: number;
  opened_at: string;
};

export type Clip = {
  id: string;
  academy_id: string;
  about: string;
  private: boolean;
  duration_ms: number;
  recorded_at: string;
  blob: Blob;
};

type Pair = { key: string; value: unknown };

export const db = new Dexie("howzat") as Dexie & {
  pairs: EntityTable<Pair, "key">;
  parcels: EntityTable<Parcel, "order">;
  entries: EntityTable<Entry, "id">;
  games: EntityTable<Game, "id">;
  clips: EntityTable<Clip, "id">;
};

db.version(1).stores({
  pairs: "key",
  parcels: "++order, id, lane, state",
  entries: "id, [match_id+seq], state",
  games: "id",
  clips: "id, academy_id",
});

export async function recall<T>(key: string): Promise<T | undefined> {
  return (await db.pairs.get(key))?.value as T | undefined;
}

export const keep = (key: string, value: unknown) => db.pairs.put({ key, value });

export function useLocal<T>(ask: () => Promise<T>, first: T, key = ""): T {
  const [value, setValue] = useState<{ key: string; value: T }>({ key, value: first });
  useEffect(() => {
    const watching = liveQuery(ask).subscribe((next) => setValue({ key, value: next }));
    return () => watching.unsubscribe();
  }, [key]);
  return value.key === key ? value.value : first;
}
