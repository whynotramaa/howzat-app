import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useEffect } from "react";
import { useParam } from "../../app/params";
import { useMe, usePlace, useSport } from "../../app/session";
import type { BatchView } from "../../data/gen/academy";
import type { Ground } from "../../data/gen/db";
import type { Input, View } from "../../data/gen/matches";
import { read, send, useSave } from "../../data/queries";
import { atZone, clock, isoDay } from "../../lib/format";
import { t } from "../../strings.en";
import { Button, Segmented, SelectField, Switch, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Loaded, Page } from "../../ui/layout";
import { pickFrom } from "../schedule/session-form";
import { crestOf } from "./bits";
import { type Rules, RulesField, startersIn, useFormats } from "./rules";
import { entrant, type Squad, TeamEditor } from "./team-editor";

type Form = {
  sport: string;
  kind: string;
  title: string;
  day: string;
  at: string;
  batch: string;
  ground: string;
  rules: Rules;
  knockout: boolean;
  teams: [Squad, Squad];
};

function formOf(view: View, zone: string): Form {
  const { live, setup } = view;
  const people = new Map(view.players.map((p) => [p.id, p.person_id]));
  const teams = setup.lineups.map((team, i) => ({
    name: team.name,
    crest: crestOf(live.teams[i]?.crest),
    players: team.players.map((p) =>
      entrant({
        person_id: people.get(p.id) ?? "",
        name: p.name,
        role: p.role ?? "",
        starting: p.starting,
        keeper: p.keeper ?? false,
        libero: p.libero ?? false,
      }),
    ),
  })) as [Squad, Squad];
  return {
    sport: live.sport,
    kind: live.kind,
    title: live.title,
    day: isoDay(new Date(live.starts_at || Date.now()), zone),
    at: clock(live.starts_at || new Date(), zone),
    batch: view.batch_id,
    ground: view.ground_id,
    rules: (setup.config.rules ?? {}) as Rules,
    knockout: setup.config.knockout,
    teams,
  };
}

function MatchForm({ view }: { view?: View }) {
  const me = useMe();
  const { academy, side } = usePlace();
  const usual = useSport();
  const navigate = useNavigate();
  const staff = academy && side !== "player" ? academy : undefined;
  const zone = staff?.timezone ?? "";
  const path = `/academies/${staff?.id}`;
  const batches = useQuery({ ...read<BatchView[]>(`${path}/batches`), enabled: Boolean(staff) });
  const grounds = useQuery({ ...read<Ground[]>(`${path}/grounds`), enabled: Boolean(staff) });
  const { values, set, bind } = useForm<Form>(
    view
      ? formOf(view, zone)
      : {
          sport: usual,
          kind: "official",
          title: "",
          day: isoDay(new Date(), zone),
          at: clock(new Date(), zone),
          batch: "",
          ground: "",
          rules: {},
          knockout: false,
          teams: [
            { name: staff?.name ?? "", crest: staff?.crest, players: [] },
            { name: "", players: [] },
          ],
        },
  );
  const { sport, teams } = values;
  const usualRules = useFormats(sport)[0]?.rules;
  const partial = Object.keys(values.rules).length < Object.keys(usualRules ?? {}).length;
  useEffect(() => {
    if (usualRules && partial) set({ rules: { ...usualRules, ...values.rules } });
  }, [usualRules, partial]);
  const locked = view?.live.kind === "tournament";
  const save = useSave(
    () => {
      const input: Input = {
        academy_id: view ? view.academy_id : (staff?.id ?? ""),
        batch_id: values.batch,
        ground_id: values.ground,
        kind: values.kind,
        title: values.title,
        sport,
        rules: values.rules,
        knockout: values.knockout,
        starts_at: atZone(values.day, values.at, zone),
        teams: teams.map((team) => ({
          ...team,
          players: team.players.map(({ key: _, ...player }) => player),
        })),
      };
      return view
        ? send<View>("PUT", `/matches/${view.live.id}`, input)
        : send<View>("POST", "/matches", input);
    },
    {
      refresh: ["/matches", `${path}/matches`],
      done: t.common.saved,
      after: ({ live }) => void navigate({ to: `/matches/${live.id}`, replace: true }),
    },
  );
  const size = startersIn(values.rules);
  const change = (at: number) => (team: Squad) =>
    set({ teams: teams.map((old, i) => (i === at ? team : old)) as [Squad, Squad] });
  const taken = (at: number) => new Set(teams[1 - at]?.players.map((p) => p.key));
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      {!view && !staff && me.sports.length > 1 && (
        <SelectField
          label={t.match.sport}
          value={sport}
          onChange={(next) => set({ sport: next, rules: {} })}
          options={me.sports.map((s) => ({ value: s.sport, label: t.sports[s.sport] ?? s.sport }))}
        />
      )}
      {!locked && (
        <>
          <div className="hz-grid2">
            <TextField label={t.schedule.day} type="date" required {...bind("day")} />
            <TextField label={t.schedule.starts} type="time" required {...bind("at")} />
          </div>
          {!view && (
            <>
              <Segmented
                label={t.match.kind}
                {...bind("kind")}
                options={[
                  { value: "official", label: t.match.kinds.official ?? "" },
                  { value: "practice", label: t.match.kinds.practice ?? "" },
                ]}
              />
              <p className="text-muted type-callout m-0">{t.match.kindHelp[values.kind]}</p>
            </>
          )}
          <RulesField sport={sport} rules={values.rules} onChange={(rules) => set({ rules })} />
          <Switch
            label={t.match.knockout}
            help={t.match.knockoutHelp}
            checked={values.knockout}
            onChange={(knockout) => set({ knockout })}
          />
          {staff && (
            <>
              <SelectField
                label={t.schedule.batch}
                options={pickFrom(batches.data, t.common.none)}
                {...bind("batch")}
              />
              <SelectField
                label={t.schedule.ground}
                options={pickFrom(grounds.data, t.common.notSet)}
                {...bind("ground")}
              />
            </>
          )}
        </>
      )}
      {teams.map((team, i) => (
        <TeamEditor
          key={i === 0 ? "home" : "away"}
          label={i === 0 ? t.match.home : t.match.away}
          team={team}
          sport={sport}
          size={size}
          taken={taken(i)}
          locked={locked}
          onChange={change(i)}
        />
      ))}
      <Button type="submit" kind="primary" size="lg" full busy={save.isPending}>
        {view ? t.common.save : t.match.create}
      </Button>
      <p className="text-muted type-callout m-0 text-center">{t.match.lineupLater}</p>
    </form>
  );
}

export const NewMatch = () => (
  <Page title={t.match.add} help={t.help.newMatch} back="/matches">
    <MatchForm />
  </Page>
);

export function EditMatch() {
  const id = useParam("match");
  const match = useQuery(read<View>(`/matches/${id}`));
  return (
    <Page title={t.match.edit} back={`/matches/${id}`}>
      <Loaded from={match}>{(view) => <MatchForm view={view} />}</Loaded>
    </Page>
  );
}
