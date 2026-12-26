import type { Crest as CrestSpec } from "../../data/gen/api";
import { t } from "../../strings.en";
import { autoCrest, Crest, crestColors, initialsOf, inkOn } from "../../ui/brand";
import { Button } from "../../ui/controls";
import { crestMotifs, crestPatterns, crestShapes } from "../../ui/drawings";

const parts = [
  ["shape", t.crest.shape, Object.keys(crestShapes)],
  ["pattern", t.crest.pattern, Object.keys(crestPatterns)],
  ["motif", t.crest.motif, Object.keys(crestMotifs)],
] as const;

export function CrestMaker({
  name,
  crest,
  onChange,
}: {
  name: string;
  crest: CrestSpec;
  onChange: (crest: CrestSpec) => void;
}) {
  const letters = initialsOf(name) || "H";
  const change = (patch: Partial<CrestSpec>) => {
    const next = { ...crest, ...patch };
    onChange({ ...next, text: next.motif === "none" ? letters : "" });
  };
  return (
    <div className="hz-col gap-5">
      <div className="hz-col items-center">
        <Crest name={name} crest={crest} size="xl" />
        <Button
          size="sm"
          icon="RefreshCw"
          onClick={() => change(autoCrest(`${name} ${crypto.randomUUID()}`))}
        >
          {t.crest.shuffle}
        </Button>
      </div>
      {parts.map(([key, title, names]) => (
        <div key={key}>
          <div className="hz-label mb-2">{title}</div>
          <div className="hz-row hz-wrap gap-2" role="radiogroup" aria-label={title}>
            {names.map((value) => (
              <button
                key={value}
                type="button"
                role="radio"
                className="hz-opt"
                aria-checked={crest[key] === value}
                aria-label={t.crest.option(title, value)}
                onClick={() => change({ [key]: value })}
              >
                <Crest
                  name={name}
                  crest={{
                    ...crest,
                    [key]: value,
                    text: key === "motif" && value !== "none" ? "" : crest.text,
                  }}
                  size="sm"
                />
              </button>
            ))}
          </div>
        </div>
      ))}
      <div>
        <div className="hz-label mb-2">{t.crest.color}</div>
        <div className="hz-row hz-wrap gap-3" role="radiogroup" aria-label={t.crest.color}>
          {crestColors.map(([a, b]) => (
            <button
              key={a}
              type="button"
              role="radio"
              className="hz-sw"
              style={{ background: a }}
              aria-checked={crest.a === a}
              aria-label={t.crest.option(t.crest.color, a)}
              onClick={() => change({ a, b, c: inkOn(a) })}
            />
          ))}
        </div>
      </div>
    </div>
  );
}
