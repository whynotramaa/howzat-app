import { useQuery, useQueryClient } from "@tanstack/react-query";
import { lazy, Suspense } from "react";
import { useParam } from "../../app/params";
import { PublicPage } from "../../app/public";
import type { LiveMatch } from "../../data/gen/matches";
import { keyOf, read } from "../../data/queries";
import { useStream } from "../../data/stream";
import { t } from "../../strings.en";
import { Badge, Loaded } from "../../ui/layout";
import { MatchTitle } from "./bits";
import { LiveBoard, ScoreTop } from "./board";

const StoryView = lazy(() => import("../analysis/story").then((m) => ({ default: m.StoryView })));

export function PublicMatch() {
  const token = useParam("token");
  const path = `/public/matches/${token}`;
  const client = useQueryClient();
  const match = useQuery(read<LiveMatch>(path, true));
  const connected = useStream(
    match.data ? `${path}/stream` : undefined,
    (data) => {
      const next = JSON.parse(data) as LiveMatch;
      client.setQueryData<LiveMatch>(keyOf(path), (old) =>
        old && old.seq > next.seq && old.epoch >= next.epoch ? old : next,
      );
    },
    true,
  );
  return (
    <PublicPage sky="ember" title={match.data?.title ?? t.match.one}>
      <Loaded from={match}>
        {(live) => (
          <>
            <MatchTitle live={live} small />
            <ScoreTop live={live} />
            {live.status === "live" && !connected && (
              <Badge tone="warn" icon="WifiOff">
                {t.match.reconnecting}
              </Badge>
            )}
            <LiveBoard live={live} />
            {live.sport === "cricket" && live.seq > 0 && (
              <Suspense>
                <StoryView path={path} live={live} open />
              </Suspense>
            )}
          </>
        )}
      </Loaded>
    </PublicPage>
  );
}
