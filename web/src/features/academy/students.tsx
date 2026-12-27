import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useParam } from "../../app/params";
import { useAcademy } from "../../app/session";
import { call, download } from "../../data/client";
import type {
  ImportCheck,
  ImportResult,
  ImportRow,
  ImportSummary,
  StudentInput,
  StudentRow,
  StudentView,
} from "../../data/gen/academy";
import { read, send, useSave } from "../../data/queries";
import { ago } from "../../lib/format";
import { newId } from "../../lib/id";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, LinkButton, ManyChips, SelectField, Switch, TextField } from "../../ui/controls";
import { FileDrop } from "../../ui/file";
import { useForm } from "../../ui/form";
import { Icon } from "../../ui/icon";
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
  Tile,
} from "../../ui/layout";
import { roles } from "../onboarding/roles";
import { useBatches } from "../schedule/session-form";

export function Students() {
  const { path } = useAcademy();
  const [archived, setArchived] = useState(false);
  const people = useQuery(
    read<StudentRow[]>(`${path}/people${archived ? "?status=archived" : ""}`),
  );
  return (
    <Page
      title={t.students.title}
      help={t.help.students}
      back="/academy"
      actions={
        <LinkButton to="/academy/students/new" kind="primary" size="sm" icon="Plus">
          {t.common.add}
        </LinkButton>
      }
    >
      <List>
        <Row
          lead={<Tile name="FilePlus" />}
          title={t.students.import}
          sub={t.students.importHelp}
          to="/academy/import"
        />
        <Row
          lead={<Tile name="UserPlus" />}
          title={t.requests.title}
          sub={t.students.requestsHelp}
          to="/academy/requests"
        />
      </List>
      <Switch label={t.students.archived} checked={archived} onChange={setArchived} />
      <Loaded from={people}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="Users" title={archived ? t.students.noArchived : t.squad.empty}>
              {t.students.emptyHelp}
            </Empty>
          ) : (
            <List>
              {rows.map((p) => (
                <Row
                  key={p.id}
                  to={`/people/${p.id}`}
                  lead={<Avatar id={p.id} />}
                  title={p.name}
                  sub={[t.roles[p.role], p.age && t.squad.age(p.age)].filter(Boolean).join(", ")}
                  end={
                    p.batches.length === 0 && !archived ? (
                      <Badge tone="warn">{t.students.noBatch}</Badge>
                    ) : undefined
                  }
                />
              ))}
            </List>
          )
        }
      </Loaded>
    </Page>
  );
}

function StudentForm({ student }: { student?: StudentView }) {
  const { path, sport } = useAcademy();
  const navigate = useNavigate();
  const batches = useBatches();
  const { values, set, bind } = useForm<StudentInput>({
    name: student?.name ?? "",
    birth_date: student?.birth_date ?? "",
    role: student?.role ?? "",
    attributes: student?.attributes ?? {},
    guardian_name: student?.guardian_name ?? "",
    guardian_email: student?.guardian_email ?? "",
    batches: student?.batches ?? [],
  });
  const save = useSave(
    () =>
      student
        ? send<StudentView>("PATCH", `${path}/people/${student.id}`, values)
        : send<StudentView>("POST", `${path}/people`, values),
    {
      refresh: [`${path}/people`, `${path}/batches`],
      done: t.common.saved,
      after: ({ id }) => void navigate({ to: `/people/${id}` }),
    },
  );
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <TextField label={t.students.name} required maxLength={80} {...bind("name")} />
      <TextField label={t.onboarding.born} type="date" required {...bind("birth_date")} />
      <SelectField
        label={t.squad.role}
        options={[
          { value: "", label: t.common.notSet },
          ...(roles[sport] ?? []).map((r) => ({ value: r, label: t.roles[r] ?? r })),
        ]}
        {...bind("role")}
      />
      <div>
        <div className="hz-label mb-2">{t.academy.batches}</div>
        <ManyChips
          label={t.academy.batches}
          value={values.batches}
          onChange={(next) => set({ batches: next })}
          options={(batches.data ?? []).map((b) => ({ value: b.id, label: b.name }))}
        />
      </div>
      <TextField label={t.students.guardianName} maxLength={80} {...bind("guardian_name")} />
      <TextField label={t.students.guardianEmail} type="email" {...bind("guardian_email")} />
      <Button type="submit" kind="primary" full busy={save.isPending}>
        {t.common.save}
      </Button>
    </form>
  );
}

export const NewStudent = () => (
  <Page title={t.students.add} help={t.help.newStudent} back>
    <StudentForm />
  </Page>
);

export function EditStudent() {
  const { path } = useAcademy();
  const student = useQuery(read<StudentView>(`${path}/people/${useParam("person")}`));
  return (
    <Page title={t.students.edit} back>
      <Loaded from={student}>{(s) => <StudentForm key={s.id} student={s} />}</Loaded>
    </Page>
  );
}

type Line = ImportCheck & { key: string };

const columns: { key: keyof ImportRow; label: string; type?: string }[] = [
  { key: "name", label: t.students.name },
  { key: "birth_date", label: t.onboarding.born, type: "date" },
  { key: "role", label: t.squad.role },
  { key: "batch", label: t.schedule.batch },
  { key: "guardian_name", label: t.students.guardianName },
  { key: "guardian_email", label: t.students.guardianEmail, type: "email" },
];

const bare = (line: Line): ImportRow => ({
  name: line.name,
  birth_date: line.birth_date,
  role: line.role,
  batch: line.batch,
  guardian_name: line.guardian_name,
  guardian_email: line.guardian_email,
});

