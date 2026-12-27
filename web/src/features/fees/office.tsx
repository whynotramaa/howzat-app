import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAsk, useParam } from "../../app/params";
import { useAcademy } from "../../app/session";
import type { StudentRow } from "../../data/gen/academy";
import type { ListEntriesRow } from "../../data/gen/db";
import type { AssignInput, EntryInput, Item, ItemView, Plan, PlanInput } from "../../data/gen/fees";
import { read, send, useSave } from "../../data/queries";
import { fullDate, isoDay, money, monthOf, toMinor } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, Chips, LinkButton, Segmented, SelectField, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Card, Empty, List, Loaded, Page, Row, Section, Stat } from "../../ui/layout";
import { Confirm, Sheet } from "../../ui/overlay";
import { pickFrom, useBatches } from "../schedule/session-form";
import { Entries, FeeBadge, FeeFacts } from "./bits";

const statuses = ["", "overdue", "due", "part_paid", "paid", "waived"];

function monthsAround(now: Date) {
  return Array.from({ length: 14 }, (_, i) => {
    const month = new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth() + 1 - i, 1));
    return { value: month.toISOString().slice(0, 7), label: monthOf(month) };
  });
}

export function Fees() {
  const { path, currency } = useAcademy();
  const person = useAsk("person");
  const [status, setStatus] = useState("");
  const [month, setMonth] = useState("");
  const fees = useQuery(
    read<Item[]>(`${path}/fees?person=${person}&status=${status}&month=${month}`),
  );
  const total = (key: "paid" | "left") => fees.data?.reduce((sum, i) => sum + i[key], 0) ?? 0;
  return (
    <Page
      title={t.fees.title}
      help={t.help.fees}
      back={person ? true : "/academy"}
      wide
      actions={
        <LinkButton to="/academy/fees/plans" size="sm" icon="Settings">
          {t.fees.plans}
        </LinkButton>
      }
    >
      <Chips
        label={t.fees.show}
        value={status}
        onChange={setStatus}
        options={statuses.map((s) => ({
          value: s,
          label: s ? (t.fees.status[s] ?? s) : t.common.all,
        }))}
      />
      <SelectField
        label={t.fees.month}
        value={month}
        onChange={setMonth}
        options={[{ value: "", label: t.fees.allMonths }, ...monthsAround(new Date())]}
      />
      <Loaded from={fees}>
        {(items) =>
          items.length === 0 ? (
            <Empty
              icon="Receipt"
              title={t.fees.empty}
              action={
                <LinkButton to="/academy/fees/plans" kind="primary">
                  {t.fees.plans}
                </LinkButton>
              }
            >
              {t.fees.emptyHelp}
            </Empty>
          ) : (
            <>
              <Card>
                <div className="hz-grid2">
                  <Stat label={t.fees.collected} value={money(total("paid"), currency)} />
                  <Stat label={t.fees.left} value={money(total("left"), currency)} />
                </div>
              </Card>
              <List>
                {items.map((item) => (
                  <Row
                    key={item.id}
                    to={`/academy/fees/${item.id}`}
                    lead={<Avatar id={item.person_id} size="sm" />}
                    title={item.name}
                    sub={`${money(item.left || item.amount, item.currency)}. ${t.fees.dueOn(fullDate(item.due_on))}`}
                    end={<FeeBadge status={item.status} />}
                  />
                ))}
              </List>
            </>
          )
        }
      </Loaded>
    </Page>
  );
}

