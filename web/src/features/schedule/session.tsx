import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useParam } from "../../app/params";
import { useAcademy } from "../../app/session";
import type { PlanView, RegisterView } from "../../data/gen/schedule";
import { replaceable } from "../../data/outbox";
import { keyOf, read, send, useSave } from "../../data/queries";
import { clock, longDay } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, TextField } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import { Banner, Empty, Loaded, Page } from "../../ui/layout";
import { buzz } from "../../ui/motion";
import { Confirm, MenuButton, Sheet } from "../../ui/overlay";
import { toast } from "../../ui/toast";
import { DrillList } from "./plans";
import { NewSessionForm, SessionForm } from "./session-form";

type Status = "present" | "absent" | "late";

const turn: Record<Status, Status> = { present: "absent", absent: "late", late: "present" };
const marks: Record<Status, IconName> = { present: "Check", absent: "X", late: "Clock" };

function Register({ view, path }: { view: RegisterView; path: string }) {
  const client = useQueryClient();
  const navigate = useNavigate();
  const [changed, setChanged] = useState<Record<string, Status>>({});
  const statusOf = (id: string, saved: string) => changed[id] ?? (saved as Status);
  const here = view.marks.filter((m) => statusOf(m.person_id, m.status) !== "absent").length;
  const save = async () => {
    const next = view.marks.map((m) => ({ ...m, status: statusOf(m.person_id, m.status) }));
    client.setQueryData(keyOf(`${path}/attendance`), { ...view, taken: true, marks: next });
    await replaceable({
      lane: `attendance/${view.session.id}`,
      label: t.attendance.parcel(view.session.title),
      method: "PUT",
      path: `${path}/attendance`,
      body: { marks: Object.fromEntries(next.map((m) => [m.person_id, m.status])) },
      refresh: [path.slice(0, path.lastIndexOf("/"))],
    });
    buzz([10, 30, 10]);
    toast({ title: t.attendance.saved(here, view.marks.length) });
    await navigate({ to: "/" });
  };
  if (view.marks.length === 0)
    return (
      <Empty icon="Users" title={t.attendance.nobody}>
        {t.attendance.nobodyHelp}
      </Empty>
    );
  return (
    <>
      <div className="hz-row hz-between">
        <h2 className="hz-h type-title">{t.attendance.title}</h2>
        <span className="type-figure" aria-live="polite">
          {t.attendance.here(here, view.marks.length)}
        </span>
      </div>
      {view.editable ? (
        <p className="type-callout text-muted m-0">{t.attendance.help}</p>
      ) : (
        <Banner icon="Lock">{t.attendance.closed}</Banner>
      )}
      <div className="hz-att">
        {view.marks.map((mark) => {
          const status = statusOf(mark.person_id, mark.status);
          return (
            <button
              key={mark.person_id}
              type="button"
              className={status}
              disabled={!view.editable}
              onClick={() => {
                buzz(8);
                setChanged({ ...changed, [mark.person_id]: turn[status] });
              }}
            >
              <Avatar id={mark.person_id} size="sm" />
              <span className="min-w-0">
                <b className="hz-trunc block type-label">{mark.name}</b>
                <span className="st">
                  <Icon name={marks[status]} />
                  {t.attendance.status[status]}
                </span>
                {mark.answer === "out" && (
                  <span className="type-callout text-muted block">{t.attendance.saidOut}</span>
                )}
              </span>
            </button>
          );
        })}
      </div>
      {view.editable && (
        <Button kind="primary" size="lg" full onClick={() => void save()}>
          {t.attendance.save}
        </Button>
      )}
    </>
  );
}

function PlanOf({ id }: { id: string }) {
  const { path } = useAcademy();
  const plans = useQuery(read<PlanView[]>(`${path}/plans`));
  const plan = plans.data?.find((p) => p.id === id);
  return plan ? <DrillList plan={plan} /> : null;
}

export function SessionScreen() {
  const { path: academy, timezone, sport } = useAcademy();
  const id = useParam("session");
  const path = `${academy}/sessions/${id}`;
  const view = useQuery(read<RegisterView>(`${path}/attendance`));
  const [sheet, setSheet] = useState<"" | "edit" | "cancel">("");
  const [reason, setReason] = useState("");
  const cancel = useSave(() => send("POST", `${path}/cancel`, { reason }), {
    refresh: [`${academy}/sessions`],
    done: t.schedule.cancelDone,
    after: () => setSheet(""),
  });
  const session = view.data?.session;
  const off = session?.status === "cancelled";
  return (
    <Page
      title={session?.title ?? t.schedule.session}
      back
      heading={
        <div className="mb-5">
          <h1 className="hz-h type-title-xl wrap-anywhere">
            {session?.title ?? t.schedule.session}
          </h1>
          {session && (
            <p className="text-muted m-0 mt-1">
              {longDay(session.starts_at, timezone)}, {clock(session.starts_at, timezone)} to{" "}
              {clock(session.ends_at, timezone)}
            </p>
          )}
        </div>
      }
      actions={
        session &&
        !off && (
          <MenuButton
            label={t.schedule.session}
            actions={[
              { label: t.schedule.change, icon: "Pencil", onPick: () => setSheet("edit") },
              {
                label: t.schedule.cancel,
                icon: "CircleX",
                danger: true,
                onPick: () => setSheet("cancel"),
              },
            ]}
          />
        )
      }
    >
      <Loaded from={view} rows={6}>
        {(data) => (
          <>
            {off && (
              <Banner tone="bad" icon="CircleX">
                {t.schedule.cancelledWhy(data.session.cancel_reason)}
              </Banner>
            )}
            {data.session.plan_id && <PlanOf id={data.session.plan_id} />}
            {!off && <Register key={data.session.attendance_at} view={data} path={path} />}
            <Sheet title={t.schedule.change} open={sheet === "edit"} onClose={() => setSheet("")}>
              <SessionForm session={data.session} batches={[]} onDone={() => setSheet("")} />
            </Sheet>
          </>
        )}
      </Loaded>
      <Confirm
        open={sheet === "cancel"}
        onClose={() => setSheet("")}
        title={t.schedule.cancelTitle}
        yes={t.schedule.cancel}
        no={t.schedule.keep}
        danger
        busy={cancel.isPending}
        onYes={() => cancel.mutate()}
      >
        <p className="mt-0">{t.schedule.cancelHelp}</p>
        <TextField
          label={t.schedule.reason}
          placeholder={t.schedule.reasons[sport]}
          maxLength={200}
          value={reason}
          onChange={setReason}
        />
      </Confirm>
    </Page>
  );
}

export function NewSession() {
  const navigate = useNavigate();
  return (
    <Page title={t.schedule.add} help={t.help.session} back>
      <NewSessionForm onDone={() => void navigate({ to: "/schedule" })} />
    </Page>
  );
}
