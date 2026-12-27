import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAcademy } from "../../app/session";
import type { BatchView } from "../../data/gen/academy";
import type { Focus, Load, Nerve, Squad, SquadPair } from "../../data/gen/analysis";
import { read } from "../../data/queries";
import { dateAndTime } from "../../lib/format";
import { t } from "../../strings.en";
import { WeekBars } from "../../ui/analysis";
import { Avatar, AvatarStack } from "../../ui/brand";
import { Button, Chips } from "../../ui/controls";
import { Empty, List, Loaded, Page, Row, Section, Tile } from "../../ui/layout";
import { NetsSheet } from "./nets";

const loadsFirst = 5;

function Loads({ loads, onAdd }: { loads: Load[]; onAdd: () => void }) {
  const [all, setAll] = useState(false);
  const rises = loads.filter((l) => l.status === "rise").length;
  const shown = all ? loads : loads.slice(0, Math.max(rises, loadsFirst));
  return (
    <Section
      title={t.analysis.workload}
      help={rises > 0 ? t.analysis.rises(rises) : t.analysis.noRises}
      action={
        <Button size="sm" icon="Plus" onClick={onAdd}>
          {t.nets.add}
        </Button>
      }
    >
      {loads.length > 0 && (
        <List>
          {shown.map((load) => (
            <Row
              key={load.id}
              lead={<Avatar id={load.id} />}
              title={load.name}
              sub={
                load.status === "rise" ? (
                  <span className="text-warn font-semibold">
                    {t.analysis.weekUsual(load.week, load.usual)}
                  </span>
                ) : (
                  t.analysis.weekUsual(load.week, load.usual)
                )
              }
              end={<WeekBars weeks={load.weeks} rise={load.status === "rise"} />}
              to={`/people/${load.id}?tab=analysis`}
            />
          ))}
        </List>
      )}
      {shown.length < loads.length && (
        <Button onClick={() => setAll(true)}>{t.analysis.showAll(loads.length)}</Button>
      )}
    </Section>
  );
}

function FocusGroups({ focus }: { focus: Focus[] }) {
  const [open, setOpen] = useState<string>();
  if (focus.length === 0) return null;
  return (
    <Section title={t.analysis.focus} help={t.analysis.focusHelp}>
      <List>
        {focus.map((f) => (
          <div key={f.key}>
            <Row
              title={f.label}
              sub={t.count.players(f.people.length)}
              end={
                <AvatarStack ids={f.people.slice(0, 4).map((p) => p.id)} total={f.people.length} />
              }
              pressed={open === f.key}
              onPick={() => setOpen(open === f.key ? undefined : f.key)}
            />
            {open === f.key && (
              <div className="pl-4">
                {f.people.map((p) => (
                  <Row
                    key={p.id}
                    lead={<Avatar id={p.id} size="sm" />}
                    title={p.name}
                    to={`/people/${p.id}?tab=analysis`}
                  />
                ))}
              </div>
            )}
          </div>
        ))}
      </List>
    </Section>
  );
}

function Partners({ pairs, names }: { pairs: SquadPair[]; names: Map<string, string> }) {
  if (pairs.length === 0) return null;
  return (
    <Section title={t.analysis.bestPairs} help={t.analysis.bestPairsHelp}>
      <List>
        {pairs.map((pair) => (
          <Row
            key={`${pair.person}${pair.partner}`}
            lead={<AvatarStack ids={[pair.person, pair.partner]} total={2} />}
            title={t.analysis.and(names.get(pair.person) ?? "", names.get(pair.partner) ?? "")}
            sub={pair.text}
            end={
              <span className="text-right">
                <b className="type-figure-lg block">{Math.round(pair.average)}</b>
                <small className="text-muted">{t.analysis.aStand}</small>
              </span>
            }
          />
        ))}
      </List>
    </Section>
  );
}

function Nerves({ nerves }: { nerves: Nerve[] }) {
  if (nerves.length === 0) return null;
  return (
    <Section title={t.analysis.nerves} help={t.analysis.nervesHelp}>
      <List>
        {nerves.map((nerve) => (
          <Row
            key={`${nerve.id}${nerve.bowling}`}
            lead={<Avatar id={nerve.id} />}
            title={nerve.name}
            sub={t.analysis.nerve(nerve.bowling, nerve.row.balls)}
            end={
              <span className="text-right">
                <b className="type-figure-lg block">{`+${nerve.row.change}`}</b>
                <small className="text-muted">{nerve.unit}</small>
              </span>
            }
            to={`/people/${nerve.id}?tab=analysis`}
          />
        ))}
      </List>
    </Section>
  );
}

function Found({ squad }: { squad: Squad }) {
  const [adding, setAdding] = useState(false);
  const names = new Map(squad.squad.map((p) => [p.id, p.name]));
  const cricket = squad.sport === "cricket";
  if (squad.squad.length === 0 || (!cricket && squad.focus.length === 0))
    return (
      <Empty icon="ChartBar" title={t.analysis.empty}>
        {t.analysis.emptyHelp}
      </Empty>
    );
  return (
    <>
      {squad.next.length > 0 && (
        <Section title={t.analysis.nextPlans}>
          <List>
            {squad.next.map((match) => (
              <Row
                key={match.id}
                lead={<Tile name="Clipboard" />}
                title={match.title}
                sub={dateAndTime(match.starts_at)}
                to={`/matches/${match.id}?tab=plan`}
              />
            ))}
          </List>
        </Section>
      )}
      {cricket && <Loads loads={squad.loads} onAdd={() => setAdding(true)} />}
      <FocusGroups focus={squad.focus} />
      <Partners pairs={squad.pairs} names={names} />
      <Nerves nerves={squad.nerves} />
      <NetsSheet players={squad.squad} open={adding} onClose={() => setAdding(false)} />
    </>
  );
}

export function AnalysisHub() {
  const { path } = useAcademy();
  const [batch, setBatch] = useState("");
  const batches = useQuery(read<BatchView[]>(`${path}/batches`));
  const squad = useQuery(read<Squad>(`${path}/analysis${batch && `?batch=${batch}`}`));
  return (
    <Page title={t.analysis.title} help={t.analysis.help} back="/squad" wide>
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
      <Loaded from={squad} rows={8}>
        {(found) => <Found key={batch} squad={found} />}
      </Loaded>
    </Page>
  );
}
