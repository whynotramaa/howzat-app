import { type ReactNode, useEffect, useRef } from "react";
import { t } from "../strings.en";
import { IconButton } from "./controls";

export function Steps({ at, of }: { at: number; of: number }) {
  return (
    <div className="hz-steps" role="img" aria-label={t.common.stepOf(at, of)}>
      {Array.from({ length: of }, (_, i) => (
        <i key={i} className={i < at ? "on" : ""} />
      ))}
    </div>
  );
}

export function Way({
  id,
  title,
  help,
  at,
  of,
  onBack,
  end,
  lead,
  children,
}: {
  id: string;
  title: string;
  help?: ReactNode;
  at?: number;
  of?: number;
  onBack?: () => void;
  end?: ReactNode;
  lead?: ReactNode;
  children: ReactNode;
}) {
  const seen = useRef({ id, at: at ?? 0, back: false });
  if (seen.current.id !== id) seen.current = { id, at: at ?? 0, back: (at ?? 0) < seen.current.at };
  useEffect(() => {
    document.title = `${title} · Howzat`;
  }, [title]);
  return (
    <main className={`hz-sky ${at ? "ocean" : "none"}`}>
      <div className={`hz-way${seen.current.back ? " back" : ""}`}>
        <div className="top">
          {onBack && (
            <IconButton kind="plain" icon="ChevronLeft" label={t.common.back} onClick={onBack} />
          )}
          {at && of ? <Steps at={at} of={of} /> : <span className="hz-grow" />}
          {end}
        </div>
        <div className="body" key={id}>
          <header>
            {lead}
            <h1 className="hz-h type-title-xl">{title}</h1>
            {help && <p className="hz-lead type-body">{help}</p>}
          </header>
          {children}
        </div>
      </div>
    </main>
  );
}
