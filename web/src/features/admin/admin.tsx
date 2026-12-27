import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { type ReactNode, useState } from "react";
import { useParam } from "../../app/params";
import { useMe } from "../../app/session";
import { startViewing } from "../../app/viewing";
import type { Academy, Status, ViewTicket } from "../../data/gen/admin";
import type { AdminPeopleRow, ListFailedJobsRow, ListProblemsRow } from "../../data/gen/db";
import { read, send, useSave } from "../../data/queries";
import { ago, fullDate, grouped, percent } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar, Crest } from "../../ui/brand";
import { Button, TextField } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import {
  Badge,
  Banner,
  Card,
  Empty,
  List,
  Loaded,
  Page,
  Row,
  Section,
  Stat,
  Tile,
} from "../../ui/layout";
import { Sheet } from "../../ui/overlay";

const sizes = ["B", "KB", "MB", "GB", "TB"];

function sizeOf(bytes: number): string {
  const step = bytes > 0 ? Math.min(sizes.length - 1, Math.floor(Math.log2(bytes) / 10)) : 0;
  return `${grouped(Math.round((bytes / 1024 ** step) * 10) / 10)} ${sizes[step]}`;
}

function AdminPage({
  title,
  help,
  back,
  children,
}: {
  title: string;
  help?: string;
  back: string;
  children: ReactNode;
}) {
  const me = useMe();
  return (
    <Page title={title} help={help} back={back}>
      {me.admin ? (
        children
      ) : (
        <Empty icon="Lock" title={t.states.denied}>
          {t.states.deniedHelp}
        </Empty>
      )}
    </Page>
  );
}

function ReasonForm({
  help,
  action,
  busy,
  onGive,
}: {
  help: string;
  action: string;
  busy: boolean;
  onGive: (reason: string) => void;
}) {
  const [reason, setReason] = useState("");
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        onGive(reason);
      }}
    >
      <p className="text-muted m-0">{help}</p>
      <TextField
        label={t.admin.reason}
        help={t.admin.reasonHelp}
        required
        maxLength={300}
        value={reason}
        onChange={setReason}
      />
      <Button type="submit" kind="primary" full busy={busy}>
        {action}
      </Button>
    </form>
  );
}

const glyphs: Record<string, IconName> = {
  google_sign_in: "Lock",
  email: "Mail",
  push: "Zap",
  backup: "Archive",
};

const spaced = (kind: string) => {
  const words = kind.replace(/[._-]+/g, " ");
  return words.charAt(0).toUpperCase() + words.slice(1);
};

function Health() {
  const status = useQuery(read<Status>("/admin/status"));
  return (
    <Loaded from={status} rows={2}>
      {({ features, backup, free_bytes, total_bytes }) => (
        <>
          {backup.problem && (
            <Banner tone="bad" icon="TriangleAlert">
              {backup.problem}
            </Banner>
          )}
          <Card>
            <div className="hz-grid2">
              <Stat label={t.admin.backup} value={backup.last ? ago(backup.last) : t.admin.never} />
              <Stat
                label={t.admin.space}
                value={sizeOf(free_bytes)}
                note={t.admin.freeOf(percent(free_bytes, total_bytes))}
              />
            </div>
          </Card>
          <Section title={t.admin.features}>
            <List>
              {features.map((feature) => (
                <Row
                  key={feature.name}
                  lead={<Tile name={glyphs[feature.name] ?? "Settings"} />}
                  title={t.admin.feature[feature.name] ?? feature.name}
                  sub={feature.missing.length > 0 && t.admin.missing(feature.missing)}
                  end={
                    <Badge tone={feature.enabled ? "good" : "draft"}>
                      {feature.enabled ? t.admin.on : t.admin.off}
                    </Badge>
                  }
                />
              ))}
            </List>
          </Section>
        </>
      )}
    </Loaded>
  );
}

