import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAcademy } from "../../app/session";
import type { BatchInput, BatchView, CoachView, GroundInput } from "../../data/gen/academy";
import type { Ground } from "../../data/gen/db";
import { read, send, useSave } from "../../data/queries";
import { t } from "../../strings.en";
import { Button, ManyChips, SelectField, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Icon } from "../../ui/icon";
import { Empty, List, Loaded, Page, Row } from "../../ui/layout";
import { Confirm, Sheet } from "../../ui/overlay";
import { pickFrom, useBatches } from "../schedule/session-form";

const whole = (text: string) => Number.parseInt(text, 10) || 0;
const shown = (n?: number) => (n ? String(n) : "");

function BatchForm({ batch, onDone }: { batch?: BatchView; onDone: () => void }) {
  const { path } = useAcademy();
  const grounds = useQuery(read<Ground[]>(`${path}/grounds`));
  const coaches = useQuery(read<CoachView[]>(`${path}/coaches`));
  const { values, set, bind } = useForm({
    name: batch?.name ?? "",
    min_age: shown(batch?.min_age),
    max_age: shown(batch?.max_age),
    capacity: shown(batch?.capacity),
    ground_id: batch?.ground_id ?? "",
    coaches: batch?.coaches.map((c) => c.id) ?? [],
  });
  const refresh = [`${path}/batches`, `${path}/coaches`];
  const save = useSave(
    () => {
      const input: BatchInput = {
        ...values,
        min_age: whole(values.min_age),
        max_age: whole(values.max_age),
        capacity: whole(values.capacity),
      };
      return batch
        ? send("PATCH", `${path}/batches/${batch.id}`, input)
        : send("POST", `${path}/batches`, input);
    },
    { refresh, done: t.common.saved, after: onDone },
  );
  const [removing, setRemoving] = useState(false);
  const remove = useSave(() => send("DELETE", `${path}/batches/${batch?.id}`), {
    refresh: [path],
    after: onDone,
  });
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <TextField label={t.batches.name} required maxLength={60} {...bind("name")} />
      <div className="grid grid-cols-3 gap-2">
        <TextField label={t.batches.from} inputMode="numeric" {...bind("min_age")} />
        <TextField label={t.batches.to} inputMode="numeric" {...bind("max_age")} />
        <TextField label={t.batches.capacity} inputMode="numeric" {...bind("capacity")} />
      </div>
      <SelectField
        label={t.schedule.ground}
        options={pickFrom(grounds.data, t.common.notSet)}
        {...bind("ground_id")}
      />
      <div>
        <div className="hz-label mb-2">{t.academy.coaches}</div>
        <ManyChips
          label={t.academy.coaches}
          value={values.coaches}
          onChange={(next) => set({ coaches: next })}
          options={(coaches.data ?? []).map((c) => ({ value: c.id, label: c.name }))}
        />
      </div>
      <Button type="submit" kind="primary" full busy={save.isPending}>
        {t.common.save}
      </Button>
      {batch && (
        <Button kind="quiet" full onClick={() => setRemoving(true)}>
          {t.batches.remove}
        </Button>
      )}
      <Confirm
        open={removing}
        onClose={() => setRemoving(false)}
        title={t.batches.removeTitle(batch?.name ?? "")}
        yes={t.batches.remove}
        danger
        busy={remove.isPending}
        onYes={() => remove.mutate()}
      >
        {t.batches.removeHelp}
      </Confirm>
    </form>
  );
}

function ages(batch: BatchView) {
  if (batch.min_age && batch.max_age) return t.batches.ages(batch.min_age, batch.max_age);
  if (batch.max_age) return t.batches.upTo(batch.max_age);
  return batch.min_age ? t.batches.over(batch.min_age) : "";
}

