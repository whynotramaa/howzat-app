import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAcademy } from "../../app/session";
import type { CoachChange, CoachView, InviteInput, InviteLink } from "../../data/gen/academy";
import type { ListInvitesRow } from "../../data/gen/db";
import { read, send, useSave } from "../../data/queries";
import { fullDate } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, ManyChips, Switch, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Badge, List, Loaded, Page, Row, Section } from "../../ui/layout";
import { Confirm, Sheet } from "../../ui/overlay";
import { QR } from "../../ui/qr";
import { shareText } from "../../ui/share";
import { useBatches } from "../schedule/session-form";

function BatchPicker({
  value,
  onChange,
}: {
  value: string[];
  onChange: (value: string[]) => void;
}) {
  const batches = useBatches();
  return (
    <div>
      <div className="hz-label mb-2">{t.academy.batches}</div>
      <ManyChips
        label={t.academy.batches}
        value={value}
        onChange={onChange}
        options={(batches.data ?? []).map((b) => ({ value: b.id, label: b.name }))}
      />
    </div>
  );
}

function InviteForm() {
  const { path, name } = useAcademy();
  const { values, set, bind } = useForm<InviteInput>({ email: "", batches: [] });
  const invite = useSave(() => send<InviteLink>("POST", `${path}/invites`, values), {
    refresh: [`${path}/invites`],
  });
  if (invite.data) {
    const { code, link, emailed } = invite.data;
    return (
      <div className="hz-col items-center gap-4 text-center">
        <QR text={link} label={t.coaches.qr} />
        <output className="hz-code">{code}</output>
        {emailed && <p className="m-0">{t.coaches.emailed(values.email)}</p>}
        <p className="m-0 text-muted">{t.coaches.codeHelp}</p>
        <Button
          kind="primary"
          full
          icon="Share2"
          onClick={() => void shareText(t.coaches.codeText(name, code), name)}
        >
          {t.common.share}
        </Button>
      </div>
    );
  }
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        invite.mutate();
      }}
    >
      <TextField label={t.entry.email} help={t.coaches.emailHelp} type="email" {...bind("email")} />
      <BatchPicker value={values.batches} onChange={(batches) => set({ batches })} />
      <Button type="submit" kind="primary" full busy={invite.isPending}>
        {t.coaches.make}
      </Button>
    </form>
  );
}

function CoachForm({ coach, onDone }: { coach: CoachView; onDone: () => void }) {
  const { path } = useAcademy();
  const { values, set, bind } = useForm<CoachChange>({
    batches: coach.batches,
    runs_tournaments: coach.runs_tournaments,
  });
  const [removing, setRemoving] = useState(false);
  const refresh = [`${path}/coaches`, `${path}/batches`];
  const save = useSave(() => send("PATCH", `${path}/coaches/${coach.id}`, values), {
    refresh,
    done: t.common.saved,
    after: onDone,
  });
  const remove = useSave(() => send("DELETE", `${path}/coaches/${coach.id}`), {
    refresh,
    after: onDone,
  });
  const { value, onChange } = bind("runs_tournaments");
  return (
    <div className="hz-col gap-4">
      <BatchPicker value={values.batches} onChange={(batches) => set({ batches })} />
      <Switch
        label={t.coaches.organiser}
        help={t.coaches.organiserHelp}
        checked={value}
        onChange={onChange}
      />
      <Button kind="primary" full busy={save.isPending} onClick={() => save.mutate()}>
        {t.common.save}
      </Button>
      <Button kind="quiet" full onClick={() => setRemoving(true)}>
        {t.coaches.remove}
      </Button>
      <Confirm
        open={removing}
        onClose={() => setRemoving(false)}
        title={t.coaches.removeTitle(coach.name)}
        yes={t.common.remove}
        danger
        busy={remove.isPending}
        onYes={() => remove.mutate()}
      >
        {t.coaches.removeHelp}
      </Confirm>
    </div>
  );
}

export function Coaches() {
  const { path } = useAcademy();
  const batches = useBatches();
  const coaches = useQuery(read<CoachView[]>(`${path}/coaches`));
  const invites = useQuery(read<ListInvitesRow[]>(`${path}/invites`));
  const [inviting, setInviting] = useState(false);
  const [open, setOpen] = useState<CoachView>();
  const withdraw = useSave((id: string) => send("DELETE", `${path}/invites/${id}`), {
    refresh: [`${path}/invites`],
  });
  const named = (ids: string[]) =>
    batches.data
      ?.filter((b) => ids.includes(b.id))
      .map((b) => b.name)
      .join(", ");
  return (
    <Page
      title={t.academy.coaches}
      help={t.help.coaches}
      back="/academy"
      actions={
        <Button kind="primary" size="sm" icon="UserPlus" onClick={() => setInviting(true)}>
          {t.coaches.invite}
        </Button>
      }
    >
      <Loaded from={coaches}>
        {(rows) => (
          <List>
            {rows.map((coach) => (
              <Row
                key={coach.id}
                lead={<Avatar id={coach.id} />}
                title={coach.name}
                sub={coach.head ? t.nav.asHead : named(coach.batches) || t.coaches.noBatch}
                onPick={coach.head ? undefined : () => setOpen(coach)}
                end={coach.runs_tournaments && !coach.head && <Badge>{t.coaches.organises}</Badge>}
              />
            ))}
          </List>
        )}
      </Loaded>
      {invites.data && invites.data.length > 0 && (
        <Section title={t.coaches.waiting}>
          <List>
            {invites.data.map((invite) => (
              <Row
                key={invite.id}
                title={invite.email || t.coaches.byLink}
                sub={t.coaches.until(fullDate(invite.expires_at))}
                end={
                  <Button
                    size="sm"
                    busy={withdraw.isPending && withdraw.variables === invite.id}
                    onClick={() => withdraw.mutate(invite.id)}
                  >
                    {t.coaches.withdraw}
                  </Button>
                }
              />
            ))}
          </List>
        </Section>
      )}
      <Sheet title={t.coaches.invite} open={inviting} onClose={() => setInviting(false)}>
        <InviteForm />
      </Sheet>
      <Sheet title={open?.name ?? ""} open={Boolean(open)} onClose={() => setOpen(undefined)}>
        {open && <CoachForm key={open.id} coach={open} onDone={() => setOpen(undefined)} />}
      </Sheet>
    </Page>
  );
}
