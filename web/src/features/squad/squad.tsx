import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { useAcademy, usePlace } from "../../app/session";
import type { BatchView, StudentRow } from "../../data/gen/academy";
import { read } from "../../data/queries";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, Chips, LinkButton, SelectField, TextField } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Badge, Empty, List, Loaded, Page, Row } from "../../ui/layout";
import { SkillName } from "../notes/note-card";

type Order = "name" | "form" | "attendance" | "tag";

const lowest = -1;

const sorts: Record<Order, (a: StudentRow, b: StudentRow) => number> = {
  name: (a, b) => a.name.localeCompare(b.name),
  form: (a, b) => (b.form.dip ? 1 : 0) - (a.form.dip ? 1 : 0) || a.form.change - b.form.change,
  attendance: (a, b) => (b.attendance ?? lowest) - (a.attendance ?? lowest),
  tag: (a, b) =>
    (a.top_tag?.skill ?? "~").localeCompare(b.top_tag?.skill ?? "~") ||
    (b.top_tag?.hits ?? 0) - (a.top_tag?.hits ?? 0),
};

function Fact({ person, order, sport }: { person: StudentRow; order: Order; sport: string }) {
  if (order === "attendance")
    return person.attendance === undefined || person.attendance === null
      ? t.squad.noSessions
      : t.squad.attends(person.attendance);
  if (order === "tag")
    return person.top_tag ? (
      <>
        <SkillName sport={sport} skill={person.top_tag.skill} />,{" "}
        {t.trend.times(person.top_tag.hits)}
      </>
    ) : (
      t.trend.empty
    );
  if (order === "form")
    return person.form.matches[0]
      ? person.form.matches
          .slice(0, 5)
          .map((m) => m.text)
          .join(", ")
      : t.squad.noMatches;
  return [t.roles[person.role], person.age && t.squad.age(person.age)].filter(Boolean).join(", ");
}

export function Squad() {
  const { side } = usePlace();
  const { path, sport } = useAcademy();
  const people = useQuery(read<StudentRow[]>(`${path}/people`));
  const batches = useQuery(read<BatchView[]>(`${path}/batches`));
  const [find, setFind] = useState("");
  const [batch, setBatch] = useState("");
  const [role, setRole] = useState("");
  const [order, setOrder] = useState<Order>("name");
  const [comparing, setComparing] = useState<string[]>();
  const roles = [...new Set(people.data?.map((p) => p.role).filter(Boolean))];
  const pick = (id: string) =>
    setComparing((now = []) =>
      now.includes(id) ? now.filter((x) => x !== id) : [...now, id].slice(-2),
    );
  return (
    <Page
      title={t.nav.squad}
      help={t.help.squad}
      wide
      actions={
        side === "head" && (
          <LinkButton to="/academy/students/new" kind="primary" size="sm" icon="Plus">
            {t.students.add}
          </LinkButton>
        )
      }
    >
      <div className="hz-quick">
        <Link to="/teams">
          <Icon name="Star" />
          {t.teams.title}
        </Link>
        <Link to="/report-cards">
          <Icon name="FileText" />
          {t.reports.title}
        </Link>
        <Link to="/analysis">
          <Icon name="TrendingUp" />
          {t.analysis.title}
        </Link>
        <button
          type="button"
          aria-pressed={Boolean(comparing)}
          onClick={() => setComparing(comparing ? undefined : [])}
        >
          <Icon name="ArrowLeftRight" />
          {t.squad.compare}
        </button>
      </div>
      <TextField label={t.squad.find} type="search" icon="Search" value={find} onChange={setFind} />
      {(batches.data?.length ?? 0) > 1 && (
        <Chips
          label={t.schedule.batch}
          value={batch}
          onChange={setBatch}
          options={[
            { value: "", label: t.common.all },
            ...(batches.data ?? []).map((b) => ({ value: b.id, label: b.name })),
          ]}
        />
      )}
      <div className="hz-grid2">
        <SelectField
          label={t.squad.role}
          value={role}
          onChange={setRole}
          options={[
            { value: "", label: t.common.all },
            ...roles.map((r) => ({ value: r, label: t.roles[r] ?? r })),
          ]}
        />
        <SelectField
          label={t.squad.sort}
          value={order}
          onChange={setOrder}
          options={(Object.keys(sorts) as Order[]).map((key) => ({
            value: key,
            label: t.squad.sorts[key],
          }))}
        />
      </div>
      <Loaded from={people} rows={8}>
        {(rows) => {
          if (rows.length === 0)
            return (
              <Empty
                icon="Users"
                title={t.squad.empty}
                action={
                  side === "head" && (
                    <LinkButton to="/academy/students/new" kind="primary" icon="UserPlus">
                      {t.students.add}
                    </LinkButton>
                  )
                }
              >
                {t.squad.emptyHelp}
              </Empty>
            );
          const seen = rows
            .filter(
              (p) =>
                (!batch || p.batches.includes(batch)) &&
                (!role || p.role === role) &&
                p.name.toLowerCase().includes(find.trim().toLowerCase()),
            )
            .sort(sorts[order]);
          return (
            <>
              <div className="hz-row hz-between">
                <span className="text-muted">
                  {comparing ? t.squad.pickTwo : t.count.players(seen.length)}
                </span>
                {comparing?.length === 2 ? (
                  <LinkButton
                    to={`/compare/${comparing[0]}/${comparing[1]}`}
                    kind="primary"
                    size="sm"
                  >
                    {t.squad.compare}
                  </LinkButton>
                ) : (
                  comparing && (
                    <Button size="sm" icon="X" onClick={() => setComparing(undefined)}>
                      {t.common.cancel}
                    </Button>
                  )
                )}
              </div>
              {seen.length === 0 && (
                <Empty icon="Search" title={t.squad.nobody}>
                  {t.squad.nobodyHelp}
                </Empty>
              )}
              <List>
                {seen.map((person) => (
                  <Row
                    key={person.id}
                    lead={<Avatar id={person.id} />}
                    title={person.name}
                    sub={<Fact person={person} order={order} sport={sport} />}
                    to={comparing ? undefined : `/people/${person.id}`}
                    onPick={comparing && (() => pick(person.id))}
                    pressed={comparing?.includes(person.id)}
                    end={
                      comparing?.includes(person.id) ? (
                        <Icon name="Check" />
                      ) : (
                        person.form.dip && (
                          <Badge tone="warn" icon="ArrowDownRight">
                            {t.squad.dip}
                          </Badge>
                        )
                      )
                    }
                  />
                ))}
              </List>
            </>
          );
        }}
      </Loaded>
    </Page>
  );
}
