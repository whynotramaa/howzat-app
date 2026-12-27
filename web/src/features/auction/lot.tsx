import type { ReactNode } from "react";
import type { AuctionView } from "../../data/gen/tournaments";
import { grouped } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar, Crest, Odometer } from "../../ui/brand";
import { Badge } from "../../ui/layout";
import { crestOf } from "../matches/bits";
import { faceSeed } from "../tournaments/cup";
import { type Purse, pursesOf, untouched } from "./sale";

const Face = ({ team }: { team: Purse }) => (
  <span className="hz-row gap-2 min-w-0">
    <Crest name={team.name} crest={crestOf(team.crest)} size="sm" />
    <b className="hz-trunc">{team.name}</b>
  </span>
);

const noteOf = (team: Purse, bid?: number) => {
  if (team.leads) return t.auction.leading;
  if (team.full) return t.auction.full;
  if (bid !== undefined && bid > team.most) return t.auction.atLimit;
  return bid === undefined ? t.count.players(team.squad.length) : t.auction.bid(grouped(bid));
};

function PurseCard({
  team,
  bid,
  onBid,
}: {
  team: Purse;
  bid?: number;
  onBid?: (team: Purse) => void;
}) {
  const inside = (
    <>
      <Face team={team} />
      <span className="block mt-2">
        <b className="hz-num">{grouped(team.left)}</b>{" "}
        <span className="text-muted">{t.auction.purseLeft}</span>
      </span>
      <span className="block text-muted">{noteOf(team, bid)}</span>
    </>
  );
  const look = `hz-card${team.leads ? " leads" : ""}`;
  if (!onBid) return <div className={look}>{inside}</div>;
  return (
    <button
      type="button"
      className={`${look} tap${bid === undefined ? " idle" : ""}`}
      disabled={bid === undefined || team.leads || team.full || bid > team.most}
      onClick={() => onBid(team)}
    >
      {inside}
    </button>
  );
}

const stillToCome = ({ state }: AuctionView) => state.queue.length + (state.player ? 1 : 0);

function waiting({ state, status }: AuctionView): string {
  if (status === "draft") return t.auction.notStarted;
  if (status === "finished") return t.auction.over;
  if (state.queue.length > 0) return untouched(state) ? t.auction.ready : t.auction.nextUp;
  return state.passed.length > 0 ? t.auction.roundOver(state.passed.length) : t.auction.allDone;
}

export function LotBoard({
  view,
  bid,
  onBid,
  title,
  children,
}: {
  view: AuctionView;
  bid?: number;
  onBid?: (team: Purse) => void;
  title?: ReactNode;
  children?: ReactNode;
}) {
  const { state, settings, players } = view;
  const player = players.find((p) => p.id === state.player);
  const purses = pursesOf(view);
  const leader = purses.find((team) => team.leads);
  const price = leader ? state.price : settings.base;
  return (
    <section className={`hz-lot${title ? " big" : ""}`} data-theme="dark">
      {title}
      <div className="hz-row hz-between gap-2 flex-wrap">
        {view.status === "live" ? (
          <Badge tone="live">{t.auction.left(stillToCome(view))}</Badge>
        ) : (
          <Badge tone={view.status === "paused" ? "warn" : "plain"}>
            {t.auction.status[view.status]}
          </Badge>
        )}
        <span className="note text-muted">
          {[state.round > 1 && t.auction.round(state.round), t.auction.base(grouped(settings.base))]
            .filter(Boolean)
            .join(", ")}
        </span>
      </div>
      <div className="hz-row flex-wrap gap-6 my-5" aria-live="polite">
        {player ? (
          <>
            <Avatar id={faceSeed(player)} size="xl" />
            <div className="hz-grow min-w-0">
              <h2 className="who m-0 wrap-anywhere">{player.name}</h2>
              <p className="note text-muted mt-1 mb-3">
                {[t.roles[player.role], player.tier].filter(Boolean).join(", ")}
              </p>
              <div className="price">
                <Odometer value={grouped(price)} />
              </div>
              <div className="hz-row gap-2 mt-3 min-h-9">
                {leader ? (
                  <>
                    <Face team={leader} />
                    <span className="note text-muted">{t.auction.leads}</span>
                  </>
                ) : (
                  <span className="note text-muted">{t.auction.noBid}</span>
                )}
              </div>
            </div>
          </>
        ) : (
          <h2 className="who m-0">{waiting(view)}</h2>
        )}
      </div>
      <div className="teams">
        {purses.map((team) => (
          <PurseCard key={team.id} team={team} bid={bid} onBid={onBid} />
        ))}
      </div>
      {children}
    </section>
  );
}
