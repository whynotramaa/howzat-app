import { useCallback, useEffect, useRef, useState } from "react";
import { flushSync } from "react-dom";
import { newId } from "../lib/id";
import { request, Unreachable } from "./client";
import { db, type Game, useLocal } from "./db";
import { deviceId } from "./device";
import { type Checked, LocalMatch } from "./engine";
import type { Event, HistoryItem, Snapshot } from "./gen/engine";
import type { HistoryRow, LiveMatch, View } from "./gen/matches";
import { nudge } from "./outbox";
import { useStream } from "./stream";

export type Draft = { type: string; payload: unknown; at?: Date };

export type Playing = {
  view: View;
  snapshot: Snapshot;
  epoch: number;
  record: (draft: Draft) => Promise<string>;
  undo: () => Promise<string>;
  amend: (target: string, draft: Draft) => Promise<string>;
  check: (drafts: Draft[]) => Checked[];
  history: () => HistoryItem[];
};

const lasting = Number.POSITIVE_INFINITY;

const unsent = (match: string) =>
  db.entries.where("[match_id+seq]").between([match, 0], [match, lasting]).sortBy("seq");

async function fetchGame(id: string): Promise<Game> {
  const view = await request<View>(`/matches/${id}`);
  const rows = await request<HistoryRow[]>(`/matches/${id}/history`);
  const { epoch } = view.live;
  const game = {
    id,
    view,
    events: rows.map((row) => row.event),
    epoch,
    opened_at: new Date().toISOString(),
  };
  await db.games.put(game);
  return game;
}

export async function loadGame(id: string): Promise<Game> {
  try {
    return await fetchGame(id);
  } catch (error) {
    const saved = await db.games.get(id);
    if (saved && error instanceof Unreachable) return saved;
    throw error;
  }
}

async function openGame(game: Game): Promise<LocalMatch> {
  const known = new Set(game.events.map((event) => event.id));
  const mine = (await unsent(game.id))
    .map((entry) => entry.event)
    .filter((event) => event.epoch >= game.epoch && !known.has(event.id));
  return LocalMatch.open(game.view.setup, [...game.events, ...mine]);
}

export function useGame(id: string) {
  const [playing, setPlaying] = useState<Playing>();
  const [error, setError] = useState<unknown>();
  const [turn, setTurn] = useState(0);
  const [live, setLive] = useState(0);
  const saved = useLocal(async () => (await db.games.get(id))?.epoch ?? 0, 0, id);
  const local = useRef<LocalMatch>(undefined);
  const reload = useCallback(() => setTurn((n) => n + 1), []);

  useStream(`/matches/${id}/stream`, (data) => setLive((JSON.parse(data) as LiveMatch).epoch));

  useEffect(() => {
    let gone = false;
    void (async () => {
      try {
        const game = await loadGame(id);
        const device = await deviceId();
        const match = await openGame(game);
        if (gone) return match.close();
        local.current?.close();
        local.current = match;
        setError(undefined);
        const show = (snapshot: Snapshot) =>
          flushSync(() => setPlaying((p) => p && { ...p, snapshot }));
        setPlaying(play(match, game, device, show));
      } catch (problem) {
        if (!gone) setError(problem);
      }
    })();
    return () => {
      gone = true;
    };
  }, [id, turn]);

  useEffect(
    () => () => {
      local.current?.close();
      local.current = undefined;
    },
    [],
  );

  const epoch = Math.max(saved, live);
  return { playing, error, reload, lost: playing !== undefined && epoch > playing.epoch };
}

function play(
  match: LocalMatch,
  game: Game,
  device: string,
  show: (snapshot: Snapshot) => void,
): Playing {
  const make = ({ type, payload, at }: Draft): Event => ({
    id: newId(),
    match_id: game.id,
    seq: match.snapshot.seq + 1,
    epoch: game.epoch,
    type,
    version: 1,
    payload,
    occurred_at: (at ?? new Date()).toISOString(),
    device_id: device,
  });
  const record = async (draft: Draft) => {
    const event = make(draft);
    match.append(event);
    show(match.snapshot);
    await db.entries.add({
      id: event.id,
      match_id: game.id,
      seq: event.seq,
      event,
      state: "waiting",
      problem: "",
    });
    nudge();
    return event.id;
  };
  return {
    view: game.view,
    snapshot: match.snapshot,
    epoch: game.epoch,
    record,
    undo: () => record({ type: "core.void", payload: { target: match.snapshot.undo_id } }),
    amend: (target, { type, payload }) =>
      record({ type: "core.amend", payload: { target, type, payload } }),
    check: (drafts) => match.check(drafts.map(make)),
    history: () => match.history(),
  };
}
