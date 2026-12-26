import { useQuery } from "@tanstack/react-query";
import type { ReactNode } from "react";
import type { Goal } from "../../data/gen/progress";
import { read } from "../../data/queries";
import { fullDate } from "../../lib/format";
import { t } from "../../strings.en";
import { Badge, Card, Empty, Loaded } from "../../ui/layout";

export function GoalsView({ path, extra }: { path: string; extra?: (goal: Goal) => ReactNode }) {
  const goals = useQuery(read<Goal[]>(path));
  return (
    <Loaded from={goals}>
      {(rows) =>
        rows.length === 0 ? (
          <Empty icon="Flag" title={t.goals.empty}>
            {t.goals.emptyHelp}
          </Empty>
        ) : (
          rows.map((goal) => (
            <Card key={goal.id}>
              <div className="hz-row hz-between gap-2 items-start">
                <h3 className="hz-h type-title wrap-anywhere">{goal.title}</h3>
                {goal.done_at && (
                  <Badge tone="good" icon="Check">
                    {t.goals.done}
                  </Badge>
                )}
              </div>
              {goal.stat_key && (
                <>
                  <p className="my-2 text-muted">
                    {t.goals.progress(
                      goal.stat_label,
                      goal.current_text || t.common.unknownDash,
                      goal.target ?? 0,
                      goal.lower_better,
                    )}
                  </p>
                  <div
                    className="hz-bar"
                    role="progressbar"
                    aria-label={goal.title}
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-valuenow={goal.percent ?? 0}
                  >
                    <i style={{ width: `${goal.percent ?? 0}%` }} />
                  </div>
                </>
              )}
              {goal.due_on && (
                <p className="type-callout text-muted mb-0 mt-3">
                  {t.goals.by(fullDate(goal.due_on))}
                </p>
              )}
              {extra?.(goal)}
            </Card>
          ))
        )
      }
    </Loaded>
  );
}
