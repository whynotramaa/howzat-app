import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAcademy } from "../../app/session";
import type { StudentRow } from "../../data/gen/academy";
import type { Crest as CrestSpec } from "../../data/gen/api";
import type { Team, View } from "../../data/gen/tournaments";
import { read } from "../../data/queries";
import { t } from "../../strings.en";
import { Avatar, autoCrest, Crest } from "../../ui/brand";
import { Button, SelectField, Switch, TextArea, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Icon } from "../../ui/icon";
import { Badge, Banner, Empty, Fold, List, Loaded, Row, Section } from "../../ui/layout";
import { Sheet } from "../../ui/overlay";
import { CrestMaker } from "../academy/crest-maker";
import { crestOf } from "../matches/bits";
import { roles } from "../onboarding/roles";
import { faceSeed, squadOf, teamsInput, useChange } from "./cup";

type Draft = { name: string; crest?: CrestSpec; guest: boolean; captain: string };

function TeamForm({
  view,
  at,
  team,
  onDone,
}: {
  view: View;
  at: string;
  team?: Team;
  onDone: () => void;
}) {
  const change = useChange(at, { after: onDone });
  const { values, set, bind } = useForm<Draft>(
    team
      ? { ...team, crest: crestOf(team.crest) }
      : { name: "", crest: undefined, guest: false, captain: "" },
  );
  const [names, setNames] = useState("");
  const captains = new Set(view.teams.filter((x) => x.id !== team?.id).map((x) => x.captain));
  const guests = team ? squadOf(view, team.id) : [];
  const free = view.players.filter(
    (p) => !captains.has(p.id) && (values.guest ? guests.some((g) => g.id === p.id) : p.person_id),
  );
  const saveTeams = (next: Partial<Team>[]) =>
    change.mutate({ method: "PUT", to: "/teams", body: { teams: next } });
  const others = teamsInput(view.teams);
  const one = { ...values, id: team?.id ?? "" };
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        saveTeams(team ? others.map((x) => (x.id === team.id ? one : x)) : [...others, one]);
      }}
    >
      <TextField label={t.cup.teamName} required maxLength={60} {...bind("name")} />
      {!team && (
        <Switch
          label={t.cup.guestTeam}
          help={t.cup.guestTeamHelp}
          checked={values.guest}
          onChange={(guest) => set({ guest, captain: "" })}
        />
      )}
      {free.length > 0 && (
        <SelectField
          label={t.cup.captain}
          options={[
            { value: "", label: t.common.notSet },
            ...free.map((p) => ({ value: p.id, label: p.name })),
          ]}
          {...bind("captain")}
        />
      )}
      <Fold title={t.cup.crest}>
        <CrestMaker
          name={values.name}
          crest={values.crest?.shape ? values.crest : autoCrest(values.name)}
          onChange={(crest) => set({ crest })}
        />
      </Fold>
      {team?.guest && (
        <>
          <TextArea
            label={t.match.guests}
            help={t.match.guestsHelp}
            rows={4}
            value={names}
            onChange={setNames}
          />
          <Button
            icon="UserPlus"
            disabled={!names.trim()}
            busy={change.isPending}
            onClick={() =>
              change.mutate({
                method: "POST",
                to: "/players",
                body: {
                  people: [],
                  guests: names
                    .split(/[\n,]/)
                    .filter((name) => name.trim())
                    .map((name) => ({ name, role: "", team_id: team.id })),
                },
              })
            }
          >
            {t.match.addGuest}
          </Button>
        </>
      )}
      <Button type="submit" kind="primary" full busy={change.isPending}>
        {t.common.save}
      </Button>
      {team && (
        <Button
          kind="danger"
          full
          disabled={change.isPending}
          onClick={() => saveTeams(others.filter((x) => x.id !== team.id))}
        >
          {t.cup.removeTeam}
        </Button>
      )}
    </form>
  );
}

function PeoplePicker({ view, at, onDone }: { view: View; at: string; onDone: () => void }) {
  const { path } = useAcademy();
  const people = useQuery(read<StudentRow[]>(`${path}/people`));
  const change = useChange(at, { after: onDone });
  const [chosen, setChosen] = useState<string[]>([]);
  const inside = new Set(view.players.map((p) => p.person_id));
  return (
    <Loaded from={people}>
      {(rows) => {
        const free = rows.filter((p) => !inside.has(p.id));
        if (free.length === 0) return <Empty icon="Users" title={t.cup.everyoneIn} />;
        const all = chosen.length === free.length;
        return (
          <div className="hz-col gap-3">
            <Button full onClick={() => setChosen(all ? [] : free.map((p) => p.id))}>
              {all ? t.cup.chooseNone : t.cup.chooseAll(free.length)}
            </Button>
            <List>
              {free.map((p) => {
                const on = chosen.includes(p.id);
                return (
                  <Row
                    key={p.id}
                    lead={<Avatar id={p.id} size="sm" />}
                    title={p.name}
                    sub={t.roles[p.role]}
                    pressed={on}
                    onPick={() =>
                      setChosen(on ? chosen.filter((id) => id !== p.id) : [...chosen, p.id])
                    }
                    end={on && <Icon name="Check" />}
                  />
                );
              })}
            </List>
            <Button
              kind="primary"
              full
              disabled={chosen.length === 0}
              busy={change.isPending}
              onClick={() =>
                change.mutate({
                  method: "POST",
                  to: "/players",
                  body: { people: chosen, guests: [] },
                })
              }
            >
              {t.cup.addPlayers(chosen.length)}
            </Button>
          </div>
        );
      }}
    </Loaded>
  );
}

