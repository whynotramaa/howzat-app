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
import { Card, List, Row, Section } from "../../ui/layout";
import { Sheet } from "../../ui/overlay";
import { useCanTalkTo } from "../record/use-coaching";

const detailOf = (alert: ListAlertsRow) => (alert.detail ?? { text: "" }) as AlertDetail;

const few = 5;

function byPerson(alerts: ListAlertsRow[]) {
  const people = new Map<string, ListAlertsRow[]>();
  for (const alert of alerts)
    people.set(alert.person_id, [...(people.get(alert.person_id) ?? []), alert]);
  return [...people.values()].sort((a, b) => b.length - a.length);
}

function Reason({ alert, onDone }: { alert: ListAlertsRow; onDone: () => void }) {
  const { path } = useAcademy();
  const dismiss = useSave(() => send("POST", `${path}/alerts/${alert.id}/dismiss`), {
    refresh: [`${path}/alerts`],
    after: onDone,
  });
  const { text, matches } = detailOf(alert);
  return (
    <Card>
      <div className="hz-row hz-between">
        <b>{t.alerts.kinds[alert.kind]}</b>
        <Button size="sm" busy={dismiss.isPending} onClick={() => dismiss.mutate()}>
          {t.alerts.dismiss}
        </Button>
      </div>
      {text && <p className="text-muted mt-2 mb-0">{text}</p>}
      {matches?.map((m) => (
        <Row
          key={m.match_id}
          to={`/matches/${m.match_id}`}
          title={m.title}
          sub={shortDay(m.played_at)}
          end={<span className="type-figure">{m.text}</span>}
        />
      ))}
    </Card>
  );
}

export function Alerts() {
  const { path } = useAcademy();
  const alerts = useQuery(read<ListAlertsRow[]>(`${path}/alerts`));
  const [open, setOpen] = useState("");
  const [all, setAll] = useState(false);
  const talk = useCanTalkTo(open);
  const people = byPerson(alerts.data ?? []);
  if (people.length === 0) return null;
  const shown = people.find(([first]) => first?.person_id === open) ?? [];
  return (
    <Section title={t.alerts.title} help={t.alerts.help}>
      <List>
        {people.slice(0, all ? undefined : few).map((reasons) => {
          const [first] = reasons;
          return (
            first && (
              <Row
                key={first.person_id}
                lead={<Avatar id={first.person_id} />}
                title={first.name}
                sub={reasons.map((r) => t.alerts.kinds[r.kind]).join(". ")}
                onPick={() => setOpen(first.person_id)}
              />
            )
          );
        })}
      </List>
      {people.length > few && (
        <Button kind="quiet" full onClick={() => setAll(!all)}>
          {all ? t.alerts.showFewer : t.alerts.showAll(people.length)}
        </Button>
      )}
      <Sheet title={shown[0]?.name ?? ""} open={shown.length > 0} onClose={() => setOpen("")}>
        <div className="hz-col gap-4">
          {shown.map((alert) => (
            <Reason key={alert.id} alert={alert} onDone={() => shown.length < 2 && setOpen("")} />
          ))}
          <div className="hz-actions">
            {talk && (
              <LinkButton to={`/record?person=${open}`} icon="Mic">
                {t.nav.record}
              </LinkButton>
            )}
            <LinkButton to={`/people/${open}`} kind="primary">
              {t.alerts.open}
            </LinkButton>
          </div>
        </div>
      </Sheet>
    </Section>
  );
}
