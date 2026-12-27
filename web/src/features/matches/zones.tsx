import { t } from "../../strings.en";
import { buzz } from "../../ui/motion";

const middle = 150;
const point = (radius: number, angle: number) =>
  [middle + radius * Math.sin(angle), middle - radius * Math.cos(angle) * 0.98] as const;

export function ZoneWheel({
  value,
  onPick,
  label,
  bare,
}: {
  value?: number;
  onPick?: (zone: number) => void;
  label: string;
  bare?: boolean;
}) {
  return (
    <svg className="hz-pitch" viewBox="0 0 300 300" role="group" aria-label={label}>
      {t.zones.map((zone, i) => {
        const from = (i * Math.PI) / 4;
        const [x, y] = point(142, from);
        const [u, v] = point(142, from + Math.PI / 4);
        const [p, q] = point(108, from + Math.PI / 8);
        const on = value === i + 1;
        const words = zone.split(" ");
        const pick = () => {
          buzz(6);
          onPick?.(i + 1);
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
    </svg>
  );
}
