import type { ReactNode } from "react";
import type { HistoryItem } from "../../data/gen/engine";
import { clock } from "../../lib/format";
import { t } from "../../strings.en";
import { Icon } from "../../ui/icon";
import { Moment } from "../../ui/moment";

export function Told({
  item,
  by,
  onPick,
}: {
  item: HistoryItem;
  by?: string;
  onPick?: () => void;
}) {
  const said = <span className={item.voided ? "line-through text-muted" : ""}>{item.line}</span>;
  const about = [
    item.head,
    item.amended && t.scoring.wasCorrected,
    clock(item.event.occurred_at),
    by,
  ]
    .filter(Boolean)
    .join(", ");
  const body: ReactNode = (
    <>
      <small>
        {item.ball && <strong>{item.ball}</strong>}
        {about}
      </small>
      <b>{said}</b>
    </>
  );
  if (item.stamp && !item.voided)
    return (
      <li>
        <Moment kind={item.kind} stamp={item.stamp} onPick={onPick}>
          {body}
        </Moment>
      </li>
    );
  return (
    <li>
      {onPick ? (
        <button type="button" className="plain" onClick={onPick}>
          <span className="tx">{body}</span>
          <Icon name="Pencil" size={18} />
        </button>
      ) : (
        <div className="plain">
          <span className="tx">{body}</span>
        </div>
      )}
    </li>
  );
}
