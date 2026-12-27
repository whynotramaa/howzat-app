import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { usePlace } from "../../app/session";
import { answerMatch } from "../../data/answers";
import { request } from "../../data/client";
import { keyOf, read } from "../../data/queries";
import { t } from "../../strings.en";
import { Button, LinkButton, Segmented } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Empty, List, Loaded, Page, Row, Skeleton } from "../../ui/layout";
import { AnswerButtons } from "../schedule/answer";
import { MatchCard, type MatchRow, MatchTicket } from "./bits";

const pageSize = 50;

function Coming({ path, mine }: { path: string; mine: boolean }) {
  const matches = useQuery(read<MatchRow[]>(path));
  return (
    <Loaded from={matches}>
      {(rows) =>
        rows.length === 0 ? (
          <Empty
            icon="Trophy"
            title={t.match.noneComing}
            action={
              <LinkButton to="/matches/new" kind="primary" icon="Plus">
                {t.match.add}
              </LinkButton>
            }
          >
            {t.match.noneComingHelp}
          </Empty>
        ) : (
          <div className="hz-col gap-4">
            {rows.map((match) =>
              mine && match.academy_id && ["draft", "ready"].includes(match.status) ? (
                <MatchTicket key={match.id} match={match}>
                  <AnswerButtons
                    answer={match.answer}
                    onAnswer={(answer) => answerMatch(match.id, answer)}
                  />
                </MatchTicket>
              ) : (
                <MatchCard key={match.id} match={match} />
              ),
            )}
          </div>
        )
      }
    </Loaded>
  );
}

function Past({ path }: { path: string }) {
  const matches = useInfiniteQuery({
    queryKey: [...keyOf(path), "past"],
    queryFn: ({ pageParam }) =>
      request<MatchRow[]>(`${path}?${new URLSearchParams({ past: "1", ...pageParam })}`),
    initialPageParam: {},
    getNextPageParam: (last) => {
      const oldest = last[pageSize - 1];
      return oldest && { before: oldest.starts_at, before_id: oldest.id };
    },
  });
  if (matches.isPending) return <Skeleton rows={4} />;
  const rows = matches.data?.pages.flat() ?? [];
  if (rows.length === 0) return <Empty icon="Trophy" title={t.match.nonePast} />;
  return (
    <>
      <div className="hz-col gap-4">
        {rows.map((match) => (
          <MatchCard key={match.id} match={match} />
        ))}
      </div>
      {matches.hasNextPage && (
        <Button full busy={matches.isFetchingNextPage} onClick={() => void matches.fetchNextPage()}>
          {t.scoring.older}
        </Button>
      )}
    </>
  );
}

export function Matches() {
  const { academy, side } = usePlace();
  const [when, setWhen] = useState<"coming" | "past">("coming");
  const path = academy && side !== "player" ? `/academies/${academy.id}/matches` : "/matches";
  return (
    <Page
      title={t.nav.matches}
      actions={
        <LinkButton to="/matches/new" kind="primary" size="sm" icon="Plus">
          {t.match.add}
        </LinkButton>
      }
    >
      <List>
        <Row lead={<Icon name="Podium" />} title={t.nav.tournaments} to="/tournaments" />
      </List>
      <Segmented
        label={t.nav.matches}
        value={when}
        onChange={setWhen}
        options={[
          { value: "coming", label: t.match.coming },
          { value: "past", label: t.match.past },
        ]}
      />
      {when === "coming" ? <Coming path={path} mine={path === "/matches"} /> : <Past path={path} />}
    </Page>
  );
}
