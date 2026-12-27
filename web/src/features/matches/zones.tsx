import { t } from "../../strings.en";
import { type Aimed, useAim } from "../../ui/aim";
import { buzz, clamp } from "../../ui/motion";

const middle = 150;
const rope = 142;
const slice = Math.PI / 4;
const point = (radius: number, angle: number) =>
  [middle + radius * Math.sin(angle), middle - radius * Math.cos(angle) * 0.98] as const;

export type Reach = { zone: number; reach_x?: number; reach_y?: number };

function shotTo({ x, y }: Aimed) {
  const [dx, dy] = [x - middle, y - middle];
  const angle = (Math.atan2(dx, -dy) + Math.PI * 2) % (Math.PI * 2);
  const [endX, endY] = point(Math.min(Math.hypot(dx, dy), rope), angle);
  const percent = (value: number) => Math.round(clamp(value / 3, 1, 99));
  return {
    end: { x: endX, y: endY },
    zone: Math.min(Math.floor(angle / slice), t.zones.length - 1) + 1,
    reach_x: percent(endX),
    reach_y: percent(endY),
  };
}

export function ZoneWheel({
  value,
  onPick,
  label,
  bare,
}: {
  value?: number;
  onPick?: (reach: Reach) => void;
  label: string;
  bare?: boolean;
}) {
  const { at, busy, handlers } = useAim((spot) => {
    const { zone, reach_x, reach_y } = shotTo(spot);
    onPick?.({ zone, reach_x, reach_y });
  });
  const shot = at && shotTo(at);
  const chosen = shot?.zone ?? value;
  return (
    <svg
      className={`hz-pitch${onPick ? " aim" : ""}`}
      viewBox="0 0 300 300"
      role="group"
      aria-label={label}
      {...(onPick && handlers)}
    >
      {t.zones.map((zone, i) => {
        const from = i * slice;
        const [x, y] = point(rope, from);
        const [u, v] = point(rope, from + slice);
        const [p, q] = point(108, from + slice / 2);
        const on = chosen === i + 1;
        const words = zone.split(" ");
        const pick = () => {
          if (busy()) return;
          buzz(6);
          onPick?.({ zone: i + 1 });
        };
        return (
          <g key={zone}>
            <path
              className={`hz-zone${on ? " on" : ""}`}
              d={`M150 150 L${x} ${y} A142 139 0 0 1 ${u} ${v}Z`}
              {...(onPick && {
                role: "button",
                tabIndex: 0,
                "aria-label": zone,
                "aria-pressed": on,
                onClick: pick,
                onKeyDown: (event) => {
                  if (event.key !== "Enter" && event.key !== " ") return;
                  event.preventDefault();
                  pick();
                },
              })}
            />
            {!bare && (
              <text
                className={on ? "on" : ""}
                pointerEvents="none"
                x={p}
                y={q - (words.length > 1 ? 3 : -4)}
              >
                {words.map((word, line) => (
                  <tspan key={word} x={p} dy={line ? 14 : 0}>
                    {word}
                  </tspan>
                ))}
              </text>
            )}
          </g>
        );
      })}
      <ellipse
        cx="150"
        cy="150"
        rx="72"
        ry="71"
        fill="none"
        stroke="var(--pitch-line)"
        strokeDasharray="4 5"
        pointerEvents="none"
      />
      <rect x="141" y="124" width="18" height="52" rx="3" fill="var(--clay)" pointerEvents="none" />
      {shot && (
        <g className="hz-shot">
          <line x1={middle} y1={middle} x2={shot.end.x} y2={shot.end.y} />
          <circle className="halo" cx={shot.end.x} cy={shot.end.y} r="16" />
          <circle cx={shot.end.x} cy={shot.end.y} r="6" />
        </g>
      )}
    </svg>
  );
}
