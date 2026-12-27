import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useMe, usePlace } from "../../app/session";
import type { StudentRow } from "../../data/gen/academy";
import type { PlayerInput, TeamInput } from "../../data/gen/matches";
import type { Selection } from "../../data/gen/progress";
import { read } from "../../data/queries";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, IconButton, SelectField, TextArea, TextField } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Banner, Card, Empty, List, Row, Skeleton } from "../../ui/layout";
import { type Action, MenuButton, Sheet } from "../../ui/overlay";

export type Entrant = PlayerInput & { key: string };
export type Squad = Omit<TeamInput, "players"> & { players: Entrant[] };

const blank = { person_id: "", role: "", starting: false, keeper: false, libero: false };

export const entrant = (player: Partial<PlayerInput> & { name: string }): Entrant => ({
  ...blank,
  ...player,
  key: player.person_id || player.name.toLowerCase(),
});

function fill(players: Entrant[], added: Entrant[], size: number): Entrant[] {
  const known = new Set(players.map((p) => p.key));
  let starting = players.filter((p) => p.starting).length;
  const fresh = added.filter((p) => !known.has(p.key));
  return [
    ...players,
    ...fresh.map((p) => {
      const starts = !p.libero && starting < size;
      if (starts) starting++;
      return { ...p, starting: starts };
    }),
  ];
}

function People({
  taken,
  onAdd,
  path,
}: {
  taken: Set<string>;
  onAdd: (players: Entrant[]) => void;
  path: string;
}) {
  const people = useQuery(read<StudentRow[]>(`${path}/people`));
  const [find, setFind] = useState("");
  if (!people.data) return <Skeleton rows={5} />;
  const found = people.data.filter((p) => p.name.toLowerCase().includes(find.toLowerCase()));
  return (
    <>
      <TextField label={t.squad.find} type="search" icon="Search" value={find} onChange={setFind} />
      {found.length === 0 && <Empty icon="Users" title={t.scoring.nobody} />}
      <List>
        {found.map((p) => (
          <Row
            key={p.id}
            lead={<Avatar id={p.id} size="sm" />}
            title={p.name}
            sub={t.roles[p.role]}
            pressed={taken.has(p.id)}
            onPick={() =>
              onAdd([
                entrant({
                  person_id: p.id,
                  name: p.name,
                  role: p.role,
                  libero: p.role === "libero",
                }),
              ])
            }
            end={taken.has(p.id) && <Icon name="Check" />}
          />
        ))}
      </List>
    </>
  );
}

function Guests({ onAdd }: { onAdd: (players: Entrant[]) => void }) {
  const [names, setNames] = useState("");
  const list = names
    .split(/[\n,]/)
    .map((name) => name.trim().slice(0, 80))
    .filter(Boolean);
  return (
    <>
      <TextArea
        label={t.match.guests}
        help={t.match.guestsHelp}
        rows={5}
        value={names}
        onChange={setNames}
      />
      <Button
        kind="primary"
        full
        disabled={list.length === 0}
        onClick={() => {
          onAdd(list.map((name) => entrant({ name })));
          setNames("");
        }}
      >
        {t.match.addGuests(list.length)}
      </Button>
    </>
  );
}

function Saved({ path, onAdd }: { path: string; onAdd: (players: Entrant[]) => void }) {
  const teams = useQuery(read<Selection[]>(`${path}/selections`));
  if (!teams.data?.length) return null;
  return (
    <SelectField
      label={t.match.savedTeam}
      value=""
      onChange={(id) =>
        onAdd(
          (teams.data.find((x) => x.id === id)?.picks ?? []).map((p) =>
            entrant({
              person_id: p.person_id,
              name: p.name,
              role: p.role,
              keeper: p.role === "keeper" || p.role === "goalkeeper",
              libero: p.role === "libero",
            }),
          ),
        )
      }
      options={[
        { value: "", label: t.match.chooseTeam },
        ...teams.data.map((x) => ({ value: x.id, label: x.title })),
      ]}
    />
  );
}

type Adding = "people" | "guests";

