import { useQuery } from "@tanstack/react-query";
import { type ReactNode, useState } from "react";
import type { Person, Side } from "../../data/gen/analysis";
import { read } from "../../data/queries";
import { t } from "../../strings.en";
import {
  Butterfly,
  DuelRows,
  LoadCalendar,
  type Named,
  PairWeb,
  PressureLanes,
  SkillChart,
} from "../../ui/analysis";
import { Button, Segmented } from "../../ui/controls";
import { Badge, Card, Empty, Loaded, Stat } from "../../ui/layout";
import { PitchHeat } from "../../ui/pitch-map";
import { NetsSheet, type Player, RemoveNets } from "./nets";

export function Block({
  title,
  lead,
  end,
  children,
}: {
  title: string;
  lead?: string;
  end?: ReactNode;
  children?: ReactNode;
}) {
  return (
    <Card>
      <div className="hz-row hz-between gap-3">
        <h3 className="hz-h type-title m-0">{title}</h3>
        {end}
      </div>
      {lead && <p className="type-callout text-muted m-0 mt-1">{lead}</p>}
      {children && <div className="mt-4">{children}</div>}
    </Card>
  );
}

function Skills({ view }: { view: Person }) {
  const [against, setAgainst] = useState<"group" | "over">("group");
  const web = against === "group" && view.group ? view.group : view.over;
  const note = web === view.group ? t.analysis.groupRing(view.peers) : t.analysis.ownRing;
  const known = web.levels.some((level) => level.enough);
  const trained = web.levels.some((level) => level.enough && level.minutes > 0);
  return (
    <>
      <Block title={t.analysis.skills} lead={web.lead}>
        <div className="hz-col gap-4">
          {view.group && (
            <Segmented
              label={t.analysis.against}
              value={against}
              onChange={setAgainst}
              options={[
                { value: "group", label: t.analysis.group },
                { value: "over", label: t.analysis.past },
              ]}
            />
          )}
          {known && <SkillChart key={against} web={web} />}
          <p className="hz-said">{known ? note : t.analysis.skillsNeed}</p>
        </div>
      </Block>
      {view.group && trained && web === view.group && (
        <Block title={t.analysis.training} lead={t.analysis.trainingHelp}>
          <Butterfly levels={web.levels} />
          <p className="hz-said mt-4">{t.analysis.trainingNote}</p>
        </Block>
      )}
    </>
  );
}

function Part({
  side,
  bowling,
  who,
}: {
  side: Side;
  bowling: boolean;
  who: (id: string) => Named;
}) {
  return (
    <>
      <Block title={t.analysis.pressure} lead={side.pressure.lead}>
        <PressureLanes pressure={side.pressure} />
      </Block>
      {side.duels.length > 0 && (
        <Block
          title={bowling ? t.analysis.againstBatters : t.analysis.againstBowlers}
          lead={t.analysis.duelHelp}
        >
          <DuelRows duels={side.duels} who={who} bowling={bowling} />
        </Block>
      )}
      <Block
        title={bowling ? t.pitch.title : t.pitch.batting}
        lead={side.pitch.cells.length > 0 ? side.pitch.lead : t.pitch.none}
      >
        {side.pitch.cells.length > 0 && <PitchHeat map={side.pitch} bowling={bowling} />}
      </Block>
    </>
  );
}

function Load({ view, player, path }: { view: Person; player?: Player; path: string }) {
  const [adding, setAdding] = useState(false);
  const load = view.workload;
  const add = player && (
    <Button size="sm" icon="Plus" onClick={() => setAdding(true)}>
      {t.nets.add}
    </Button>
  );
  return (
    <>
      <Block
        title={t.analysis.workload}
        lead={load?.lead ?? t.analysis.noLoad}
        end={
          load?.status === "rise" ? (
            <Badge tone="warn" icon="TrendingUp">
              {t.analysis.rise}
            </Badge>
          ) : (
            add
          )
        }
      >
        {load && load.peak > 0 && (
          <>
            <div className="hz-stats lead">
              <Stat label={t.analysis.thisWeek} value={load.week} />
              <Stat label={t.analysis.usualWeek} value={load.usual} />
              <Stat label={t.analysis.inARow} value={load.in_a_row} />
            </div>
            <LoadCalendar load={load} />
            {load.status === "rise" && add && <div className="mt-4">{add}</div>}
          </>
        )}
      </Block>
      {player && view.nets.length > 0 && <RemoveNets spells={view.nets} refresh={path} />}
      {player && <NetsSheet players={[player]} open={adding} onClose={() => setAdding(false)} />}
    </>
  );
}

export function AnalysisView({
  path,
  person,
  player,
}: {
  path: string;
  person: string;
  player?: Player;
}) {
  const analysis = useQuery(read<Person>(path));
  const [part, setPart] = useState<"batting" | "bowling">();
  return (
    <Loaded from={analysis}>
      {(view) => {
        const names = new Map(view.people.map((p) => [p.id, p]));
        const who = (id: string) => names.get(id) ?? { id, name: t.common.unknownDash };
        const main =
          (view.bowling?.balls ?? 0) > (view.batting?.balls ?? 0) ? "bowling" : "batting";
        const at = part ?? main;
        const side = view[at];
        const both = view.batting && view.bowling;
        const cricket = view.sport === "cricket";
        if (view.matches === 0 && !view.workload && !player)
          return (
            <Empty icon="ChartBar" title={t.analysis.empty}>
              {t.analysis.emptyHelp}
            </Empty>
          );
        return (
          <>
            <Skills view={view} />
            {both && (
              <Segmented
                label={t.insights.part}
                value={at}
                onChange={setPart}
                options={[
                  { value: "batting", label: t.analysis.batting },
                  { value: "bowling", label: t.analysis.bowling },
                ]}
              />
            )}
            {side && <Part key={at} side={side} bowling={at === "bowling"} who={who} />}
            {at === "batting" && view.pairs.length > 0 && (
              <Block title={t.analysis.pairs} lead={t.analysis.pairsHelp}>
                <PairWeb pairs={view.pairs} me={person} who={who} />
              </Block>
            )}
            {cricket && (at === "bowling" || !both) && (
              <Load view={view} player={player} path={path} />
            )}
          </>
        );
      }}
    </Loaded>
  );
}