function PlayerForm({
  view,
  at,
  id,
  onDone,
}: {
  view: View;
  at: string;
  id: string;
  onDone: () => void;
}) {
  const change = useChange(at, { after: onDone });
  const player = view.players.find((p) => p.id === id);
  if (!player) return null;
  return (
    <div className="hz-col gap-4">
      {!player.rated && <Banner icon="Info">{t.cup.unratedHelp}</Banner>}
      <SelectField
        label={t.cup.role}
        value={player.role}
        onChange={(role) => change.mutate({ method: "PUT", to: `/players/${id}`, body: { role } })}
        options={[
          { value: "", label: t.common.notSet },
          ...(roles[view.sport] ?? []).map((role) => ({
            value: role,
            label: t.roles[role] ?? role,
          })),
        ]}
      />
      <Button
        kind="danger"
        full
        busy={change.isPending}
        onClick={() => change.mutate({ method: "DELETE", to: `/players/${id}` })}
      >
        {t.cup.removePlayer}
      </Button>
    </div>
  );
}

type Editing = { what: "team"; team?: Team } | { what: "people" } | { what: "player"; id: string };

const titles = { team: t.cup.team, people: t.cup.choosePlayers, player: t.cup.player };

export function Entries({ view, at }: { view: View; at: string }) {
  const [editing, setEditing] = useState<Editing>();
  const close = () => setEditing(undefined);
  const change = useChange(at);
  const missing = view.team_count - view.teams.length;
  const fillIn = () => {
    const used = new Set(view.teams.map((team) => team.name));
    const names = t.cup.teamNames.filter((name) => !used.has(name)).slice(0, missing);
    const body = {
      teams: [
        ...teamsInput(view.teams),
        ...names.map((name) => ({ id: "", name, guest: false, captain: "" })),
      ],
    };
    change.mutate({ method: "PUT", to: "/teams", body });
  };
  const captainOf = (team: Team) => view.players.find((p) => p.id === team.captain)?.name;
  return (
    <>
      <Section title={t.cup.teamsOf(view.teams.length, view.team_count)}>
        <List>
          {view.teams.map((team) => (
            <Row
              key={team.id}
              lead={<Crest name={team.name} crest={crestOf(team.crest)} size="sm" />}
              title={team.name}
              sub={captainOf(team) ? t.cup.ledBy(captainOf(team) ?? "") : t.cup.noCaptain}
              onPick={() => setEditing({ what: "team", team })}
              end={team.guest && <Badge>{t.common.guest}</Badge>}
            />
          ))}
        </List>
        {missing > 0 && (
          <div className="hz-row gap-2 flex-wrap mt-3">
            <Button kind="primary" icon="Plus" onClick={() => setEditing({ what: "team" })}>
              {t.cup.addTeam}
            </Button>
            <Button busy={change.isPending} onClick={fillIn}>
              {t.cup.fillTeams(missing)}
            </Button>
          </div>
        )}
      </Section>
      <Section
        title={t.count.players(view.players.length)}
        action={
          <Button size="sm" icon="UserPlus" onClick={() => setEditing({ what: "people" })}>
            {t.common.add}
          </Button>
        }
      >
        {view.players.length === 0 ? (
          <p className="text-muted m-0">{t.cup.noPlayers}</p>
        ) : (
          <Fold title={t.cup.seePlayers}>
            <List>
              {view.players.map((p) => (
                <Row
                  key={p.id}
                  lead={<Avatar id={faceSeed(p)} size="sm" />}
                  title={p.name}
                  sub={t.roles[p.role] ?? t.cup.noRole}
                  onPick={() => setEditing({ what: "player", id: p.id })}
                  end={!p.rated && <Badge tone="draft">{t.cup.unrated}</Badge>}
                />
              ))}
            </List>
          </Fold>
        )}
      </Section>
      <Sheet title={editing ? titles[editing.what] : ""} open={Boolean(editing)} onClose={close}>
        {editing?.what === "team" && (
          <TeamForm view={view} at={at} team={editing.team} onDone={close} />
        )}
        {editing?.what === "people" && <PeoplePicker view={view} at={at} onDone={close} />}
        {editing?.what === "player" && (
          <PlayerForm view={view} at={at} id={editing.id} onDone={close} />
        )}
      </Sheet>
    </>
  );
}
