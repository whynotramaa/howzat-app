import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";
import { useParam } from "../../app/params";
import { useAcademy, usePlace } from "../../app/session";
import type { Pick, Suggestion } from "../../data/gen/lineup";
import type { Selection, SelectionInput, SuggestInput } from "../../data/gen/progress";
import { read, send, useSave } from "../../data/queries";
import { ago } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import {
  Button,
  IconButton,
  LinkButton,
  ManyChips,
  Segmented,
  SelectField,
  TextField,
} from "../../ui/controls";
import { Badge, Banner, Empty, List, Loaded, Page, Row, Section, Skeleton } from "../../ui/layout";
import { Confirm } from "../../ui/overlay";
import type { MatchRow } from "../matches/bits";
import { useBatches } from "../schedule/session-form";

const formations = ["4-3-3", "4-4-2", "3-5-2", "4-2-3-1"];

export function Teams() {
  const { academy, side } = usePlace();
  const staff = side !== "player";
  const path = `/academies/${academy?.id}/selections`;
  const teams = useQuery({ ...read<Selection[]>(path), enabled: Boolean(academy) });
  return (
    <Page
      title={t.teams.title}
      help={staff ? t.help.best : t.help.myBest}
      back
      actions={
        staff && (
          <LinkButton to="/teams/new" kind="primary" size="sm" icon="Plus">
            {t.teams.add}
          </LinkButton>
        )
      }
    >
      <Loaded from={teams}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty
              icon="Star"
              title={t.teams.empty}
              action={
                staff && (
                  <LinkButton to="/teams/new" kind="primary">
                    {t.teams.add}
                  </LinkButton>
                )
              }
            >
              {staff ? t.teams.emptyStaff : t.teams.emptyPlayer}
            </Empty>
          ) : (
            <List>
              {rows.map((team) => (
                <Row
                  key={team.id}
                  to={`/teams/${team.id}`}
                  title={team.title}
                  sub={`${t.count.players(team.picks.length)}, ${ago(team.published_at || team.created_at)}`}
                  end={!team.published_at && <Badge tone="draft">{t.match.status.draft}</Badge>}
                />
              ))}
            </List>
          )
        }
      </Loaded>
    </Page>
  );
}

type Plan = SuggestInput & { title: string };

function Builder({ team }: { team?: Selection }) {
  const { path, sport } = useAcademy();
  const navigate = useNavigate();
  const batches = useBatches();
  const matches = useQuery(read<MatchRow[]>(`${path}/matches`));
  const [plan, setPlan] = useState<Plan>({
    title: team?.title ?? "",
    batches: team?.batches ?? [],
    match_id: team?.match_id ?? "",
    formation: sport === "football" ? (formations[0] ?? "") : "",
    pins: team?.picks.map((p) => p.person_id) ?? [],
    removed: [],
  });
  const change = (patch: Partial<Plan>) => setPlan((now) => ({ ...now, ...patch }));
  const [found, setFound] = useState<Suggestion>();
  const { mutate: suggest, isPending } = useSave(
    ({ title: _, ...input }: Plan) => send<Suggestion>("POST", `${path}/selections/suggest`, input),
    { after: setFound },
  );
  const first = batches.data?.[0]?.id;
  useEffect(() => {
    if (first) setPlan((now) => (now.batches.length ? now : { ...now, batches: [first] }));
  }, [first]);
  const { title, ...asked } = plan;
  const request = JSON.stringify(asked);
  useEffect(() => {
    const input = JSON.parse(request) as SuggestInput;
    if (input.batches.length > 0) suggest({ title: "", ...input });
  }, [request, suggest]);
  const save = useSave(
    async (publish: boolean) => {
      const input: SelectionInput = {
        title: title || t.teams.usualName,
        match_id: plan.match_id,
        batches: plan.batches,
        picks: found?.picks ?? [],
      };
      const saved = await (team
        ? send<Selection>("PUT", `${path}/selections/${team.id}`, input)
        : send<Selection>("POST", `${path}/selections`, input));
      if (publish) await send("POST", `${path}/selections/${saved.id}/publish`);
      return saved;
    },
    {
      refresh: [`${path}/selections`],
      done: t.common.saved,
      after: ({ id }) => void navigate({ to: `/teams/${id}` }),
    },
  );
  const pin = (p: Pick) =>
    change({
      pins: p.pinned ? plan.pins.filter((id) => id !== p.person_id) : [...plan.pins, p.person_id],
      removed: plan.removed.filter((id) => id !== p.person_id),
    });
  const drop = (p: Pick) =>
    change({
      pins: plan.pins.filter((id) => id !== p.person_id),
      removed: [...plan.removed, p.person_id],
    });
  const add = (p: Pick) =>
    change({
      pins: [...plan.pins, p.person_id],
      removed: plan.removed.filter((id) => id !== p.person_id),
    });
  return (
    <>
      <TextField
        label={t.teams.name}
        placeholder={t.teams.usualName}
        maxLength={80}
        value={title}
        onChange={(name) => change({ title: name })}
      />
      <div>
        <div className="hz-label mb-2">{t.teams.from}</div>
        <ManyChips
          label={t.teams.from}
          value={plan.batches}
          onChange={(next) => change({ batches: next })}
          options={(batches.data ?? []).map((b) => ({ value: b.id, label: b.name }))}
        />
      </div>
      <SelectField
        label={t.teams.match}
        help={t.teams.matchHelp}
        value={plan.match_id}
        onChange={(id) => change({ match_id: id })}
        options={[
          { value: "", label: t.common.none },
          ...(matches.data ?? []).map((m) => ({ value: m.id, label: m.title })),
        ]}
      />
      {sport === "football" && (
        <Segmented
          label={t.teams.formation}
          value={plan.formation}
          onChange={(formation) => change({ formation })}
          options={formations.map((f) => ({ value: f, label: f }))}
        />
      )}
      {!found && isPending && <Skeleton rows={6} />}
      {found && (
        <>
          <Section
            title={t.teams.picked(found.picks.length, found.size)}
            action={isPending && <span className="hz-spin" />}
          >
            {found.gaps.map((gap) => (
              <Banner key={gap.role} tone="warn" icon="TriangleAlert">
                {t.teams.gap(gap.count, t.roles[gap.role] ?? gap.role)}
              </Banner>
            ))}
            <List>
              {found.picks.map((p) => (
                <div key={p.person_id} className="hz-li">
                  <Avatar id={p.person_id} />
                  <span className="hz-grow">
                    <span className="t block">
                      {p.name} {p.new && <Badge tone="info">{t.inbox.new}</Badge>}
                    </span>
                    <span className="s block">{p.reason}</span>
                  </span>
                  <IconButton
                    kind={p.pinned ? "ink" : "plain"}
                    icon={p.pinned ? "Lock" : "LockOpen"}
                    label={p.pinned ? t.teams.unpin(p.name) : t.teams.pin(p.name)}
                    aria-pressed={p.pinned}
                    onClick={() => pin(p)}
                  />
                  <IconButton
                    kind="plain"
                    icon="UserMinus"
                    label={t.teams.leaveOut(p.name)}
                    onClick={() => drop(p)}
                  />
                </div>
              ))}
            </List>
          </Section>
          {found.bench.length > 0 && (
            <Section title={t.teams.bench}>
              <List>
                {found.bench.map((p) => (
                  <Row
                    key={p.person_id}
                    lead={<Avatar id={p.person_id} />}
                    title={p.name}
                    sub={p.reason}
                    end={
                      <IconButton
                        kind="plain"
                        icon="UserPlus"
                        label={t.teams.bringIn(p.name)}
                        onClick={() => add(p)}
                      />
                    }
                  />
                ))}
              </List>
            </Section>
          )}
          <Button
            kind="primary"
            size="lg"
            icon="Send"
            full
            busy={save.isPending && save.variables}
            onClick={() => save.mutate(true)}
          >
            {t.teams.publish}
          </Button>
          <Button full busy={save.isPending && !save.variables} onClick={() => save.mutate(false)}>
            {t.reports.saveDraft}
          </Button>
        </>
      )}
    </>
  );
}