export function TeamEditor({
  label,
  team,
  sport,
  size,
  taken,
  locked,
  onChange,
}: {
  label: string;
  team: Squad;
  sport: string;
  size: number;
  taken: Set<string>;
  locked?: boolean;
  onChange: (team: Squad) => void;
}) {
  const me = useMe();
  const { academy, side } = usePlace();
  const path = academy && side !== "player" ? `/academies/${academy.id}` : "";
  const [adding, setAdding] = useState<Adding>();
  const [entering, setEntering] = useState<Entrant>();
  const { players } = team;
  const starting = players.filter((p) => p.starting).length;
  const set = (next: Entrant[]) => onChange({ ...team, players: next });
  const add = (added: Entrant[]) =>
    set(
      fill(
        players,
        added.filter((p) => !taken.has(p.key)),
        size,
      ),
    );
  const change = (key: string, patch: Partial<Entrant>) =>
    set(players.map((p) => (p.key === key ? { ...p, ...patch } : p)));
  const swap = (on: Entrant, off?: Entrant) =>
    set(
      players.map((p) => {
        if (p.key === on.key) return { ...p, starting: true, libero: false };
        return p.key === off?.key ? { ...p, starting: false } : p;
      }),
    );
  const move = (p: Entrant) => {
    if (p.starting) return change(p.key, { starting: false });
    if (starting >= size) return setEntering(p);
    swap(p);
  };
  const actions = (p: Entrant): Action[] => {
    const list: Action[] = [
      {
        label: p.starting ? t.match.toBench : t.match.toStart,
        icon: "ArrowLeftRight",
        onPick: () => move(p),
      },
    ];
    if (sport === "cricket" || sport === "football")
      list.push({
        label: p.keeper ? t.match.notKeeper : t.match.makeKeeper,
        icon: "Keeper",
        onPick: () =>
          set(
            players.map((x) => ({
              ...x,
              keeper: x.key === p.key ? !p.keeper : p.keeper && x.keeper,
            })),
          ),
      });
    if (sport === "volleyball")
      list.push({
        label: p.libero ? t.match.notLibero : t.match.makeLibero,
        icon: "Jersey",
        onPick: () => change(p.key, { libero: !p.libero, starting: false }),
      });
    if (!locked)
      list.push({
        label: t.common.remove,
        icon: "Trash2",
        danger: true,
        onPick: () => set(players.filter((x) => x.key !== p.key)),
      });
    return list;
  };
  const rows = (list: Entrant[]) =>
    list.length > 0 && (
      <List>
        {list.map((p) => (
          <Row
            key={p.key}
            lead={<Avatar id={p.key} size="sm" />}
            title={p.name}
            sub={
              [
                p.keeper && t.match.keeper,
                p.libero && t.scoring.libero,
                !p.person_id && t.common.guest,
              ]
                .filter(Boolean)
                .join(", ") || undefined
            }
            end={
              <>
                {!p.starting && !p.libero && (
                  <IconButton
                    kind="plain"
                    icon="ArrowLeftRight"
                    label={t.match.playsNow(p.name)}
                    onClick={() => move(p)}
                  />
                )}
                <MenuButton label={p.name} actions={actions(p)} />
              </>
            }
          />
        ))}
      </List>
    );
  const myId = me.person?.id ?? "";
  return (
    <Card>
      <div className="hz-col gap-3">
        {locked ? (
          <b className="type-title">{team.name}</b>
        ) : (
          <TextField
            label={label}
            required
            maxLength={60}
            value={team.name}
            onChange={(name) => onChange({ ...team, name })}
          />
        )}
        {starting > size && (
          <Banner tone="warn" icon="TriangleAlert">
            {t.match.tooMany(starting - size)}
          </Banner>
        )}
        {players.length > 0 && (
          <>
            <b className="type-label">{t.match.playing(starting, size)}</b>
            {rows(players.filter((p) => p.starting))}
            <b className="type-label mt-2">{t.match.subsTitle}</b>
            {starting < players.length ? (
              rows(players.filter((p) => !p.starting))
            ) : (
              <p className="type-callout text-muted m-0">{t.match.subsNone}</p>
            )}
          </>
        )}
        {!locked && (
          <>
            {path && <Saved path={path} onAdd={add} />}
            <div className="hz-row gap-2 flex-wrap">
              {path ? (
                <Button icon="UserPlus" onClick={() => setAdding("people")}>
                  {t.match.addPlayers}
                </Button>
              ) : (
                !taken.has(myId) &&
                !players.some((p) => p.key === myId) && (
                  <Button
                    icon="UserPlus"
                    onClick={() => add([entrant({ person_id: myId, name: me.person?.name ?? "" })])}
                  >
                    {t.match.addMe}
                  </Button>
                )
              )}
              <Button icon="Plus" onClick={() => setAdding("guests")}>
                {t.match.addGuest}
              </Button>
            </div>
          </>
        )}
      </div>
      <Sheet
        title={t.match.makesWay(entering?.name ?? "")}
        open={Boolean(entering)}
        onClose={() => setEntering(undefined)}
      >
        <List>
          {players
            .filter((p) => p.starting)
            .map((p) => (
              <Row
                key={p.key}
                lead={<Avatar id={p.key} size="sm" />}
                title={p.name}
                onPick={() => {
                  if (entering) swap(entering, p);
                  setEntering(undefined);
                }}
              />
            ))}
        </List>
      </Sheet>
      <Sheet
        title={adding === "guests" ? t.match.guests : t.match.addPlayers}
        open={Boolean(adding)}
        onClose={() => setAdding(undefined)}
      >
        <div className="hz-col gap-4">
          {adding === "people" && (
            <People
              path={path}
              taken={new Set([...taken, ...players.map((p) => p.key)])}
              onAdd={(added) => {
                const [one] = added;
                if (one && players.some((p) => p.key === one.key))
                  set(players.filter((p) => p.key !== one.key));
                else add(added);
              }}
            />
          )}
          {adding === "guests" && (
            <Guests
              onAdd={(added) => {
                add(added);
                setAdding(undefined);
              }}
            />
          )}
        </div>
      </Sheet>
    </Card>
  );
}
