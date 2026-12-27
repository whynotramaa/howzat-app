import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAcademy } from "../../app/session";
import type { BatchView } from "../../data/gen/academy";
import type { Ground, Holiday, SessionSeries } from "../../data/gen/db";
import type { SeriesInput } from "../../data/gen/schedule";
import { read, send, useSave } from "../../data/queries";
import { addDays, fullDate, isoDay, weekday } from "../../lib/format";
import { t } from "../../strings.en";
import { Button, IconButton, ManyChips, SelectField, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Card, Empty, List, Loaded, Page, Row, Section } from "../../ui/layout";
import { Confirm, Sheet } from "../../ui/overlay";
import { Filter, hourName, minutes, shortLabels, WeekGrid } from "../../ui/week-grid";
import { laterBy, pickFrom, useBatches } from "../schedule/session-form";

const aSunday = "2023-01-01";
const dayName = (day: number) => weekday(addDays(aSunday, day));
const week = [1, 2, 3, 4, 5, 6, 0].map((day) => ({ value: String(day), label: dayName(day) }));

type Start = { weekday: string; time: string };

function SeriesForm({
  batches,
  start,
  onDone,
}: {
  batches: BatchView[];
  start?: Start;
  onDone: () => void;
}) {
  const { path, timezone } = useAcademy();
  const grounds = useQuery(read<Ground[]>(`${path}/grounds`));
  const today = isoDay(new Date(), timezone);
  const { values, bind } = useForm({
    batch_id: batches[0]?.id ?? "",
    ground_id: "",
    title: "",
    weekdays: start ? [start.weekday] : [],
    start_time: start?.time ?? "17:00",
    end_time: laterBy(start?.time ?? "17:00", 90),
    starts_on: today,
    ends_on: "",
  });
  const save = useSave(
    () => {
      const input: SeriesInput = { ...values, weekdays: values.weekdays.map(Number) };
      return send("POST", `${path}/series`, input);
    },
    { refresh: [`${path}/series`, `${path}/sessions`], done: t.common.saved, after: onDone },
  );
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <SelectField label={t.schedule.batch} options={pickFrom(batches)} {...bind("batch_id")} />
      <div>
        <div className="hz-label mb-2">{t.timetable.days}</div>
        <ManyChips label={t.timetable.days} options={week} {...bind("weekdays")} />
      </div>
      <div className="hz-grid2">
        <TextField label={t.schedule.starts} type="time" required {...bind("start_time")} />
        <TextField label={t.schedule.ends} type="time" required {...bind("end_time")} />
      </div>
      <TextField
        label={t.schedule.title}
        placeholder={t.schedule.training}
        maxLength={80}
        {...bind("title")}
      />
      <SelectField
        label={t.schedule.ground}
        options={pickFrom(grounds.data, t.common.notSet)}
        {...bind("ground_id")}
      />
      <div className="hz-grid2">
        <TextField label={t.timetable.from} type="date" required {...bind("starts_on")} />
        <TextField label={t.timetable.until} type="date" {...bind("ends_on")} />
      </div>
      <Button
        type="submit"
        kind="primary"
        full
        disabled={values.weekdays.length === 0}
        busy={save.isPending}
      >
        {t.common.save}
      </Button>
    </form>
  );
}

function Holidays() {
  const { path, timezone } = useAcademy();
  const holidays = useQuery(read<Holiday[]>(`${path}/holidays`));
  const { values, set, bind } = useForm({ day: isoDay(new Date(), timezone), name: "" });
  const again = [`${path}/holidays`, `${path}/sessions`];
  const add = useSave(() => send("POST", `${path}/holidays`, values), {
    refresh: again,
    done: t.common.saved,
    after: () => set({ name: "" }),
  });
  const remove = useSave((id: string) => send("DELETE", `${path}/holidays/${id}`), {
    refresh: again,
  });
  return (
    <Section title={t.timetable.holidays}>
      <p className="text-muted m-0">{t.timetable.holidaysHelp}</p>
      <form
        className="hz-col gap-3"
        onSubmit={(event) => {
          event.preventDefault();
          add.mutate();
        }}
      >
        <div className="hz-grid2">
          <TextField label={t.schedule.day} type="date" required {...bind("day")} />
          <TextField label={t.timetable.holidayName} required maxLength={60} {...bind("name")} />
        </div>
        <Button type="submit" icon="Plus" full busy={add.isPending}>
          {t.timetable.addHoliday}
        </Button>
      </form>
      {holidays.data && holidays.data.length > 0 && (
        <List>
          {holidays.data.map((h) => (
            <Row
              key={h.id}
              title={h.name}
              sub={fullDate(h.day)}
              end={
                <IconButton
                  icon="Trash2"
                  label={t.common.remove}
                  onClick={() => remove.mutate(h.id)}
                />
              }
            />
          ))}
        </List>
      )}
    </Section>
  );
}

