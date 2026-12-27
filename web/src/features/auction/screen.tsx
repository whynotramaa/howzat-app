import { useEffect } from "react";
import { useParam } from "../../app/params";
import { useAwake } from "../../lib/awake";
import { t } from "../../strings.en";
import { useCast } from "../../ui/faces";
import { Badge, Loaded } from "../../ui/layout";
import { LotBoard } from "./lot";
import { useAuction } from "./sale";

export function AuctionScreen() {
  const { auction, connected } = useAuction(`/public/auctions/${useParam("token")}`, true);
  const title = auction.data?.tournament;
  useCast(auction.data);
  useAwake();
  useEffect(() => {
    document.title = title ?? t.auction.title;
  }, [title]);
  return (
    <main>
      <Loaded from={auction}>
        {(view) => (
          <LotBoard
            view={view}
            title={
              <div className="hz-row hz-between gap-2">
                <b className="cup">{view.tournament}</b>
                {!connected && (
                  <Badge tone="warn" icon="WifiOff">
                    {t.match.reconnecting}
                  </Badge>
                )}
              </div>
            }
          />
        )}
      </Loaded>
    </main>
  );
}