function Academies() {
  const academies = useQuery(read<Academy[]>("/admin/academies"));
  return (
    <Section title={t.admin.academies}>
      <Loaded from={academies}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="Shield" title={t.admin.noAcademies} />
          ) : (
            <List>
              {rows.map((a) => (
                <Row
                  key={a.id}
                  to={`/admin/academies/${a.id}`}
                  lead={<Crest name={a.name} />}
                  title={a.name}
                  sub={[
                    t.sports[a.sport],
                    a.city,
                    t.count.players(a.students),
                    a.last_sync ? t.admin.synced(ago(a.last_sync)) : t.admin.neverSynced,
                  ]
                    .filter(Boolean)
                    .join(", ")}
                  end={
                    a.suspended_at ? (
                      <Badge tone="bad">{t.admin.suspended}</Badge>
                    ) : (
                      a.is_demo && <Badge>{t.admin.demo}</Badge>
                    )
                  }
                />
              ))}
            </List>
          )
        }
      </Loaded>
    </Section>
  );
}

function FailedJobs() {
  const jobs = useQuery(read<ListFailedJobsRow[]>("/admin/jobs"));
  const retry = useSave((id: string) => send("POST", `/admin/jobs/${id}/retry`), {
    refresh: ["/admin/jobs"],
    done: t.admin.retrying,
  });
  return (
    <Section title={t.admin.jobs}>
      <Loaded from={jobs} rows={1}>
        {(rows) =>
          rows.length === 0 ? (
            <p className="text-muted m-0">{t.admin.noJobs}</p>
          ) : (
            <List>
              {rows.map((job) => (
                <Row
                  key={job.id}
                  title={spaced(job.kind)}
                  sub={job.problem}
                  end={
                    <Button
                      size="sm"
                      icon="RefreshCw"
                      busy={retry.isPending && retry.variables === job.id}
                      onClick={() => retry.mutate(job.id)}
                    >
                      {t.common.tryAgain}
                    </Button>
                  }
                />
              ))}
            </List>
          )
        }
      </Loaded>
    </Section>
  );
}

function Problems() {
  const problems = useQuery(read<ListProblemsRow[]>("/admin/problems"));
  const close = useSave((id: string) => send("POST", `/admin/problems/${id}/close`), {
    refresh: ["/admin/problems"],
  });
  return (
    <Section title={t.admin.problems}>
      <Loaded from={problems} rows={1}>
        {(rows) =>
          rows.length === 0 ? (
            <p className="text-muted m-0">{t.admin.noProblems}</p>
          ) : (
            rows.map((problem) => (
              <Card key={problem.id}>
                <div className="hz-row hz-between gap-3">
                  <b>{problem.name}</b>
                  <span className="type-callout text-muted">{ago(problem.created_at)}</span>
                </div>
                <p className="wrap-anywhere whitespace-pre-wrap">{problem.message}</p>
                <p className="type-callout text-muted wrap-anywhere">
                  {[problem.app_version, problem.device, problem.sync_state]
                    .filter(Boolean)
                    .join(". ")}
                </p>
                {problem.closed_at ? (
                  <Badge tone="good" icon="Check">
                    {t.admin.closed}
                  </Badge>
                ) : (
                  <Button size="sm" icon="Check" onClick={() => close.mutate(problem.id)}>
                    {t.admin.close}
                  </Button>
                )}
              </Card>
            ))
          )
        }
      </Loaded>
    </Section>
  );
}

export const Admin = () => (
  <AdminPage title={t.settings.admin} help={t.admin.help} back="/settings">
    <Problems />
    <FailedJobs />
    <Academies />
    <Health />
  </AdminPage>
);

function ViewAsSheet({ person, onClose }: { person?: AdminPeopleRow; onClose: () => void }) {
  const navigate = useNavigate();
  const view = useSave(
    (reason: string) =>
      send<ViewTicket>("POST", "/admin/views", { person_id: person?.id ?? "", reason }),
    {
      after: (ticket) => {
        void navigate({ to: "/" }).then(() => startViewing(ticket));
      },
    },
  );
  return (
    <Sheet title={t.admin.viewAs(person?.name ?? "")} open={Boolean(person)} onClose={onClose}>
      <ReasonForm
        help={t.admin.viewAsHelp}
        action={t.admin.view}
        busy={view.isPending}
        onGive={(reason) => view.mutate(reason)}
      />
    </Sheet>
  );
}

