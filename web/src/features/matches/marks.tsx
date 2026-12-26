import type { CricketMark } from "../../data/gen/engine";

const looks: Record<string, string> = {
  dot: "m0",
  four: "m4",
  six: "m6",
  wicket: "mw",
  extra: "mx",
};

export function OverMarks({
  marks,
  balls,
  fresh,
}: {
  marks: CricketMark[];
  balls: number;
  fresh?: boolean;
}) {
  const left = Math.max(0, balls - marks.filter((m) => m.legal).length);
  return (
    <div className="hz-over">
      {marks.map((mark, i) => (
        <span
          key={mark.event_id}
          className={`hz-mark ${looks[mark.kind] ?? ""}${fresh && i === marks.length - 1 ? " new" : ""}`}
        >
          {mark.text}
        </span>
      ))}
      {Array.from({ length: left }, (_, i) => i).map((i) => (
        <span key={i} className="hz-mark e" aria-hidden="true" />
      ))}
    </div>
  );
}