function Weekly({
  rows,
  grounds,
  batches,
  onEnd,
  onAdd,
}: {
  rows: SessionSeries[];
  grounds: Ground[];
  batches: BatchView[];
  onEnd: (series: SessionSeries) => void;
  onAdd: (start: Start) => void;
}) {
  const [picked, setPicked] = useState("");
  const [only, setOnly] = useState("");
  const names = batches.map((b) => b.name);
  const short = shortLabels(names);
  const nameOf = (id: string) => batches.find((b) => b.id === id)?.name ?? "";
  const placeOf = (id: string | null) => grounds.find((g) => g.id === id)?.name ?? "";
  const when = (s: SessionSeries) =>
    t.timetable.when(dayName(s.weekday), s.start_time.slice(0, 5), s.end_time.slice(0, 5));
  const chosen = rows.find((s) => s.id === picked);
  return (
    <>
      <Card>
        <WeekGrid
          label={t.academy.timetable}
          heads={week.map(({ value, label }) => ({
            key: value,
            name: label.slice(0, 3),
            add: t.schedule.addOn(label),
          }))}
          onAdd={(day, minute) =>
            onAdd({ weekday: week[day]?.value ?? "1", time: hourName(minute) })
          }
          value={picked}
          onPick={(id) => setPicked(id === picked ? "" : id)}
          blocks={rows.map((s) => ({
            id: s.id,
            day: (s.weekday + 6) % 7,
            from: minutes(s.start_time),
            to: minutes(s.end_time),
            label: short.get(nameOf(s.batch_id)) ?? "",
            spoken: [nameOf(s.batch_id), when(s)].join(", "),
            hue: names.indexOf(nameOf(s.batch_id)),
            dim: Boolean(only) && nameOf(s.batch_id) !== only,
          }))}
        />
        <Filter label={t.schedule.filter} names={names} value={only} onChange={setOnly} />
      </Card>
      {chosen && (
        <List>
          <Row
            title={nameOf(chosen.batch_id)}
            sub={[when(chosen), chosen.title, placeOf(chosen.ground_id)].filter(Boolean).join(", ")}
            end={<IconButton icon="Trash2" label={t.timetable.end} onClick={() => onEnd(chosen)} />}
          />
        </List>
      )}
    </>
  );
}

export function Timetable() {
  const { path } = useAcademy();
  const batches = useBatches();
  const grounds = useQuery(read<Ground[]>(`${path}/grounds`));
  const series = useQuery(read<SessionSeries[]>(`${path}/series`));
  const [adding, setAdding] = useState(false);
  const [start, setStart] = useState<Start>();
  const open = (from?: Start) => {
    setStart(from);
    setAdding(true);
  };
  const [ending, setEnding] = useState<SessionSeries>();
  const end = useSave((id: string) => send("DELETE", `${path}/series/${id}`), {
    refresh: [`${path}/series`, `${path}/sessions`],
    after: () => setEnding(undefined),
  });
  return (
    <Page
      title={t.academy.timetable}
      back="/academy"
      actions={
        <Button
          kind="primary"
          size="sm"
          icon="Plus"
          disabled={!batches.data?.length}
          onClick={() => open()}
        >
          {t.timetable.add}
        </Button>
      }
    >
      <Loaded from={series}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="Calendar" title={t.timetable.empty}>
              {batches.data?.length ? t.timetable.emptyHelp : t.schedule.noBatchesHelp}
            </Empty>
          ) : (
            <Weekly
              rows={rows}
              grounds={grounds.data ?? []}
              batches={(batches.data ?? []).filter((b) => rows.some((r) => r.batch_id === b.id))}
              onEnd={setEnding}
              onAdd={open}
            />
          )
        }
      </Loaded>
      <Holidays />
      <Sheet title={t.timetable.add} open={adding} onClose={() => setAdding(false)}>
        {batches.data && (
          <SeriesForm batches={batches.data} start={start} onDone={() => setAdding(false)} />
        )}
      </Sheet>
      <Confirm
        open={Boolean(ending)}
        onClose={() => setEnding(undefined)}
        title={t.timetable.endTitle}
        yes={t.timetable.end}
        danger
        busy={end.isPending}
        onYes={() => ending && end.mutate(ending.id)}
      >
        {t.timetable.endHelp}
      </Confirm>
    </Page>
  );
}