function PastImports() {
  const { path } = useAcademy();
  const past = useQuery(read<ImportSummary[]>(`${path}/imports`));
  const undo = useSave((id: string) => send("POST", `${path}/imports/${id}/undo`), {
    refresh: [`${path}/imports`, `${path}/people`],
    done: t.imports.undone,
  });
  if (!past.data?.length) return null;
  return (
    <Section title={t.imports.past}>
      <List>
        {past.data.map((item) => (
          <Row
            key={item.id}
            title={t.imports.added(item.added)}
            sub={ago(item.created_at)}
            end={
              item.undone ? (
                <Badge>{t.imports.wasUndone}</Badge>
              ) : (
                item.can_undo && (
                  <Button
                    size="sm"
                    icon="RotateCcw"
                    busy={undo.isPending && undo.variables === item.id}
                    onClick={() => undo.mutate(item.id)}
                  >
                    {t.common.undo}
                  </Button>
                )
              )
            }
          />
        ))}
      </List>
    </Section>
  );
}

export function ImportStudents() {
  const { path } = useAcademy();
  const [lines, setLines] = useState<Line[]>();
  const template = useSave(() => download(`${path}/imports/template`, "students-template.xlsx"));
  const preview = useSave(
    async (file: File) => {
      const reply = await call(`${path}/imports/preview`, { method: "POST", body: file });
      return (await reply.json()) as ImportCheck[];
    },
    { after: (rows) => setLines(rows.map((row) => ({ ...row, key: newId() }))) },
  );
  const run = useSave(
    () => {
      const rows = (lines ?? []).filter((l) => !l.duplicate).map(bare);
      return send<ImportResult>("POST", `${path}/imports`, { rows });
    },
    {
      refresh: [`${path}/imports`, `${path}/people`, `${path}/batches`],
      after: () => setLines(undefined),
    },
  );
  const change = (key: string, patch: Partial<ImportRow>) =>
    setLines(lines?.map((l) => (l.key === key ? { ...l, ...patch } : l)));
  const wrong = lines?.filter((l) => l.problems.length > 0) ?? [];
  const same = lines?.filter((l) => l.duplicate && l.problems.length === 0) ?? [];
  const fine = lines?.filter((l) => !l.duplicate && l.problems.length === 0) ?? [];
  return (
    <Page title={t.students.import} help={t.help.import} back="/academy/students" wide>
      {!lines && (
        <>
          <Button icon="FileDown" full busy={template.isPending} onClick={() => template.mutate()}>
            {t.imports.template}
          </Button>
          <FileDrop
            accept=".xlsx"
            title={t.imports.drop}
            help={t.imports.dropHelp}
            pick={t.imports.pick}
            busy={preview.isPending}
            onFile={(file) => preview.mutate(file)}
          />
          {run.data && (
            <Banner tone="good" icon="Check">
              {t.imports.done(run.data.added, run.data.skipped)}
            </Banner>
          )}
          <PastImports />
        </>
      )}
      {lines && (
        <>
          <p className="m-0" role="status">
            {t.imports.summary(fine.length, wrong.length, same.length)}
          </p>
          {wrong.map((line) => (
            <Card key={line.key}>
              {line.problems.map((problem) => (
                <p key={problem} className="hz-row gap-2 text-live mt-0 mb-3">
                  <Icon name="CircleAlert" />
                  {problem}
                </p>
              ))}
              <div className="grid gap-3 grid-cols-1 md:grid-cols-3">
                {columns.map(({ key, label, type }) => (
                  <TextField
                    key={key}
                    label={label}
                    type={type}
                    value={line[key]}
                    onChange={(value) => change(line.key, { [key]: value })}
                  />
                ))}
              </div>
              <div className="mt-3">
                <Button
                  size="sm"
                  kind="quiet"
                  onClick={() => setLines(lines.filter((l) => l !== line))}
                >
                  {t.imports.skip}
                </Button>
              </div>
            </Card>
          ))}
          {wrong.length > 0 && <CheckAgain lines={lines} onChecked={setLines} />}
          {[...fine, ...same].length > 0 && (
            <List>
              {[...fine, ...same].map((line) => (
                <Row
                  key={line.key}
                  title={line.name}
                  sub={[line.birth_date, line.role, line.batch].filter(Boolean).join(", ")}
                  end={
                    line.duplicate ? (
                      <Badge tone="warn">{t.imports.same}</Badge>
                    ) : (
                      <Badge tone="good" icon="Check">
                        {t.imports.ready}
                      </Badge>
                    )
                  }
                />
              ))}
            </List>
          )}
          <Button
            kind="primary"
            full
            disabled={wrong.length > 0 || fine.length === 0}
            busy={run.isPending}
            onClick={() => run.mutate()}
          >
            {t.imports.run(fine.length)}
          </Button>
          <Button full kind="quiet" onClick={() => setLines(undefined)}>
            {t.common.cancel}
          </Button>
        </>
      )}
    </Page>
  );
}

function CheckAgain({ lines, onChecked }: { lines: Line[]; onChecked: (lines: Line[]) => void }) {
  const { path } = useAcademy();
  const check = useSave(
    () => send<ImportCheck[]>("POST", `${path}/imports/check`, { rows: lines.map(bare) }),
    { after: (rows) => onChecked(rows.map((row) => ({ ...row, key: newId() }))) },
  );
  return (
    <Button icon="RefreshCw" full busy={check.isPending} onClick={() => check.mutate()}>
      {t.imports.check}
    </Button>
  );
}
