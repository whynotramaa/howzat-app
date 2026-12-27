import { useQuery, useQueryClient } from "@tanstack/react-query";
import { lazy, Suspense, useMemo, useState } from "react";
import { useParam } from "../../app/params";
import { PublicPage } from "../../app/public";
import type { Team } from "../../data/gen/engine";
import type { LiveMatch } from "../../data/gen/matches";
import { keyOf, read } from "../../data/queries";
import { useStream } from "../../data/stream";
import { t } from "../../strings.en";
import { Tabs } from "../../ui/controls";
import { useCast } from "../../ui/faces";
import { Badge, Loaded, Skeleton } from "../../ui/layout";
import { MatchTitle } from "./bits";
import { LiveBoard, ScoreTop } from "./board";

const Commentary = lazy(() => import("./commentary").then((m) => ({ default: m.Commentary })));
const LatestCall = lazy(() => import("./commentary").then((m) => ({ default: m.LatestCall })));
const StoryView = lazy(() => import("../analysis/story").then((m) => ({ default: m.StoryView })));

const cricketOn = (live: LiveMatch) => live.sport === "cricket" && live.seq > 0;

const castOf = (live: LiveMatch) => ({
  sport: live.sport,
  players: (live.snapshot?.state.lineups ?? []).flatMap((team: Team) => team.players),
});

type Part = "score" | "commentary" | "story";

function Parts({ path, live }: { path: string; live: LiveMatch }) {
  const [part, setPart] = useState<Part>("score");
  return (
    <>
      {live.status === "live" && (
        <Suspense>
          <LatestCall path={path} live={live} open />
        </Suspense>
      )}
      <Tabs
        label={t.match.parts}
        value={part}
        onChange={setPart}
        options={[
          { value: "score", label: t.match.scoreTab },
          { value: "commentary", label: t.match.commentaryTab },
          { value: "story", label: t.analysis.story },
        ]}
      />
      {part === "score" && <LiveBoard live={live} />}
      <Suspense fallback={<Skeleton />}>
        {part === "commentary" && <Commentary path={path} live={live} open />}
        {part === "story" && <StoryView path={path} live={live} open />}
      </Suspense>
    </>
  );
}

export function PublicMatch() {
  const token = useParam("token");
  const path = `/public/matches/${token}`;
  const client = useQueryClient();
  const match = useQuery(read<LiveMatch>(path, true));
  useCast(useMemo(() => match.data && castOf(match.data), [match.data]));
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
            {cricketOn(live) ? <Parts path={path} live={live} /> : <LiveBoard live={live} />}
          </>
        )}
      </Loaded>
    </PublicPage>
  );
}
