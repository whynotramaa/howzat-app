import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAcademy, usePlace } from "../../app/session";
import type { Academy, ListJoinRequestsRow, ListMergesRow } from "../../data/gen/db";
import { read, send, useSave } from "../../data/queries";
import { ageOn, ago, fullDate } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, SelectField } from "../../ui/controls";
import { Card, Empty, Loaded, Page, Section } from "../../ui/layout";
import { Confirm } from "../../ui/overlay";
import { QR } from "../../ui/qr";
import { shareLink } from "../../ui/share";
import { pickFrom, useBatches } from "../schedule/session-form";

function Request({ ask }: { ask: ListJoinRequestsRow }) {
  const { path } = useAcademy();
  const batches = useBatches();
  const [batch, setBatch] = useState(ask.batch_id);
  const decide = useSave(
    (action: "approve" | "decline") =>
      send("POST", `${path}/join-requests/${ask.id}/${action}`, { batch_id: batch }),
    { refresh: [`${path}/join-requests`, `${path}/overview`, `${path}/people`] },
  );
  return (
    <Card>
      <div className="hz-row mb-4">
        <Avatar id={ask.person_id} />
        <span className="hz-grow">
          <b className="block wrap-anywhere">{ask.person_name}</b>
          <span className="type-callout text-muted">
            {[ask.birth_date && t.squad.age(ageOn(ask.birth_date)), ago(ask.created_at)]
              .filter(Boolean)
              .join(", ")}
          </span>
        </span>
      </div>
      <SelectField
        label={t.schedule.batch}
        value={batch}
        onChange={setBatch}
        options={pickFrom(batches.data, batch ? undefined : t.requests.pick)}
      />
      <div className="hz-grid2 mt-4">
        <Button
          kind="primary"
          disabled={!batch}
          busy={decide.isPending && decide.variables === "approve"}
          onClick={() => decide.mutate("approve")}
        >
          {t.requests.approve}
        </Button>
        <Button
          busy={decide.isPending && decide.variables === "decline"}
          onClick={() => decide.mutate("decline")}
        >
          {t.requests.decline}
        </Button>
      </div>
    </Card>
  );
}

function Merges() {
  const { path } = useAcademy();
  const merges = useQuery(read<ListMergesRow[]>(`${path}/merges`));
  const decide = useSave(
    ({ id, action }: { id: string; action: "confirm" | "decline" | "undo" }) =>
      send("POST", `${path}/merges/${id}/${action}`),
    { refresh: [`${path}/merges`, `${path}/people`], done: t.common.saved },
  );
  const open = merges.data?.filter((m) => m.status === "requested" || m.status === "confirmed");
  if (!open?.length) return null;
  return (
    <Section title={t.requests.merges}>
      {open.map((merge) => (
        <Card key={merge.id}>
          <b className="wrap-anywhere">{t.requests.merge(merge.from_name, merge.into_name)}</b>
          <p className="type-callout text-muted mt-1 mb-4">
            {merge.status === "requested"
              ? t.requests.mergeHelp
              : t.requests.merged(fullDate(merge.decided_at))}
          </p>
          <div className="hz-row gap-2">
            {merge.status === "requested" ? (
              <>
                <Button
                  size="sm"
                  kind="primary"
                  busy={decide.isPending}
                  onClick={() => decide.mutate({ id: merge.id, action: "confirm" })}
                >
                  {t.requests.mergeYes}
                </Button>
                <Button
                  size="sm"
                  onClick={() => decide.mutate({ id: merge.id, action: "decline" })}
                >
                  {t.requests.decline}
                </Button>
              </>
            ) : (
              <Button
                size="sm"
                icon="RotateCcw"
                busy={decide.isPending}
                onClick={() => decide.mutate({ id: merge.id, action: "undo" })}
              >
                {t.common.undo}
              </Button>
            )}
          </div>
        </Card>
      ))}
    </Section>
  );
}

function JoinCode() {
  const { path, name } = useAcademy();
  const academy = useQuery(read<Academy>(path));
  const [asking, setAsking] = useState(false);
  const renew = useSave(() => send("POST", `${path}/join-code`), {
    refresh: [path],
    after: () => setAsking(false),
  });
  const code = academy.data?.join_code;
  if (!code) return null;
  const link = `${window.location.origin}/join/${code}`;
  return (
    <Section title={t.requests.invite}>
      <Card>
        <div className="hz-col items-center gap-4 text-center">
          <QR text={link} label={t.requests.qr} />
          <output className="hz-code">{code}</output>
          <p className="text-muted m-0">{t.requests.inviteHelp}</p>
          <div className="hz-row gap-2 flex-wrap justify-center">
            <Button size="sm" icon="Share2" onClick={() => void shareLink(link, name)}>
              {t.common.share}
            </Button>
            <Button size="sm" icon="RefreshCw" onClick={() => setAsking(true)}>
              {t.requests.renew}
            </Button>
          </div>
        </div>
      </Card>
      <Confirm
        open={asking}
        onClose={() => setAsking(false)}
        title={t.requests.renewTitle}
        yes={t.requests.renew}
        busy={renew.isPending}
        onYes={() => renew.mutate()}
      >
        {t.requests.renewHelp}
      </Confirm>
    </Section>
  );
}

export function Requests() {
  const { side } = usePlace();
  const { path } = useAcademy();
  const asks = useQuery(read<ListJoinRequestsRow[]>(`${path}/join-requests`));
  return (
    <Page title={t.requests.title} back>
      <Loaded from={asks} rows={2}>
        {(rows) => {
          const open = rows.filter((r) => r.status === "pending");
          return open.length === 0 ? (
            <Empty icon="UserPlus" title={t.requests.empty}>
              {t.requests.emptyHelp}
            </Empty>
          ) : (
            open.map((ask) => <Request key={ask.id} ask={ask} />)
          );
        }}
      </Loaded>
      {side === "head" && (
        <>
          <Merges />
          <JoinCode />
        </>
      )}
    </Page>
  );
}
