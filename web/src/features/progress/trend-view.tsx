import { useQuery } from "@tanstack/react-query";
import type { TagTrendRow } from "../../data/gen/db";
import { read } from "../../data/queries";
import { monthOf } from "../../lib/format";
import { t } from "../../strings.en";
import { Empty, Loaded, Section } from "../../ui/layout";
import { DirectionBadge, SkillName } from "../notes/note-card";

export function TrendView({ path, sport }: { path: string; sport: string }) {
  const tags = useQuery(read<TagTrendRow[]>(path));
  return (
    <Section title={t.trend.title}>
      <Loaded from={tags} rows={2}>
        {(rows) => {
          if (rows.length === 0)
            return (
              <Empty icon="Tag" title={t.trend.empty}>
                {t.trend.emptyHelp}
              </Empty>
            );
          const skills = Map.groupBy(rows, (row) => row.skill);
          const order = [...skills].sort(([, a], [, b]) => b.length - a.length);
          return (
            <div className="hz-list">
              {order.map(([skill, hits]) => (
                <div key={skill} className="hz-li items-start flex-col gap-2">
                  <b className="t">
                    <SkillName sport={sport} skill={skill} />
                  </b>
                  {hits.map((hit) => (
                    <div
                      key={`${hit.month}-${hit.direction}`}
                      className="hz-row hz-between w-full gap-2"
                    >
                      <span className="s">{monthOf(`${hit.month}-01`)}</span>
                      <span className="hz-row gap-2">
                        <DirectionBadge direction={hit.direction} />
                        <span className="type-figure">{t.trend.times(hit.hits)}</span>
                      </span>
                    </div>
                  ))}
                </div>
              ))}
            </div>
          );
        }}
      </Loaded>
    </Section>
  );
}
