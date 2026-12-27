import type { CricketMark } from "../../data/gen/engine";
import { t } from "../../strings.en";

const looks: Record<string, string> = {
  dot: "m0",
  four: "m4",
  six: "m6",
  wicket: "mw",
  extra: "mx",
};

export function Mark({ kind, text, fresh }: { kind: string; text: string; fresh?: boolean }) {
  return <span className={`hz-mark ${looks[kind] ?? ""}${fresh ? " new" : ""}`}>{text}</span>;
}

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
        <Mark
          key={mark.event_id}
          kind={mark.kind}
          text={mark.text}
          fresh={fresh && i === marks.length - 1}
        />
      ))}
      {Array.from({ length: left }, (_, i) => i).map((i) => (
        <span key={i} className="hz-mark e" aria-hidden="true" />
      ))}
    </div>
  );
}

export function MarkKey() {
  return (
    <ul className="hz-markkey">
      {(["four", "six", "wicket", "extra"] as const).map((kind) => (
        <li key={kind}>
          <i className={looks[kind]} />
          {t.match.marks[kind]}
        </li>
      ))}
    </ul>
  );
}
