import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAcademy } from "../../app/session";
import type { ListAlertsRow } from "../../data/gen/db";
import type { AlertDetail } from "../../data/gen/progress";
import { read, send, useSave } from "../../data/queries";
import { shortDay } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, LinkButton } from "../../ui/controls";
import { List, Row, Section } from "../../ui/layout";
import { Sheet } from "../../ui/overlay";

const detailOf = (alert: ListAlertsRow) => (alert.detail ?? { text: "" }) as AlertDetail;

export function Alerts() {
  const { path } = useAcademy();
  const alerts = useQuery(read<ListAlertsRow[]>(`${path}/alerts`));
  const [open, setOpen] = useState<ListAlertsRow>();
  const dismiss = useSave((id: string) => send("POST", `${path}/alerts/${id}/dismiss`), {
    refresh: [`${path}/alerts`],
    after: () => setOpen(undefined),
  });
  if (!alerts.data?.length) return null;
  return (
    <Section title={t.alerts.title}>
      <List>
        {alerts.data.map((alert) => (
          <Row
            key={alert.id}
            lead={<Avatar id={alert.person_id} />}
            title={alert.name}
            sub={t.alerts.kinds[alert.kind]}
            onPick={() => setOpen(alert)}
          />
        ))}
      </List>
      <Sheet title={open?.name ?? ""} open={Boolean(open)} onClose={() => setOpen(undefined)}>
        {open && (
          <div className="hz-col gap-4">
            <p className="type-body-lg m-0">{detailOf(open).text || t.alerts.kinds[open.kind]}</p>
            {detailOf(open).matches?.length ? (
              <List>
                {detailOf(open).matches?.map((m) => (
                  <Row
                    key={m.match_id}
                    to={`/matches/${m.match_id}`}
                    title={m.title}
                    sub={shortDay(m.played_at)}
                    end={<span className="type-figure">{m.text}</span>}
                  />
                ))}
              </List>
            ) : null}
            <LinkButton to={`/people/${open.person_id}`} kind="primary" full>
              {t.alerts.open}
            </LinkButton>
            <Button full busy={dismiss.isPending} onClick={() => dismiss.mutate(open.id)}>
              {t.alerts.dismiss}
            </Button>
          </div>
        )}
      </Sheet>
    </Section>
  );
}
