import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { usePlace } from "../../app/session";
import { answerMatch } from "../../data/answers";
import { pages } from "../../data/queries";
import { t } from "../../strings.en";
import { LinkButton, Segmented } from "../../ui/controls";
import { Empty, List, Loaded, Page, Paged, Row, Tile } from "../../ui/layout";
import { AnswerButtons } from "../schedule/answer";
import { comingMatches, MatchCard, type MatchRow, MatchTicket } from "./bits";

function Coming({ path, mine }: { path: string; mine: boolean }) {
  const matches = useQuery(comingMatches(path));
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
  const matches = useInfiniteQuery(
    pages<MatchRow>(path, (last) => ({ before: last.starts_at, before_id: last.id }), {
      past: "1",
    }),
  );
  return (
    <Paged from={matches}>
      {(rows) =>
        rows.length === 0 ? (
          <Empty icon="Trophy" title={t.match.nonePast}>
            {t.match.nonePastHelp}
          </Empty>
        ) : (
          <div className="hz-col gap-4">
            {rows.map((match) => (
              <MatchCard key={match.id} match={match} />
            ))}
          </div>
        )
      }
    </Paged>
  );
}

export function Matches() {
  const { academy, side } = usePlace();
  const [when, setWhen] = useState<"coming" | "past">("coming");
  const path = academy && side !== "player" ? `/academies/${academy.id}/matches` : "/matches";
  return (
    <Page
      title={t.nav.matches}
      help={side === "player" ? t.help.myMatches : t.help.matches}
      actions={
        <LinkButton to="/matches/new" kind="primary" size="sm" icon="Plus">
          {t.match.add}
        </LinkButton>
      }
    >
      <List>
        <Row
          lead={<Tile name="Podium" />}
          title={t.nav.tournaments}
          sub={t.match.tournamentsHelp}
          to="/tournaments"
        />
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
