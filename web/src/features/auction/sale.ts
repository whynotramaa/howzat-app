import { useQuery } from "@tanstack/react-query";
import type { AuctionPlayer, AuctionView } from "../../data/gen/tournaments";
import { read, refresh } from "../../data/queries";
import { useStream } from "../../data/stream";
import { byId } from "../tournaments/cup";

export function useAuction(path: string, open = false) {
  const auction = useQuery(read<AuctionView>(path, open));
  const connected = useStream(auction.data && `${path}/stream`, () => void refresh(path), open);
  return { auction, connected };
}

export const untouched = ({ round, passed, teams }: AuctionView["state"]) =>
  round <= 1 && passed.length === 0 && teams.every((team) => team.squad.length === 0);

export type Purse = {
  id: string;
  name: string;
  crest: unknown;
  left: number;
  most: number;
  squad: { player?: AuctionPlayer; price: number }[];
  leads: boolean;
  full: boolean;
};

export function pursesOf({ teams, players, settings, state }: AuctionView): Purse[] {
  const known = byId(players);
  const money = byId(state.teams);
  return teams.map(({ id, name, crest }) => {
    const { left = settings.purse, max_bid: most = 0, squad = [] } = money.get(id) ?? {};
    return {
      id,
      name,
      crest,
      left,
      most,
      squad: squad.map((p) => ({ player: known.get(p.player), price: p.price })),
      leads: state.leader === id,
      full: squad.length >= settings.max_squad,
    };
  });
}
