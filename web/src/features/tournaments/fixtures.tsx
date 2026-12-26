import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAcademy } from "../../app/session";
import type { Ground } from "../../data/gen/db";
import type { Fixture, View } from "../../data/gen/tournaments";
import { read } from "../../data/queries";
import { atZone, clock, isoDay, longDay } from "../../lib/format";
import { t } from "../../strings.en";
import { Button, SelectField, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Empty, Section } from "../../ui/layout";
import { Sheet } from "../../ui/overlay";
import { pickFrom } from "../schedule/session-form";
import { FixtureCard, type Teams } from "./bits";
import { useChange } from "./cup";

const canMove = (f: Fixture) => !f.outcome && ["", "draft", "ready"].includes(f.status);

function MoveForm({
  at,
  fixture,
  zone,
  onDone,
}: {
  at: string;
  fixture: Fixture;
  zone: string;
  onDone: () => void;
}) {
  const { path } = useAcademy();
  const grounds = useQuery(read<Ground[]>(`${path}/grounds`));
  const change = useChange(at, { done: t.cup.moved, after: onDone });
  const starts = new Date(fixture.starts_at);
  const { values, bind } = useForm({
    day: isoDay(starts, zone),
    time: clock(starts, zone),
    ground: fixture.ground_id,
  });
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        change.mutate({
          method: "PUT",
          to: `/fixtures/${fixture.id}`,
          body: { starts_at: atZone(values.day, values.time, zone), ground_id: values.ground },
        });
      }}
    >
      <div className="hz-grid2">
        <TextField label={t.schedule.day} type="date" required {...bind("day")} />
        <TextField label={t.schedule.starts} type="time" required {...bind("time")} />
      </div>
      <SelectField label={t.schedule.ground} options={pickFrom(grounds.data)} {...bind("ground")} />
      <p className="text-muted type-callout m-0">{t.cup.moveHelp}</p>
      <Button type="submit" kind="primary" full busy={change.isPending}>
        {t.cup.move}
      </Button>
    </form>
  );
}

export function Fixtures({ view, teams, at }: { view: View; teams: Teams; at?: string }) {
  const [moving, setMoving] = useState<Fixture>();
  const zone = view.timezone;
  const played = view.fixtures
    .filter((f) => f.outcome !== "bye")
    .toSorted((a, b) => a.starts_at.localeCompare(b.starts_at));
  if (played.length === 0)
    return (
      <Empty icon="Calendar" title={t.cup.noFixtures}>
        {t.cup.noFixturesHelp}
      </Empty>
    );
  const days = Object.entries(
    Object.groupBy(played, (f) => (f.starts_at ? isoDay(new Date(f.starts_at), zone) : "")),
  ) as [string, Fixture[]][];
  return (
    <>
      {days.map(([day, fixtures]) => (
        <Section key={day} title={day ? longDay(day) : t.match.noDate}>
          <div className="hz-col gap-3">
            {fixtures.map((f) => (
              <div key={f.id} className="hz-col gap-1">
                <FixtureCard fixture={f} teams={teams} zone={zone} />
                {at && canMove(f) && (
                  <Button size="sm" kind="quiet" icon="Calendar" onClick={() => setMoving(f)}>
                    {t.cup.move}
                  </Button>
                )}
              </div>
            ))}
          </div>
        </Section>
      ))}
      <Sheet title={t.cup.move} open={Boolean(moving)} onClose={() => setMoving(undefined)}>
        {moving && at && (
          <MoveForm at={at} fixture={moving} zone={zone} onDone={() => setMoving(undefined)} />
        )}
      </Sheet>
    </>
  );
}
