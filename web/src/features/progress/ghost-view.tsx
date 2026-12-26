import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import type { Curve, Ghost } from "../../data/gen/stats";
import { read } from "../../data/queries";
import { t } from "../../strings.en";
import { RaceChart } from "../../ui/charts";
import { SelectField } from "../../ui/controls";
import { Badge, Card, Empty, Loaded } from "../../ui/layout";
import type { Subject } from "./subject";

const valueAt = (curve: Curve, at: number) => curve.points.findLast((p) => p.at <= at)?.value ?? 0;

function gapOf(ghost: Ghost) {
  if (!ghost.current || !ghost.past) return "";
  const at = ghost.current.points.at(-1)?.at ?? 0;
  const gap = ghost.current.total - valueAt(ghost.past, at);
  const what = ghost.up.toLowerCase();
  if (gap === 0) return t.ghost.level;
  return gap > 0 ? t.ghost.ahead(gap, what) : t.ghost.behind(-gap, what);
}

export function GhostView({ subject }: { subject: Subject }) {
  const [against, setAgainst] = useState("");
  const ghost = useQuery({
    ...read<Ghost>(`${subject.ghost}?against=${against}`),
    refetchInterval: (query) => (query.state.data?.current?.live ? 5000 : false),
  });
  return (
    <Loaded from={ghost}>
      {(g) =>
        !g.current ? (
          <Empty icon="Users" title={t.ghost.empty}>
            {t.ghost.emptyHelp}
          </Empty>
        ) : (
          <>
            {g.current.live && <Badge tone="live">{t.match.status.live}</Badge>}
            <Card>
              <p className="type-title m-0">{g.past ? gapOf(g) : t.ghost.first}</p>
              <p className="type-callout text-muted mt-1 mb-4">
                {t.ghost.axes(g.up, g.across.toLowerCase())}
              </p>
              <RaceChart
                now={g.current.points}
                past={g.past?.points ?? []}
                across={g.across}
                label={t.ghost.chart(g.up, g.current.total, g.past?.total)}
                say={(at, now, past) => t.ghost.tip(g.across, at, now, past)}
              />
              <div className="hz-legend mt-3">
                <span>
                  <i className="bg-chart-1" />
                  {g.current.label}
                </span>
                {g.past && (
                  <span>
                    <i className="bg-line-strong" />
                    {g.past.label}
                  </span>
                )}
              </div>
            </Card>
            {g.choices.length > 0 && (
              <SelectField
                label={t.ghost.against}
                value={against || (g.past?.key ?? "")}
                onChange={setAgainst}
                options={g.choices.map((c) => ({ value: c.key, label: `${c.label}, ${c.total}` }))}
              />
            )}
          </>
        )
      }
    </Loaded>
  );
}
