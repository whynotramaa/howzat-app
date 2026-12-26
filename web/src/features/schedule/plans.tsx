import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAcademy } from "../../app/session";
import type { Drill, PlanInput, PlanView } from "../../data/gen/schedule";
import { read, send, useSave } from "../../data/queries";
import { newId } from "../../lib/id";
import { t } from "../../strings.en";
import { Button, IconButton, SelectField, Stepper, TextField } from "../../ui/controls";
import { Card, Empty, List, Loaded, Page, Row, Section } from "../../ui/layout";
import { Confirm, Sheet } from "../../ui/overlay";
import { SkillName, useSkills } from "../notes/note-card";

export function DrillList({ plan }: { plan: PlanView }) {
  const { sport } = useAcademy();
  return (
    <Section
      title={plan.title}
      action={<span className="type-figure">{t.plans.minutes(plan.minutes)}</span>}
    >
      <List>
        {plan.drills.map((drill, i) => (
          <Row
            key={`${i}-${drill.title}`}
            lead={<span className="hz-mark">{i + 1}</span>}
            title={drill.title}
            sub={drill.skill && <SkillName sport={sport} skill={drill.skill} />}
            end={<span className="type-figure">{t.plans.minutes(drill.minutes)}</span>}
          />
        ))}
      </List>
    </Section>
  );
}

type Line = Drill & { key: string };

const blank = (): Line => ({ key: newId(), title: "", minutes: 10, skill: "" });

function PlanEditor({ plan, onDone }: { plan: Partial<PlanView>; onDone: () => void }) {
  const { path, sport } = useAcademy();
  const skills = useSkills(sport);
  const [title, setTitle] = useState(plan.title ?? "");
  const [drills, setDrills] = useState<Line[]>(
    plan.drills?.map((d) => ({ ...d, key: newId() })) ?? [blank()],
  );
  const change = (key: string, patch: Partial<Drill>) =>
    setDrills(drills.map((d) => (d.key === key ? { ...d, ...patch } : d)));
  const lift = (i: number) =>
    setDrills(drills.toSpliced(i - 1, 2, drills[i] as Line, drills[i - 1] as Line));
  const save = useSave(
    () => {
      const input: PlanInput = {
        title,
        drills: drills.map(({ title, minutes, skill }) => ({ title, minutes, skill })),
      };
      return plan.id
        ? send("PUT", `${path}/plans/${plan.id}`, input)
        : send("POST", `${path}/plans`, input);
    },
    { refresh: [`${path}/plans`], done: t.common.saved, after: onDone },
  );
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <TextField label={t.plans.name} required maxLength={80} value={title} onChange={setTitle} />
      {drills.map((drill, i) => (
        <Card key={drill.key} raised>
          <div className="hz-col gap-3">
            <TextField
              label={t.plans.drill(i + 1)}
              required
              maxLength={120}
              value={drill.title}
              onChange={(title) => change(drill.key, { title })}
            />
            <SelectField
              label={t.plans.skill}
              value={drill.skill}
              options={[
                { value: "", label: t.common.none },
                ...(skills.data?.map((s) => ({ value: s.key, label: s.label })) ?? []),
              ]}
              onChange={(skill) => change(drill.key, { skill })}
            />
            <div className="hz-row hz-between">
              <Stepper
                label={t.plans.length}
                value={drill.minutes}
                min={5}
                max={180}
                step={5}
                onChange={(minutes) => change(drill.key, { minutes })}
              />
              <div className="hz-row gap-1">
                <IconButton
                  kind="plain"
                  icon="ArrowUp"
                  label={t.plans.up}
                  disabled={i === 0}
                  onClick={() => lift(i)}
                />
                <IconButton
                  kind="plain"
                  icon="Trash2"
                  label={t.common.remove}
                  disabled={drills.length === 1}
                  onClick={() => setDrills(drills.filter((d) => d.key !== drill.key))}
                />
              </div>
            </div>
          </div>
        </Card>
      ))}
      <Button icon="Plus" onClick={() => setDrills([...drills, blank()])}>
        {t.plans.addDrill}
      </Button>
      <Button type="submit" kind="primary" full busy={save.isPending}>
        {t.common.save}
      </Button>
    </form>
  );
}

export function Plans() {
  const { path } = useAcademy();
  const plans = useQuery(read<PlanView[]>(`${path}/plans`));
  const [editing, setEditing] = useState<Partial<PlanView>>();
  const [removing, setRemoving] = useState<PlanView>();
  const remove = useSave((id: string) => send("DELETE", `${path}/plans/${id}`), {
    refresh: [`${path}/plans`],
    after: () => setRemoving(undefined),
  });
  const add = (
    <Button kind="primary" size="sm" icon="Plus" onClick={() => setEditing({})}>
      {t.plans.add}
    </Button>
  );
  return (
    <Page title={t.plans.title} back="/schedule" actions={add}>
      <Loaded from={plans}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="ClipboardList" title={t.plans.empty}>
              {t.plans.emptyHelp}
            </Empty>
          ) : (
            rows.map((plan) => (
              <div key={plan.id}>
                <DrillList plan={plan} />
                <div className="hz-row gap-2 mt-3">
                  <Button size="sm" icon="Pencil" onClick={() => setEditing(plan)}>
                    {t.common.edit}
                  </Button>
                  <Button
                    size="sm"
                    icon="Copy"
                    onClick={() =>
                      setEditing({ title: t.plans.copyOf(plan.title), drills: plan.drills })
                    }
                  >
                    {t.plans.copy}
                  </Button>
                  <Button size="sm" kind="quiet" onClick={() => setRemoving(plan)}>
                    {t.common.remove}
                  </Button>
                </div>
              </div>
            ))
          )
        }
      </Loaded>
      <Sheet
        title={editing?.id ? t.plans.edit : t.plans.add}
        open={Boolean(editing)}
        onClose={() => setEditing(undefined)}
      >
        {editing && <PlanEditor plan={editing} onDone={() => setEditing(undefined)} />}
      </Sheet>
      <Confirm
        open={Boolean(removing)}
        onClose={() => setRemoving(undefined)}
        title={t.plans.removeTitle(removing?.title ?? "")}
        yes={t.common.remove}
        danger
        busy={remove.isPending}
        onYes={() => removing && remove.mutate(removing.id)}
      />
    </Page>
  );
}