function EntryForm({ item, onDone }: { item: Item; onDone: () => void }) {
  const { path, timezone } = useAcademy();
  const { values, bind } = useForm({
    kind: "payment" as "payment" | "waiver",
    amount: String(item.left / 10 ** (String(toMinor("1", item.currency)).length - 1)),
    paid_on: isoDay(new Date(), timezone),
    method: t.fees.methods[0] ?? "",
    reference: "",
  });
  const minor = toMinor(values.amount, item.currency);
  const save = useSave(
    () => {
      const input: EntryInput = { ...values, amount: minor ?? 0 };
      return send("POST", `${path}/fees/${item.id}/entries`, input);
    },
    { refresh: [`${path}/fees`, `${path}/overview`], done: t.common.saved, after: onDone },
  );
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <Segmented
        label={t.fees.kind}
        options={[
          { value: "payment", label: t.fees.kinds.payment ?? "" },
          { value: "waiver", label: t.fees.kinds.waiver ?? "" },
        ]}
        {...bind("kind")}
      />
      <p className="type-callout text-muted m-0">{t.fees.kindHelp[values.kind]}</p>
      <TextField
        label={t.fees.amountIn(item.currency)}
        inputMode="decimal"
        required
        error={minor === undefined ? t.fees.badAmount : undefined}
        {...bind("amount")}
      />
      <TextField label={t.fees.date} type="date" required {...bind("paid_on")} />
      {values.kind === "payment" && (
        <Chips
          label={t.fees.method}
          options={t.fees.methods.map((m) => ({ value: m, label: m }))}
          {...bind("method")}
        />
      )}
      <TextField
        label={t.fees.reference}
        help={t.fees.referenceHelp}
        maxLength={80}
        {...bind("reference")}
      />
      <Button type="submit" kind="primary" full disabled={!minor} busy={save.isPending}>
        {t.common.save}
      </Button>
    </form>
  );
}

export function Fee() {
  const { path } = useAcademy();
  const fee = useQuery(read<ItemView>(`${path}/fees/${useParam("fee")}`));
  const [adding, setAdding] = useState(false);
  const [wrong, setWrong] = useState<ListEntriesRow>();
  const reverse = useSave((id: string) => send("POST", `${path}/fee-entries/${id}/reverse`), {
    refresh: [`${path}/fees`, `${path}/overview`],
    after: () => setWrong(undefined),
  });
  return (
    <Page title={fee.data?.item.name ?? t.fees.title} back>
      <Loaded from={fee}>
        {({ item, entries }) => (
          <>
            <p className="m-0 text-muted">{`${item.plan}, ${item.label}`}</p>
            <FeeFacts item={item} />
            {item.left > 0 && (
              <Button kind="primary" full icon="Plus" onClick={() => setAdding(true)}>
                {t.fees.record}
              </Button>
            )}
            <Section title={t.fees.entries}>
              <Entries entries={entries} currency={item.currency} onReverse={setWrong} />
            </Section>
            <Sheet title={t.fees.record} open={adding} onClose={() => setAdding(false)}>
              <EntryForm item={item} onDone={() => setAdding(false)} />
            </Sheet>
          </>
        )}
      </Loaded>
      <Confirm
        open={Boolean(wrong)}
        onClose={() => setWrong(undefined)}
        title={t.fees.reverseTitle}
        yes={t.fees.reverse}
        danger
        busy={reverse.isPending}
        onYes={() => wrong && reverse.mutate(wrong.id)}
      >
        {t.fees.reverseHelp}
      </Confirm>
    </Page>
  );
}

function PlanForm({ onDone }: { onDone: () => void }) {
  const { path, currency } = useAcademy();
  const { values, bind } = useForm({ name: "", amount: "", cycle: "monthly", due_day: "5" });
  const minor = toMinor(values.amount, currency);
  const save = useSave(
    () => {
      const input: PlanInput = { ...values, amount: minor ?? 0, due_day: Number(values.due_day) };
      return send("POST", `${path}/fee-plans`, input);
    },
    { refresh: [`${path}/fee-plans`], done: t.common.saved, after: onDone },
  );
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <TextField label={t.plans.name} required maxLength={60} {...bind("name")} />
      <TextField
        label={t.fees.amountIn(currency)}
        inputMode="decimal"
        required
        error={values.amount && minor === undefined ? t.fees.badAmount : undefined}
        {...bind("amount")}
      />
      <SelectField
        label={t.fees.cycle}
        options={Object.entries(t.fees.cycles).map(([value, label]) => ({ value, label }))}
        {...bind("cycle")}
      />
      <TextField
        label={t.fees.dueDay}
        help={t.fees.dueDayHelp}
        type="number"
        min="1"
        max="28"
        required
        {...bind("due_day")}
      />
      <Button type="submit" kind="primary" full disabled={!minor} busy={save.isPending}>
        {t.common.save}
      </Button>
    </form>
  );
}