function Suspension({ academy }: { academy: Academy }) {
  const [asking, setAsking] = useState(false);
  const at = `/admin/academies/${academy.id}/suspension`;
  const options = {
    refresh: ["/admin/academies"],
    done: t.common.saved,
    after: () => setAsking(false),
  };
  const suspend = useSave((reason: string) => send("POST", at, { reason }), options);
  const restore = useSave(() => send("DELETE", at), options);
  if (academy.suspended_at)
    return (
      <>
        <Banner tone="bad" icon="Lock">
          {t.admin.suspendedFor(academy.suspended_reason)}
        </Banner>
        <Button kind="primary" full busy={restore.isPending} onClick={() => restore.mutate()}>
          {t.admin.restore}
        </Button>
      </>
    );
  return (
    <>
      <Button kind="danger" icon="Lock" full onClick={() => setAsking(true)}>
        {t.admin.suspend}
      </Button>
      <Sheet title={t.admin.suspend} open={asking} onClose={() => setAsking(false)}>
        <ReasonForm
          help={t.admin.suspendHelp}
          action={t.admin.suspend}
          busy={suspend.isPending}
          onGive={(reason) => suspend.mutate(reason)}
        />
      </Sheet>
    </>
  );
}

const atOnce = 20;

function Found({
  rows,
  find,
  onPick,
}: {
  rows: AdminPeopleRow[];
  find: string;
  onPick: (person: AdminPeopleRow) => void;
}) {
  const [all, setAll] = useState(false);
  const found = rows.filter((p) => p.name.toLowerCase().includes(find.toLowerCase()));
  if (found.length === 0) return <Empty icon="Search" title={t.squad.nobody} />;
  return (
    <>
      <List>
        {found.slice(0, all ? undefined : atOnce).map((p) => (
          <Row
            key={p.id}
            lead={<Avatar id={p.id} size="sm" />}
            title={p.name}
            sub={(p.roles ?? "")
              .split(",")
              .map((role) => t.admin.role[role.trim()] ?? role)
              .join(", ")}
            end={<Icon name="Eye" />}
            onPick={() => onPick(p)}
          />
        ))}
      </List>
      {!all && found.length > atOnce && (
        <Button full onClick={() => setAll(true)}>
          {t.admin.showAll(found.length)}
        </Button>
      )}
    </>
  );
}

export function AdminAcademy() {
  const id = useParam("academy");
  const academies = useQuery(read<Academy[]>("/admin/academies"));
  const people = useQuery(read<AdminPeopleRow[]>(`/admin/academies/${id}/people`));
  const [viewing, setViewing] = useState<AdminPeopleRow>();
  const [find, setFind] = useState("");
  const academy = academies.data?.find((a) => a.id === id);
  return (
    <AdminPage title={academy?.name ?? t.admin.academies} back="/admin">
      <Loaded from={academies} rows={2}>
        {() =>
          academy ? (
            <Card>
              <div className="hz-grid2">
                <Stat label={t.admin.students} value={grouped(academy.students)} />
                <Stat label={t.admin.coaches} value={grouped(academy.coaches)} />
                <Stat
                  label={t.admin.matches}
                  value={grouped(academy.matches)}
                  note={t.admin.inMonth}
                />
                <Stat label={t.admin.notes} value={grouped(academy.notes)} note={t.admin.inMonth} />
                <Stat label={t.admin.audio} value={sizeOf(academy.bytes)} />
                <Stat label={t.admin.since} value={fullDate(academy.created_at)} />
              </div>
            </Card>
          ) : (
            <Empty icon="Search" title={t.states.missing} />
          )
        }
      </Loaded>
      <Section title={t.admin.people}>
        <TextField
          label={t.admin.findPerson}
          type="search"
          icon="Search"
          value={find}
          onChange={setFind}
        />
        <Loaded from={people}>
          {(rows) => <Found rows={rows} find={find} onPick={setViewing} />}
        </Loaded>
      </Section>
      {academy && <Suspension academy={academy} />}
      <ViewAsSheet person={viewing} onClose={() => setViewing(undefined)} />
    </AdminPage>
  );
}
