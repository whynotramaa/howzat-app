import { useQuery } from "@tanstack/react-query";
import { useParam } from "../../app/params";
import { PublicPage } from "../../app/public";
import type { View } from "../../data/gen/tournaments";
import { read, refresh } from "../../data/queries";
import { useStream } from "../../data/stream";
import { t } from "../../strings.en";
import { useCast } from "../../ui/faces";
import { Loaded } from "../../ui/layout";
import { making } from "./cup";
import { Squads } from "./tables";
import { Heading, Results } from "./tournament";

export function PublicTournament() {
  const path = `/public/tournaments/${useParam("token")}`;
  const tournament = useQuery(read<View>(path, true));
  useCast(tournament.data);
  useStream(tournament.data && `${path}/stream`, () => void refresh(path), true);
  return (
    <PublicPage title={tournament.data?.name ?? t.nav.tournaments} sky="pitch" wide>
      <Loaded from={tournament} rows={6}>
        {(view) => (
          <>
            <Heading view={view} by={view.academy} />
            {making(view) ? <Squads view={view} /> : <Results view={view} />}
          </>
        )}
      </Loaded>
    </PublicPage>
  );
}