function AssignForm({ plan, onDone }: { plan: Plan; onDone: () => void }) {
  const { path, timezone } = useAcademy();
  const batches = useBatches();
  const people = useQuery(read<StudentRow[]>(`${path}/people`));
  const { values, bind } = useForm<AssignInput>({
    batch_id: "",
    person_id: "",
    starts_on: isoDay(new Date(), timezone),
  });
  const save = useSave(() => send("POST", `${path}/fee-plans/${plan.id}/assignments`, values), {
    refresh: [`${path}/fee-plans`, `${path}/fees`, `${path}/overview`],
    done: t.common.saved,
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
      <SelectField
        label={t.reports.forBatch}
        options={pickFrom(batches.data, t.reports.onePlayer)}
        {...bind("batch_id")}
      />
      {!values.batch_id && (
        <SelectField
          label={t.reports.player}
          options={pickFrom(people.data, t.reports.choose)}
          {...bind("person_id")}
        />
      )}
      <TextField label={t.timetable.from} type="date" required {...bind("starts_on")} />
      <Button
        type="submit"
        kind="primary"
        full
        disabled={!values.batch_id && !values.person_id}
        busy={save.isPending}
      >
        {t.fees.assign}
      </Button>
    </form>
  );
}

export function FeePlans() {
  const { path } = useAcademy();
  const plans = useQuery(read<Plan[]>(`${path}/fee-plans`));
  const batches = useBatches();
  const people = useQuery(read<StudentRow[]>(`${path}/people`));
  const [adding, setAdding] = useState(false);
  const [assigning, setAssigning] = useState<Plan>();
  const [archiving, setArchiving] = useState<Plan>();
  const refresh = [`${path}/fee-plans`, `${path}/fees`];
  const unassign = useSave((id: string) => send("DELETE", `${path}/fee-assignments/${id}`), {
    refresh,
  });
  const archive = useSave((id: string) => send("DELETE", `${path}/fee-plans/${id}`), {
    refresh,
    after: () => setArchiving(undefined),
  });
  return (
    <Page
      title={t.fees.plans}
      help={t.help.feePlans}
      back="/academy/fees"
      actions={
        <Button kind="primary" size="sm" icon="Plus" onClick={() => setAdding(true)}>
          {t.fees.addPlan}
        </Button>
      }
    >
      <Loaded from={plans}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="Receipt" title={t.fees.noPlans}>
              {t.fees.noPlansHelp}
            </Empty>
          ) : (
            rows.map((plan) => (
              <Section
                key={plan.id}
                title={plan.name}
                action={<b className="type-figure">{money(plan.amount, plan.currency)}</b>}
              >
                <p className="text-muted m-0">
                  {t.fees.planLine(t.fees.cycles[plan.cycle] ?? plan.cycle, plan.due_day)}
                </p>
                {plan.assignments.length > 0 && (
                  <List>
                    {plan.assignments.map((a) => (
                      <Row
                        key={a.id}
                        title={
                          (a.batch_id
                            ? batches.data?.find((b) => b.id === a.batch_id)
                            : people.data?.find((p) => p.id === a.person_id)
                          )?.name ?? t.common.unknownDash
                        }
                        sub={t.fees.since(fullDate(a.starts_on))}
                        end={
                          <Button
                            size="sm"
                            busy={unassign.isPending && unassign.variables === a.id}
                            onClick={() => unassign.mutate(a.id)}
                          >
                            {t.fees.stop}
                          </Button>
                        }
                      />
                    ))}
                  </List>
                )}
                <div className="hz-actions">
                  <Button icon="Plus" onClick={() => setAssigning(plan)}>
                    {t.fees.assign}
                  </Button>
                  <Button onClick={() => setArchiving(plan)}>{t.common.remove}</Button>
                </div>
              </Section>
            ))
          )
        }
      </Loaded>
      <Sheet title={t.fees.addPlan} open={adding} onClose={() => setAdding(false)}>
        <PlanForm onDone={() => setAdding(false)} />
      </Sheet>
      <Sheet
        title={assigning?.name ?? ""}
        open={Boolean(assigning)}
        onClose={() => setAssigning(undefined)}
      >
        {assigning && <AssignForm plan={assigning} onDone={() => setAssigning(undefined)} />}
      </Sheet>
      <Confirm
        open={Boolean(archiving)}
        onClose={() => setArchiving(undefined)}
        title={t.plans.removeTitle(archiving?.name ?? "")}
        yes={t.common.remove}
        danger
        busy={archive.isPending}
        onYes={() => archiving && archive.mutate(archiving.id)}
      >
        {t.fees.archiveHelp}
      </Confirm>
    </Page>
  );
}
