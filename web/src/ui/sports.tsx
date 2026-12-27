import credits from "../../../design/photos/credits.json";
import { t } from "../strings.en";
import { type Choice, steer } from "./controls";
import { Icon } from "./icon";

const files = import.meta.glob<string>("../../../design/photos/*.webp", {
  eager: true,
  import: "default",
  query: "?url",
});

const photoOf = (sport: string) => files[`../../../design/photos/${sport}.webp`];

export const photoCredits = credits;

export function SportCards({
  label,
  sports,
  value,
  onChange,
}: {
  label: string;
  sports: string[];
  value: string;
  onChange: (sport: string) => void;
}) {
  const options: Choice<string>[] = sports.map((id) => ({ value: id, label: t.sports[id] ?? id }));
  return (
    <div className="hz-sports" role="radiogroup" aria-label={label} onKeyDown={steer}>
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          role="radio"
          aria-checked={option.value === value}
          tabIndex={option.value === value ? 0 : -1}
          onClick={() => onChange(option.value)}
        >
          <img src={photoOf(option.value)} alt="" decoding="async" />
          <b>{option.label}</b>
          <span className="tick">
            <Icon name="Check" size={16} />
          </span>
        </button>
      ))}
    </div>
  );
}
