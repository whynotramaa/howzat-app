import { useEffect } from "react";
import { useParam } from "../../app/params";
import { useAwake } from "../../lib/awake";
import { t } from "../../strings.en";
import { Badge, Loaded } from "../../ui/layout";
import { LotBoard } from "./lot";
import { useAuction } from "./sale";

export function AuctionScreen() {
  const { auction, connected } = useAuction(`/public/auctions/${useParam("token")}`, true);
  const title = auction.data?.tournament;
  useAwake();
  useEffect(() => {
    document.title = title ?? t.auction.title;
  }, [title]);
  return (
    <main>
      <Loaded from={auction}>
        {(view) => (
          <LotBoard view={view} big>
            <div className="hz-row hz-between gap-2 text-muted">
              <b>{view.tournament}</b>
              {!connected && (
                <Badge tone="warn" icon="WifiOff">
                  {t.match.reconnecting}
                </Badge>
              )}
            </div>
          </LotBoard>
        )}
      </Loaded>
    </main>
  );
}
