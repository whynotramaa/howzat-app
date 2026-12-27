import { useQuery } from "@tanstack/react-query";
import { useAsk } from "../../app/params";
import { useAcademy } from "../../app/session";
import type { BatchView } from "../../data/gen/academy";
import type { Ground, Session } from "../../data/gen/db";
import type { PlanView, SessionInput } from "../../data/gen/schedule";
import { read, send, useSave } from "../../data/queries";
import { atZone, clock, isoDay } from "../../lib/format";
import { t } from "../../strings.en";
import { Button, LinkButton, SelectField, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Empty, Loaded } from "../../ui/layout";
import { hourName, minutes } from "../../ui/week-grid";

export const laterBy = (time: string, by: number) =>
  hourName(Math.min(minutes(time) + by, 23 * 60 + 59));

export const pickFrom = (rows: { id: string; name: string }[] = [], none?: string) => [
  ...(none === undefined ? [] : [{ value: "", label: none }]),
  ...rows.map((row) => ({ value: row.id, label: row.name })),
];

export function SessionForm({
  session,
  batches,
  onDone,
}: {
  session?: Session;
  batches: BatchView[];
  onDone: () => void;
}) {
  const { path, timezone } = useAcademy();
  const grounds = useQuery(read<Ground[]>(`${path}/grounds`));
  const plans = useQuery(read<PlanView[]>(`${path}/plans`));
  const from = useAsk("from") || "17:00";
  const day = useAsk("day") || isoDay(new Date(), timezone);
  const { values, bind } = useForm({
    batch_id: session?.batch_id ?? batches[0]?.id ?? "",
    title: session?.title ?? "",
    day: session ? isoDay(new Date(session.starts_at), timezone) : day,
    from: session ? clock(session.starts_at, timezone) : from,
    to: session ? clock(session.ends_at, timezone) : laterBy(from, 90),
    ground_id: session?.ground_id ?? "",
    plan_id: session?.plan_id ?? "",
  });
  const save = useSave(
    () => {
      const { day, from, to, ...rest } = values;
      const input: SessionInput = {
        ...rest,
        starts_at: atZone(day, from, timezone),
        ends_at: atZone(day, to, timezone),
      };
      return session
        ? send("PATCH", `${path}/sessions/${session.id}`, input)
        : send("POST", `${path}/sessions`, input);
    },
    { refresh: [`${path}/sessions`], done: t.common.saved, after: onDone },
  );
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      {!session && (
        <SelectField label={t.schedule.batch} options={pickFrom(batches)} {...bind("batch_id")} />
      )}
      <TextField
        label={t.schedule.title}
        placeholder={t.schedule.training}
        maxLength={80}
        {...bind("title")}
      />
      <TextField label={t.schedule.day} type="date" required {...bind("day")} />
      <div className="hz-grid2">
        <TextField label={t.schedule.starts} type="time" required {...bind("from")} />
        <TextField label={t.schedule.ends} type="time" required {...bind("to")} />
      </div>
      <SelectField
        label={t.schedule.ground}
        options={pickFrom(grounds.data, t.common.notSet)}
        {...bind("ground_id")}
      />
      <SelectField
        label={t.plans.one}
        options={pickFrom(
          plans.data?.map((p) => ({ id: p.id, name: p.title })),
          t.common.none,
        )}
        {...bind("plan_id")}
      />
      <Button type="submit" kind="primary" full busy={save.isPending}>
        {t.common.save}
      </Button>
    </form>
  );
}

export function useBatches() {
  const { path } = useAcademy();
  return useQuery(read<BatchView[]>(`${path}/batches`));
}

export function NewSessionForm({ onDone }: { onDone: () => void }) {
  const batches = useBatches();
  return (
    <Loaded from={batches}>
      {(rows) =>
        rows.length === 0 ? (
          <Empty
            icon="Users"
            title={t.schedule.noBatches}
            action={
              <LinkButton to="/academy/batches" kind="primary">
                {t.schedule.toBatches}
              </LinkButton>
            }
          >
            {t.schedule.noBatchesHelp}
          </Empty>
        ) : (
          <SessionForm batches={rows} onDone={onDone} />
        )
      }
    </Loaded>
  );
}
