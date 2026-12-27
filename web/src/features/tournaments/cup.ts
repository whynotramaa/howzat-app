import { useQuery } from "@tanstack/react-query";
import { useParam } from "../../app/params";
import { useAcademy } from "../../app/session";
import type { Player, Team, View } from "../../data/gen/tournaments";
import { keyOf, queryClient, read, refresh, send, useSave } from "../../data/queries";
import { useStream } from "../../data/stream";

export type Change = { method: "POST" | "PUT" | "DELETE"; to: string; body?: unknown };

export function useTournament() {
  const { path } = useAcademy();
  const at = `${path}/tournaments/${useParam("tournament")}`;
  const tournament = useQuery(read<View>(at));
  useStream(tournament.data && `${at}/stream`, () => void refresh(at));
  return { at, tournament };
}

export function useChange(at: string, options: { done?: string; after?: () => void } = {}) {
  return useSave(({ method, to, body }: Change) => send<View>(method, at + to, body), {
    done: options.done,
    refresh: [at.slice(0, at.lastIndexOf("/"))],
    after: (view) => {
      queryClient.setQueryData(keyOf(at), view);
      options.after?.();
    },
  });
}

export const making = (view: View) => view.status === "draft" || view.status === "teams";
export const isPlaying = (status: string) => status === "live" || status === "paused";

export const squadOf = (view: View, team: string) => view.players.filter((p) => p.team_id === team);

export const byId = <T extends { id: string }>(rows: T[]) => new Map(rows.map((r) => [r.id, r]));

export const teamsInput = (teams: Team[]) =>
  teams.map(({ id, name, crest, guest, captain }) => ({ id, name, crest, guest, captain }));

export const faceSeed = (player: Pick<Player, "id" | "person_id">) => player.person_id || player.id;
