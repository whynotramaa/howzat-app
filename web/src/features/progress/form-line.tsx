import type { State } from "../../data/gen/form";
import { t } from "../../strings.en";
import { Icon } from "../../ui/icon";
import { Card } from "../../ui/layout";

export function FormLine({ form }: { form: State }) {
  if (form.matches.length === 0) return null;
  const last = form.matches.slice(0, 5);
  return (
    <Card>
      <span className="hz-label">{t.form.last(last.length)}</span>
      <p className="type-figure-lg m-0 mt-1 wrap-anywhere">{last.map((m) => m.text).join(", ")}</p>
      {form.status === "not_enough" && (
        <p className="type-callout text-muted m-0 mt-1">
          {t.form.notEnough(form.needed - form.played)}
        </p>
      )}
      {form.dip && (
        <p className="hz-row gap-2 type-callout text-warn m-0 mt-2">
          <Icon name="ArrowDownRight" />
          {t.form.dip}
        </p>
      )}
    </Card>
  );
}
