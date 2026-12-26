import { addDays, longDay, weekday } from "../lib/format";

export function Week({
  first,
  days = 7,
  value,
  busy,
  onChange,
  label,
}: {
  first: string;
  days?: number;
  value: string;
  busy: (day: string) => boolean;
  onChange: (day: string) => void;
  label: string;
}) {
  return (
    <div className="hz-week" role="tablist" aria-label={label}>
      {Array.from({ length: days }, (_, i) => addDays(first, i)).map((day) => (
        <button
          key={day}
          type="button"
          role="tab"
          aria-selected={day === value}
          aria-label={longDay(day)}
          onClick={() => onChange(day)}
        >
          {weekday(day)}
          <b>{Number(day.slice(8))}</b>
          <i className={`pip${busy(day) ? "" : " no"}`} />
        </button>
      ))}
    </div>
  );
}
