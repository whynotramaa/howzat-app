import { download } from "../../data/client";
import type { ListEntriesRow } from "../../data/gen/db";
import type { Item } from "../../data/gen/fees";
import { useSave } from "../../data/queries";
import { fullDate, money } from "../../lib/format";
import { t } from "../../strings.en";
import { Button } from "../../ui/controls";
import { Badge, List, Row, Stat } from "../../ui/layout";

const tones = {
  paid: "good",
  part_paid: "warn",
  due: "info",
  overdue: "bad",
  waived: "plain",
} as const;

export const FeeBadge = ({ status }: { status: string }) => (
  <Badge tone={tones[status as keyof typeof tones] ?? "plain"}>{t.fees.status[status]}</Badge>
);

export function FeeFacts({ item }: { item: Item }) {
  return (
    <div className="hz-card">
      <div className="hz-row hz-between mb-4">
        <span className="text-muted">{t.fees.dueOn(fullDate(item.due_on))}</span>
        <FeeBadge status={item.status} />
      </div>
      <div className="hz-grid2 gap-y-4">
        <Stat label={t.fees.amount} value={money(item.amount, item.currency)} />
        <Stat label={t.fees.paid} value={money(item.paid, item.currency)} />
        <Stat label={t.fees.left} value={money(item.left, item.currency)} />
      </div>
    </div>
  );
}

export function Entries({
  entries,
  currency,
  onReverse,
}: {
  entries: ListEntriesRow[];
  currency: string;
  onReverse?: (entry: ListEntriesRow) => void;
}) {
  const receipt = useSave((e: ListEntriesRow) =>
    download(`/receipts/${e.receipt_id}`, `receipt-${e.receipt_number}.pdf`),
  );
  const canReverse = (e: ListEntriesRow) => Boolean(onReverse) && !e.reversed && !e.reverses;
  if (entries.length === 0) return <p className="text-muted m-0">{t.fees.noEntries}</p>;
  return (
    <List>
      {entries.map((entry) => (
        <div key={entry.id}>
          <Row
            title={`${entry.reverses ? t.fees.reversal : t.fees.kinds[entry.kind]}, ${money(entry.amount, currency)}`}
            sub={[fullDate(entry.paid_on), entry.method, entry.reference]
              .filter(Boolean)
              .join(", ")}
            end={entry.reversed && <Badge tone="bad">{t.fees.reversed}</Badge>}
          />
          {(entry.receipt_id || canReverse(entry)) && (
            <div className="px-4 pb-4">
              <div className="hz-actions">
                {entry.receipt_id && (
                  <Button
                    icon="Receipt"
                    busy={receipt.isPending && receipt.variables === entry}
                    onClick={() => receipt.mutate(entry)}
                  >
                    {t.fees.receipt(entry.receipt_number)}
                  </Button>
                )}
                {canReverse(entry) && (
                  <Button onClick={() => onReverse?.(entry)}>{t.fees.reverse}</Button>
                )}
              </div>
            </div>
          )}
        </div>
      ))}
    </List>
  );
}
