import { liveQuery } from "dexie";
import { newId } from "../lib/id";
import { createStore } from "../lib/store";
import { ApiError, call, request, Unreachable } from "./client";
import { db, type Entry, type Parcel } from "./db";
import type { EventsResult } from "./gen/matches";
import { explain } from "./problems";
import { refresh } from "./queries";

export type Sync = { waiting: number; stuck: number; sending: boolean };

const batch = 100;
const fastest = 2000;
const slowest = 15_000;

export const sync = createStore<Sync>({ waiting: 0, stuck: 0, sending: false });
let wait = fastest;
let timer: ReturnType<typeof setTimeout> | undefined;

type Outgoing = Pick<Parcel, "lane" | "label" | "method" | "path" | "refresh"> &
  Partial<Pick<Parcel, "body" | "blob" | "id">>;

export async function post(parcel: Outgoing) {
  await db.parcels.add({
    id: newId(),
    ...parcel,
    at: new Date().toISOString(),
    state: "waiting",
    problem: "",
  });
  nudge();
}

export async function replaceable(parcel: Outgoing) {
  await db.transaction("rw", db.parcels, async () => {
    const waiting = await db.parcels.where("lane").equals(parcel.lane).toArray();
    await db.parcels.bulkDelete(
      waiting
        .filter((p) => p.path === parcel.path && p.method === parcel.method)
        .map((p) => p.order),
    );
  });
  await post(parcel);
}

const temporary = (error: unknown) =>
  error instanceof Unreachable ||
  (error instanceof ApiError &&
    (error.status === 401 || error.status === 429 || error.status >= 500));

async function sendParcels(): Promise<void> {
  const blocked = new Set(
    (await db.parcels.where("state").equals("stuck").toArray()).map((p) => p.lane),
  );
  for (const parcel of await db.parcels.orderBy("order").toArray()) {
    if (blocked.has(parcel.lane)) continue;
    try {
      await call(parcel.path, {
        method: parcel.method,
        body: parcel.blob ?? parcel.body,
        key: parcel.blob ? undefined : parcel.id,
      });
      await db.parcels.delete(parcel.order);
      void refresh(...parcel.refresh);
    } catch (error) {
      if (temporary(error)) throw error;
      blocked.add(parcel.lane);
      await db.parcels.update(parcel.order, { state: "stuck", problem: explain(error) });
    }
  }
}

async function settle(match: string, sent: Entry[], result: EventsResult) {
  const stopped = result.stopped;
  const end = stopped ? sent.findIndex((e) => e.id === stopped.event_id) : sent.length;
  const done = sent.slice(0, Math.max(0, end));
  await db.transaction("rw", db.entries, db.games, async () => {
    const game = await db.games.get(match);
    if (game) {
      const accepted = done.filter((e) => e.event.epoch >= result.epoch).map((e) => e.event);
      const known = new Set(game.events.map((e) => e.id));
      await db.games.update(match, {
        epoch: result.epoch,
        events: [...game.events, ...accepted.filter((e) => !known.has(e.id))],
      });
    }
    await db.entries.bulkDelete(done.map((e) => e.id));
    if (stopped)
      await db.entries.update(stopped.event_id, { state: "stuck", problem: stopped.message });
  });
}

async function sendMatch(match: string): Promise<void> {
  for (;;) {
    const entries = await db.entries
      .where("[match_id+seq]")
      .between([match, 0], [match, Number.POSITIVE_INFINITY])
      .limit(batch)
      .toArray();
    const first = entries[0];
    if (!first || entries.some((e) => e.state === "stuck")) return;
    try {
      const result = await request<EventsResult>(`/matches/${match}/events`, {
        method: "POST",
        body: { device_id: first.event.device_id, events: entries.map((e) => e.event) },
      });
      await settle(match, entries, result);
      if (result.stopped) return;
      if (entries.length < batch) void refresh(`/matches/${match}`);
    } catch (error) {
      if (temporary(error)) throw error;
      await db.entries.update(first.id, { state: "stuck", problem: explain(error) });
      return;
    }
  }
}

async function sendAll() {
  await sendParcels();
  const matches = new Set((await db.entries.toArray()).map((e) => e.match_id));
  for (const match of matches) await sendMatch(match);
}

async function run() {
  if (!navigator.onLine) return;
  const now = sync.get();
  if (now.waiting + now.stuck > 0) sync.set({ ...now, sending: true });
  try {
    await sendAll();
    wait = fastest;
  } catch (error) {
    const after = error instanceof Unreachable ? error.retryAfter * 1000 : 0;
    clearTimeout(timer);
    timer = setTimeout(nudge, Math.max(after, wait));
    wait = Math.min(wait * 2, slowest);
  } finally {
    sync.set({ ...sync.get(), sending: false });
  }
}

let running = false;
let again = false;

export function nudge() {
  if (running) {
    again = true;
    return;
  }
  running = true;
  void navigator.locks
    .request("howzat-outbox", run)
    .catch(() => undefined)
    .finally(() => {
      running = false;
      if (again) {
        again = false;
        nudge();
      }
    });
}

export function startSync() {
  liveQuery(async () => {
    const parcels = await db.parcels.toArray();
    const entries = await db.entries.toArray();
    const all = [...parcels, ...entries];
    const stuck = all.filter((x) => x.state === "stuck").length;
    return { stuck, waiting: all.length - stuck };
  }).subscribe((count) => {
    const now = sync.get();
    if (count.waiting > 0 && now.waiting === 0) void navigator.storage?.persist?.();
    if (now.waiting !== count.waiting || now.stuck !== count.stuck) sync.set({ ...now, ...count });
  });
  window.addEventListener("online", () => {
    wait = fastest;
    nudge();
  });
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "visible") nudge();
  });
  nudge();
}

export async function retry(item: Parcel | Entry) {
  if ("order" in item) await db.parcels.update(item.order, { state: "waiting", problem: "" });
  else await db.entries.update(item.id, { state: "waiting", problem: "" });
  nudge();
}

export async function discardParcel(parcel: Parcel) {
  await db.parcels.delete(parcel.order);
  nudge();
}

export async function discardFrom(entry: Entry) {
  const later = await db.entries
    .where("[match_id+seq]")
    .between([entry.match_id, entry.seq], [entry.match_id, Number.POSITIVE_INFINITY])
    .primaryKeys();
  await db.entries.bulkDelete(later);
  nudge();
}