export const NewTeam = () => (
  <Page title={t.teams.add} help={t.help.pickBest} back="/teams">
    <Builder />
  </Page>
);

export function Team() {
  const { academy, side } = usePlace();
  const id = useParam("team");
  const navigate = useNavigate();
  const [editing, setEditing] = useState(false);
  const [removing, setRemoving] = useState(false);
  const path = `/academies/${academy?.id}/selections`;
  const teams = useQuery({ ...read<Selection[]>(path), enabled: Boolean(academy) });
  const team = teams.data?.find((x) => x.id === id);
  const publish = useSave(() => send("POST", `${path}/${id}/publish`), {
    refresh: [path],
    done: t.teams.published,
  });
  const remove = useSave(() => send("DELETE", `${path}/${id}`), {
    refresh: [path],
    after: () => void navigate({ to: "/teams" }),
  });
  const staff = side !== "player";
  return (
    <Page title={team?.title ?? t.teams.one} back="/teams">
      <Loaded from={teams}>
        {() => {
          if (!team)
            return (
              <Empty icon="Search" title={t.states.missing}>
                {t.states.missingHelp}
              </Empty>
            );
          if (editing) return <Builder team={team} />;
          return (
            <>
              <List>
                {team.picks.map((p) => (
                  <Row
                    key={p.person_id}
                    lead={<Avatar id={p.person_id} />}
                    title={p.name}
                    sub={t.roles[p.role]}
                    to={staff ? `/people/${p.person_id}` : undefined}
                  />
                ))}
              </List>
              {staff && (
                <>
                  {!team.published_at && (
                    <Button
                      kind="primary"
                      full
                      icon="Send"
                      busy={publish.isPending}
                      onClick={() => publish.mutate()}
                    >
                      {t.teams.publish}
                    </Button>
                  )}
                  <Button full icon="Pencil" onClick={() => setEditing(true)}>
                    {t.common.edit}
                  </Button>
                  <Button full kind="quiet" onClick={() => setRemoving(true)}>
                    {t.common.remove}
                  </Button>
                </>
              )}
            </>
          );
        }}
      </Loaded>
      <Confirm
        open={removing}
        onClose={() => setRemoving(false)}
        title={t.teams.removeTitle}
        yes={t.common.remove}
        danger
        busy={remove.isPending}
        onYes={() => remove.mutate()}
      />
    </Page>
  );
}
