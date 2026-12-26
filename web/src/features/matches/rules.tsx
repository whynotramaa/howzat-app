import { useQuery } from "@tanstack/react-query";
import type { AppInfo } from "../../data/gen/api";
import { read } from "../../data/queries";
import { t } from "../../strings.en";
import { SelectField, Stepper, Switch } from "../../ui/controls";

export type Rules = Record<string, number | boolean>;

export const useAppInfo = () =>
  useQuery({ ...read<AppInfo>("/app", true), staleTime: Number.POSITIVE_INFINITY });

export function useFormats(sport: string) {
  const app = useAppInfo();
  return app.data?.sports.find((s) => s.id === sport)?.formats ?? [];
}

const same = (a: Rules, b: Rules) => Object.keys(a).every((key) => a[key] === b[key]);

export const startersIn = (rules: Rules) => Number(rules.players ?? rules.on_court ?? 11);

export function RulesField({
  sport,
  rules,
  onChange,
}: {
  sport: string;
  rules: Rules;
  onChange: (rules: Rules) => void;
}) {
  const formats = useFormats(sport);
  const known = formats.find((format) => same(format.rules, rules));
  return (
    <>
      <SelectField
        label={t.match.format}
        value={known?.name ?? ""}
        onChange={(name) => onChange(formats.find((f) => f.name === name)?.rules ?? rules)}
        options={[
          ...formats.map(({ name }) => ({ value: name, label: name })),
          ...(known ? [] : [{ value: "", label: t.match.ownRules }]),
        ]}
      />
      <details className="hz-card">
        <summary className="font-semibold min-h-11 content-center">{t.match.changeRules}</summary>
        <div className="hz-col gap-3 mt-3">
          {Object.entries(rules).map(([key, value]) =>
            typeof value === "boolean" ? (
              <Switch
                key={key}
                label={t.rules[key] ?? key}
                checked={value}
                onChange={(on) => onChange({ ...rules, [key]: on })}
              />
            ) : (
              <Stepper
                key={key}
                label={t.rules[key] ?? key}
                value={value}
                max={120}
                onChange={(next) => onChange({ ...rules, [key]: next })}
              />
            ),
          )}
        </div>
      </details>
    </>
  );
}
