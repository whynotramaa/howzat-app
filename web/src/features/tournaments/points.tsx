import type { Points } from "../../data/gen/league";
import { t } from "../../strings.en";
import { IconButton, Stepper } from "../../ui/controls";
import { Card } from "../../ui/layout";

export type PointsRule = { points: Points; tiebreakers: string[] };

const keysFor = (sport: string): (keyof Points)[] => [
  "win",
  ...(sport === "volleyball"
    ? (["close_win", "close_loss"] as const)
    : sport === "basketball"
      ? []
      : (["draw"] as const)),
  "loss",
  "forfeit",
];

export function PointsField({
  sport,
  value,
  onChange,
}: {
  sport: string;
  value: PointsRule;
  onChange: (value: PointsRule) => void;
}) {
  const { points, tiebreakers } = value;
  const raise = (at: number) =>
    onChange({
      ...value,
      tiebreakers: tiebreakers.map((b, i) =>
        i === at - 1 ? (tiebreakers[at] ?? b) : i === at ? (tiebreakers[at - 1] ?? b) : b,
      ),
    });
  return (
    <Card>
      <div className="hz-col gap-3">
        <h3 className="hz-h type-title m-0">{t.cup.points}</h3>
        {keysFor(sport).map((key) => (
          <Stepper
            key={key}
            label={t.cup.pointsFor[key]}
            value={points[key]}
            max={10}
            onChange={(n) => onChange({ ...value, points: { ...points, [key]: n } })}
          />
        ))}
        <h3 className="hz-h type-title m-0">{t.cup.breakers}</h3>
        <p className="type-callout text-muted m-0">{t.cup.breakersHelp}</p>
        <ol className="hz-order">
          {tiebreakers.map((breaker, i) => (
            <li key={breaker}>
              <span className="hz-row hz-between min-h-12">
                {t.cup.breaker[breaker] ?? breaker}
                {i > 0 && (
                  <IconButton
                    kind="plain"
                    icon="ArrowUp"
                    label={t.cup.raise(t.cup.breaker[breaker] ?? breaker)}
                    onClick={() => raise(i)}
                  />
                )}
              </span>
            </li>
          ))}
        </ol>
      </div>
    </Card>
  );
}
