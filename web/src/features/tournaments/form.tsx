import { useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useAcademy } from "../../app/session";
import type { Ground } from "../../data/gen/db";
import type { Defaults, Input, Settings, View } from "../../data/gen/tournaments";
import { read, send, useSave } from "../../data/queries";
import { addDays, isoDay } from "../../lib/format";
import { t } from "../../strings.en";
import { Button, ManyChips, SelectField, Stepper, Switch, TextField } from "../../ui/controls";
import { useForm } from "../../ui/form";
import { Banner, Loaded, Page, Skeleton } from "../../ui/layout";
import { type Rules, RulesField, startersIn, useFormats } from "../matches/rules";
import { useTournament } from "./cup";
import { PointsField } from "./points";

const formats = ["league", "knockout", "groups"];
const methods = ["auction", "captains", "balance", "manual"];
const spareSeats = 4;

function TournamentForm({ start, id }: { start: Input; id?: string }) {
  const { path, sport } = useAcademy();
  const navigate = useNavigate();
  const grounds = useQuery(read<Ground[]>(`${path}/grounds`));
  const { values, set, bind } = useForm(start);
  const { settings } = values;
  const tune = (patch: Partial<Settings>) => set({ settings: { ...settings, ...patch } });
  const at = `${path}/tournaments${id ? `/${id}` : ""}`;
  const save = useSave(() => send<View>(id ? "PUT" : "POST", at, values), {
    refresh: [`${path}/tournaments`],
    done: t.common.saved,
    after: (view) => void navigate({ to: `/tournaments/${view.id}`, replace: true }),
  });
  const rules = (settings.rules ?? {}) as Rules;
  const pools = values.format === "groups";
  return (
    <form
      className="hz-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        save.mutate();
      }}
    >
      <TextField label={t.cup.name} required maxLength={80} {...bind("name")} />
      <div className="hz-grid2">
        <TextField label={t.cup.firstDay} type="date" required {...bind("starts_on")} />
        <TextField
          label={t.cup.lastDay}
          type="date"
          required
          min={values.starts_on}
          {...bind("ends_on")}
        />
      </div>
      <SelectField
        label={t.cup.format}
        options={formats.map((f) => ({ value: f, label: t.cup.formats[f] ?? f }))}
        help={t.cup.formatHelp[values.format]}
        {...bind("format")}
      />
      {values.format !== "knockout" && (
        <Switch
          label={t.cup.double}
          help={t.cup.doubleHelp}
          checked={settings.double}
          onChange={(double) => tune({ double })}
        />
      )}
      <Stepper label={t.cup.howManyTeams} min={2} max={32} {...bind("team_count")} />
      {pools && (
        <>
          <Stepper
            label={t.cup.groups}
            min={2}
            max={8}
            value={settings.groups}
            onChange={(groups) => tune({ groups })}
          />
          <Stepper
            label={t.cup.advance}
            min={1}
            max={8}
            value={settings.advance}
            onChange={(advance) => tune({ advance })}
          />
        </>
      )}
      <RulesField sport={sport} rules={rules} onChange={(next) => tune({ rules: next })} />
      <Stepper
        label={t.cup.squadSize}
        min={Math.max(2, startersIn(rules))}
        max={30}
        {...bind("squad_size")}
      />
      <SelectField
        label={t.cup.method}
        options={methods.map((m) => ({ value: m, label: t.cup.methods[m] ?? m }))}
        help={t.cup.methodHelp[settings.method]}
        value={settings.method}
        onChange={(method) => tune({ method })}
      />
      {settings.method === "captains" && (
        <Stepper
          label={t.cup.pickSeconds}
          step={15}
          max={600}
          value={settings.pick_seconds}
          onChange={(pick_seconds) => tune({ pick_seconds })}
        />
      )}
      <Stepper
        label={t.cup.matchMinutes}
        min={10}
        max={720}
        step={5}
        value={settings.match_minutes}
        onChange={(match_minutes) => tune({ match_minutes })}
      />
      <Stepper
        label={t.cup.restMinutes}
        max={2880}
        step={15}
        value={settings.rest_minutes}
        onChange={(rest_minutes) => tune({ rest_minutes })}
      />
      <div className="hz-col gap-2">
        <span className="hz-label">{t.cup.grounds}</span>
        {grounds.data?.length === 0 ? (
          <Banner tone="warn" icon="MapPin">
            {t.cup.noGrounds}
          </Banner>
        ) : (
          <ManyChips
            label={t.cup.grounds}
            options={(grounds.data ?? []).map((g) => ({ value: g.id, label: g.name }))}
            value={settings.grounds}
            onChange={(next) => tune({ grounds: next })}
          />
        )}
      </div>
      {values.format !== "knockout" && (
        <PointsField sport={sport} value={settings} onChange={tune} />
      )}
      <Button type="submit" kind="primary" size="lg" full busy={save.isPending}>
        {id ? t.common.save : t.cup.create}
      </Button>
    </form>
  );
}

const inputOf = ({ name, format, starts_on, ends_on, team_count, squad_size, settings }: View) => ({
  name,
  format,
  starts_on,
  ends_on,
  team_count,
  squad_size,
  settings,
});

export function NewTournament() {
  const { path, sport, timezone } = useAcademy();
  const defaults = useQuery(read<Defaults>(`${path}/tournaments/defaults`));
  const rules = useFormats(sport)[0]?.rules;
  const today = isoDay(new Date(), timezone);
  return (
    <Page title={t.cup.add} help={t.help.newCup} back="/tournaments" sky="pitch">
      <Loaded from={defaults}>
        {({ points, tiebreakers }) =>
          rules ? (
            <TournamentForm
              start={{
                name: "",
                format: "league",
                starts_on: today,
                ends_on: addDays(today, 14),
                team_count: 4,
                squad_size: Math.min(30, startersIn(rules) + spareSeats),
                settings: {
                  rules,
                  points,
                  tiebreakers,
                  double: false,
                  groups: 2,
                  advance: 2,
                  match_minutes: 120,
                  rest_minutes: 60,
                  grounds: [],
                  method: "balance",
                  pick_seconds: 60,
                },
              }}
            />
          ) : (
            <Skeleton rows={6} />
          )
        }
      </Loaded>
    </Page>
  );
}

export function EditTournament() {
  const { tournament } = useTournament();
  return (
    <Page title={t.cup.settings} back sky="pitch">
      <Loaded from={tournament}>
        {(view) => <TournamentForm id={view.id} start={inputOf(view)} />}
      </Loaded>
    </Page>
  );
}
