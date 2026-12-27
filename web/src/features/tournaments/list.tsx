import { useQuery } from "@tanstack/react-query";
import { usePlace } from "../../app/session";
import type { Summary } from "../../data/gen/tournaments";
import { read } from "../../data/queries";
import { t } from "../../strings.en";
import { LinkButton } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Empty, List, Loaded, Page, Row } from "../../ui/layout";
import { datesOf, StageBadge } from "./bits";

export function Tournaments() {
  const { academy } = usePlace();
  const runs = Boolean(academy?.runs_tournaments);
  const tournaments = useQuery({
    ...read<Summary[]>(`/academies/${academy?.id}/tournaments`),
    enabled: Boolean(academy),
  });
  const add = (
    <LinkButton to="/tournaments/new" kind="primary" size="sm" icon="Plus">
      {t.common.add}
    </LinkButton>
  );
  return (
    <Page
      title={t.nav.tournaments}
      help={t.help.cups}
      sky="pitch"
      back="/matches"
      actions={runs && add}
    >
      {academy ? (
        <Loaded from={tournaments}>
          {(rows) =>
            rows.length === 0 ? (
              <Empty icon="Podium" title={t.cup.none} action={runs && add}>
                {runs ? t.cup.noneHelp : t.cup.noneYet}
              </Empty>
            ) : (
              <List>
                {rows.map((row) => (
                  <Row
                    key={row.id}
                    to={`/tournaments/${row.id}`}
                    lead={<Icon name="Podium" />}
                    title={row.name}
                    sub={`${datesOf(row)}, ${t.cup.teamCount(row.team_count)}`}
                    end={<StageBadge status={row.status} />}
                  />
                ))}
              </List>
            )
          }
        </Loaded>
      ) : (
        <Empty icon="Podium" title={t.cup.none}>
          {t.cup.needsAcademy}
        </Empty>
      )}
    </Page>
  );
}
