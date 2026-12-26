import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useParam } from "../../app/params";
import type { LiveMatch } from "../../data/gen/matches";
import { keyOf, read } from "../../data/queries";
import { useStream } from "../../data/stream";
import { t } from "../../strings.en";
import { Logo } from "../../ui/brand";
import { LinkButton } from "../../ui/controls";
import { Badge, Loaded, Page } from "../../ui/layout";
import { LiveBoard, ScoreTop } from "./board";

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
    <Page
      title={match.data?.title ?? t.match.one}
      heading={
        <div className="hz-row hz-between mb-5">
          <Logo />
          <LinkButton to="/" size="sm">
            {t.match.openApp}
          </LinkButton>
        </div>
      }
    >
      <Loaded from={match}>
        {(live) => (
          <>
            <h1 className="hz-h type-title-lg m-0">{live.title}</h1>
            <ScoreTop live={live} />
            {live.status === "live" && !connected && (
              <Badge tone="warn" icon="WifiOff">
                {t.match.reconnecting}
              </Badge>
            )}
            <LiveBoard live={live} />
          </>
        )}
      </Loaded>
    </Page>
  );
}
