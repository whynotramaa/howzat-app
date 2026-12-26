import { useState } from "react";
import { db, type Entry, type Parcel, useLocal } from "../../data/db";
import { discardFrom, discardParcel, nudge, retry, sync } from "../../data/outbox";
import { ago } from "../../lib/format";
import { useStore } from "../../lib/store";
import { t } from "../../strings.en";
import { Button } from "../../ui/controls";
import { Badge, Card, Empty, List, Page, Row, Section } from "../../ui/layout";
import { Confirm } from "../../ui/overlay";
import { LinkBadge } from "./badge";

type Problem = { id: string; title: string; reason: string; item: Parcel | Entry };

export function SyncBadge() {
  const { waiting, stuck, sending } = useStore(sync);
  if (stuck > 0)
    return (
      <LinkBadge tone="bad" icon="TriangleAlert" to="/settings/sync">
        {t.sync.stuck}
      </LinkBadge>
    );
  if (waiting === 0)
    return (
      <Badge tone="good" icon="Check">
        {t.sync.saved}
      </Badge>
    );
  if (sending && waiting < 4)
    return (
      <Badge tone="warn" icon="CloudUpload">
        {t.sync.sending}
      </Badge>
    );
  return (
    <LinkBadge tone="warn" icon="CloudUpload" to="/settings/sync">
      {t.sync.waiting(waiting)}
    </LinkBadge>
  );
}

export function Unsynced() {
  const { waiting, stuck } = useStore(sync);
  return waiting + stuck > 0 ? <SyncBadge /> : null;
}

const loadParcels = () => db.parcels.orderBy("order").toArray();
const loadEntries = () => db.entries.toArray();

export function SyncScreen() {
  const parcels = useLocal(loadParcels, []);
  const entries = useLocal(loadEntries, []);
  const [dropping, setDropping] = useState<Problem>();
  const stuck: Problem[] = [
    ...parcels
      .filter((p) => p.state === "stuck")
      .map((p) => ({ id: p.id, title: p.label, reason: p.problem, item: p })),
    ...entries
      .filter((e) => e.state === "stuck")
      .map((e) => ({
        id: e.id,
        title: t.settings.matchEntry(e.seq),
        reason: e.problem,
        item: e,
      })),
  ];
  const waiting = parcels.filter((p) => p.state === "waiting");
  const plays = entries.filter((e) => e.state === "waiting").length;
  const discard = async () => {
    if (!dropping) return;
    if ("order" in dropping.item) await discardParcel(dropping.item);
    else await discardFrom(dropping.item);
    setDropping(undefined);
  };
  return (
    <Page
      title={t.settings.sync}
      back="/settings"
      actions={
        <Button size="sm" icon="RefreshCw" onClick={nudge}>
          {t.settings.syncNow}
        </Button>
      }
    >
      {stuck.length + waiting.length + plays === 0 && (
        <Empty icon="CircleCheck" title={t.sync.saved}>
          {t.settings.syncHelp}
        </Empty>
      )}
      {stuck.map((problem) => (
        <Card key={problem.id}>
          <b>{problem.title}</b>
          <p className="text-live mt-1 mb-3">{problem.reason}</p>
          <div className="hz-row gap-2">
            <Button size="sm" onClick={() => void retry(problem.item)}>
              {t.common.tryAgain}
            </Button>
            <Button size="sm" kind="danger" onClick={() => setDropping(problem)}>
              {t.settings.discard}
            </Button>
          </div>
        </Card>
      ))}
      {waiting.length + plays > 0 && (
        <Section title={t.settings.waiting}>
          <List>
            {plays > 0 && <Row title={t.settings.matchEntries(plays)} />}
            {waiting.map((p) => (
              <Row key={p.id} title={p.label} sub={ago(p.at)} />
            ))}
          </List>
        </Section>
      )}
      <Confirm
        open={Boolean(dropping)}
        onClose={() => setDropping(undefined)}
        title={t.settings.discardTitle}
        yes={t.settings.discard}
        danger
        onYes={() => void discard()}
      >
        {dropping && "seq" in dropping.item ? t.settings.discardMatch : t.settings.discardHelp}
      </Confirm>
    </Page>
  );
}
