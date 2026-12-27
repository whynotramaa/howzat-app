import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAsk } from "../../app/params";
import { useAcademy } from "../../app/session";
import type { BatchView, StudentRow } from "../../data/gen/academy";
import type { ListReviewNotesRow } from "../../data/gen/db";
import { post } from "../../data/outbox";
import { read } from "../../data/queries";
import { newId } from "../../lib/id";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, Chips, Switch, TextField } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Card, Empty, List, Loaded, Page, Row, Tile } from "../../ui/layout";
import { toast } from "../../ui/toast";
import { PushOffer } from "../settings/push";
import type { Recording } from "./recorder";
import { Talk } from "./talk";
import { useCoaching } from "./use-coaching";

type Target = { person?: StudentRow; batch?: BatchView };

function useSendNote(academy: string) {
  return async (target: Target, personal: boolean, clip: Recording) => {
    const id = newId();
    const name = target.person?.name ?? target.batch?.name ?? "";
    const lane = `note/${id}`;
    const notes = `${academy}/notes`;
    const input = {
      id,
      people: target.person ? [target.person.id] : [],
      batch_id: target.batch?.id ?? "",
      private: personal,
      duration_ms: clip.ms,
      recorded_at: clip.at,
    };
    const label = t.record.parcel(name);
    await post({ lane, label, method: "POST", path: notes, body: input, refresh: [] });
    await post({
      lane,
      label,
      method: "PUT",
      path: `${notes}/${id}/audio`,
      blob: clip.blob,
      refresh: [notes],
    });
    toast({ title: t.record.kept(name) });
  };
}

function Picker({ open, onPick }: { open: string[]; onPick: (target: Target) => void }) {
  const { path } = useAcademy();
  const people = useQuery(read<StudentRow[]>(`${path}/people`));
  const all = useQuery(read<BatchView[]>(`${path}/batches`));
  const batches = (all.data ?? []).filter((b) => open.includes(b.id));
  const [batch, setBatch] = useState("");
  const [find, setFind] = useState("");
  const chosen =
    batches.find((b) => b.id === batch) ?? (batches.length === 1 ? batches[0] : undefined);
  return (
    <>
      <TextField
        label={t.record.who}
        icon="Search"
        type="search"
        placeholder={t.squad.find}
        value={find}
        onChange={setFind}
      />
      {batches.length > 1 && (
        <Chips
          label={t.schedule.batch}
          value={batch}
          onChange={setBatch}
          options={[
            { value: "", label: t.common.all },
            ...batches.map((b) => ({ value: b.id, label: b.name })),
          ]}
        />
      )}
      <Loaded from={people} rows={6}>
        {(rows) => {
          const seen = rows.filter(
            (p) =>
              p.batches.some((id) => (batch ? id === batch : open.includes(id))) &&
              p.name.toLowerCase().includes(find.trim().toLowerCase()),
          );
          if (seen.length === 0)
            return (
              <Empty icon="Users" title={t.squad.nobody}>
                {t.squad.nobodyHelp}
              </Empty>
            );
          return (
            <List>
              {chosen && !find && (
                <Row
                  lead={<Icon name="Users" />}
                  title={t.record.whole(chosen.name)}
                  sub={t.count.players(chosen.members)}
                  onPick={() => onPick({ batch: chosen })}
                />
              )}
              {seen.map((person) => (
                <Row
                  key={person.id}
                  lead={<Avatar id={person.id} />}
                  title={person.name}
                  sub={t.roles[person.role]}
                  onPick={() => onPick({ person })}
                />
              ))}
            </List>
          );
        }}
      </Loaded>
    </>
  );
}

export function Record() {
  const { path } = useAcademy();
  const { coach, batches, live } = useCoaching();
  const asked = useAsk("person");
  const people = useQuery(read<StudentRow[]>(`${path}/people`));
  const review = useQuery(read<ListReviewNotesRow[]>(`${path}/notes`));
  const [picked, setPicked] = useState<Target>();
  const [cleared, setCleared] = useState(false);
  const [personal, setPersonal] = useState(false);
  const [sent, setSent] = useState(0);
  const send = useSendNote(path);
  const preset = people.data?.find(
    (p) => p.id === asked && p.batches.some((id) => batches.includes(id)),
  );
  const target = picked ?? (preset && !cleared ? { person: preset } : undefined);
  const clear = () => {
    setPicked(undefined);
    setCleared(true);
  };
  const waiting = review.data?.length ?? 0;
  return (
    <Page title={t.nav.record} help={t.help.record} sky="plum">
      {waiting > 0 && (
        <List>
          <Row
            lead={<Tile name="Mic" />}
            title={t.notes.toReview(waiting)}
            sub={t.notes.reviewHelp}
            to="/notes/review"
          />
        </List>
      )}
      {sent > 0 && <PushOffer reason={t.push.afterNote} />}
      {!live && (
        <Empty icon="Mic" title={coach ? t.record.closed : t.record.coachesOnly}>
          {coach ? t.record.closedHelp : t.record.coachesOnlyHelp}
        </Empty>
      )}
      {live && target && (
        <>
          <Card>
            <div className="hz-row">
              {target.person ? <Avatar id={target.person.id} /> : <Icon name="Users" />}
              <b className="hz-grow hz-trunc">{target.person?.name ?? target.batch?.name}</b>
              <Button size="sm" onClick={clear}>
                {t.common.change}
              </Button>
            </div>
          </Card>
          <p className="type-body-lg text-center m-0">{t.record.prompt}</p>
          <Talk
            onClip={(clip) => {
              void send(target, personal, clip);
              setSent(sent + 1);
              setPersonal(false);
              clear();
            }}
          />
          <Switch
            label={t.record.private}
            help={t.record.privateHelp}
            checked={personal}
            onChange={setPersonal}
          />
        </>
      )}
      {live && !target && <Picker open={batches} onPick={setPicked} />}
    </Page>
  );
}