export function Batches() {
  const batches = useBatches();
  const [open, setOpen] = useState<BatchView | "new">();
  const close = () => setOpen(undefined);
  const add = (
    <Button kind="primary" size="sm" icon="Plus" onClick={() => setOpen("new")}>
      {t.batches.add}
    </Button>
  );
  return (
    <Page title={t.academy.batches} help={t.help.batches} back="/academy" actions={add}>
      <Loaded from={batches}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="Users" title={t.schedule.noBatches}>
              {t.batches.emptyHelp}
            </Empty>
          ) : (
            <List>
              {rows.map((batch) => (
                <Row
                  key={batch.id}
                  title={batch.name}
                  sub={[ages(batch), batch.coaches.map((c) => c.name).join(", ")]
                    .filter(Boolean)
                    .join(". ")}
                  end={
                    <span className="type-figure">
                      {batch.capacity ? `${batch.members}/${batch.capacity}` : batch.members}
                    </span>
                  }
                  onPick={() => setOpen(batch)}
                />
              ))}
            </List>
          )
        }
      </Loaded>
      <Sheet
        title={open === "new" ? t.batches.add : t.batches.edit}
        open={Boolean(open)}
        onClose={close}
      >
        {open && <BatchForm batch={open === "new" ? undefined : open} onDone={close} />}
      </Sheet>
    </Page>
  );
}

function GroundForm({ ground, onDone }: { ground?: Ground; onDone: () => void }) {
  const { path } = useAcademy();
  const { values, bind } = useForm({
    name: ground?.name ?? "",
    location: ground?.location ?? "",
    slots: String(ground?.slots ?? 1),
    opens: ground?.opens || "06:00",
    closes: ground?.closes || "21:00",
  });
  const save = useSave(
    () => {
      const input: GroundInput = { ...values, slots: whole(values.slots) };
      return ground
        ? send("PATCH", `${path}/grounds/${ground.id}`, input)
        : send("POST", `${path}/grounds`, input);
    },
    { refresh: [`${path}/grounds`], done: t.common.saved, after: onDone },
  );
  const remove = useSave(() => send("DELETE", `${path}/grounds/${ground?.id}`), {
    refresh: [`${path}/grounds`],
    after: onDone,
  });
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <TextField label={t.grounds.name} required maxLength={60} {...bind("name")} />
      <TextField label={t.grounds.location} maxLength={120} {...bind("location")} />
      <TextField
        label={t.grounds.slots}
        help={t.grounds.slotsHelp}
        type="number"
        min="1"
        max="20"
        required
        {...bind("slots")}
      />
      <div className="hz-grid2">
        <TextField label={t.grounds.opens} type="time" required {...bind("opens")} />
        <TextField label={t.grounds.closes} type="time" required {...bind("closes")} />
      </div>
      <Button type="submit" kind="primary" full busy={save.isPending}>
        {t.common.save}
      </Button>
      {ground && (
        <Button kind="quiet" full busy={remove.isPending} onClick={() => remove.mutate()}>
          {t.common.remove}
        </Button>
      )}
    </form>
  );
}

export function Grounds() {
  const { path } = useAcademy();
  const grounds = useQuery(read<Ground[]>(`${path}/grounds`));
  const [open, setOpen] = useState<Ground | "new">();
  const close = () => setOpen(undefined);
  return (
    <Page
      title={t.academy.grounds}
      help={t.help.grounds}
      back="/academy"
      actions={
        <Button kind="primary" size="sm" icon="Plus" onClick={() => setOpen("new")}>
          {t.grounds.add}
        </Button>
      }
    >
      <Loaded from={grounds}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="MapPin" title={t.grounds.empty}>
              {t.grounds.emptyHelp}
            </Empty>
          ) : (
            <List>
              {rows.map((ground) => (
                <Row
                  key={ground.id}
                  lead={<Icon name="MapPin" />}
                  title={ground.name}
                  sub={[ground.location, t.grounds.atOnce(ground.slots)].filter(Boolean).join(". ")}
                  onPick={() => setOpen(ground)}
                />
              ))}
            </List>
          )
        }
      </Loaded>
      <Sheet
        title={open === "new" ? t.grounds.add : t.grounds.edit}
        open={Boolean(open)}
        onClose={close}
      >
        {open && <GroundForm ground={open === "new" ? undefined : open} onDone={close} />}
      </Sheet>
    </Page>
  );
}
