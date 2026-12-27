import type { SessionView } from "../../data/gen/schedule";
import { clock } from "../../lib/format";
import { t } from "../../strings.en";
import { Badge, Row } from "../../ui/layout";

export function SessionRow({
  session,
  zone,
  staff,
}: {
  session: SessionView;
  zone: string;
  staff: boolean;
}) {
  const cancelled = session.status === "cancelled";
  const place = [session.batch_name, session.ground_name].filter(Boolean).join(", ");
  const coming = t.schedule.expected(session.members - session.out_count, session.members);
  return (
    <Row
      to={staff ? `/sessions/${session.id}` : undefined}
      lead={<b className="type-figure-lg min-w-18 shrink-0">{clock(session.starts_at, zone)}</b>}
      title={session.title}
      sub={staff && !cancelled ? `${place}. ${coming}` : place}
      end={
        cancelled ? (
          <Badge tone="bad">{t.schedule.cancelled}</Badge>
        ) : session.attendance_at && staff ? (
          <Badge tone="good" icon="Check">
            {t.schedule.taken}
          </Badge>
        ) : undefined
      }
    />
  );
}
