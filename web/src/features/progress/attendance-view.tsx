import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import type { AttendanceView as View } from "../../data/gen/schedule";
import { read } from "../../data/queries";
import { clock, isoDay, monthOf, shortDay } from "../../lib/format";
import { t } from "../../strings.en";
import { IconButton } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import { Card, Empty, Loaded, Stat } from "../../ui/layout";

const looks: Record<string, { look: string; icon: IconName }> = {
  present: { look: "p", icon: "Check" },
  late: { look: "l", icon: "Clock" },
  absent: { look: "m", icon: "X" },
};

function shift(month: string, by: number) {
  const [year = 0, at = 1] = month.split("-").map(Number);
  return new Date(Date.UTC(year, at - 1 + by, 1)).toISOString().slice(0, 7);
}

export function AttendanceView({ path }: { path: string }) {
  const now = isoDay(new Date()).slice(0, 7);
  const [month, setMonth] = useState(now);
  const [on, setOn] = useState("");
  const view = useQuery(read<View>(`${path}?month=${month}`));
  return (
    <>
      <div className="hz-row hz-between">
        <IconButton
          icon="ChevronLeft"
          label={t.attendance.earlier}
          onClick={() => setMonth(shift(month, -1))}
        />
        <b className="type-title">{monthOf(`${month}-01`)}</b>
        <IconButton
          icon="ChevronRight"
          label={t.attendance.later}
          disabled={month >= now}
          onClick={() => setMonth(shift(month, 1))}
        />
      </div>
      <Loaded from={view}>
        {(v) => {
          if (v.total === 0)
            return (
              <Empty icon="Calendar" title={t.attendance.empty}>
                {t.attendance.emptyHelp}
              </Empty>
            );
          const days = v.days.toReversed();
          const picked = days.find((d) => d.session_id === on) ?? days.at(-1);
          return (
            <Card>
              <Stat
                label={t.attendance.came(v.attended, v.total)}
                value={v.percent ?? 0}
                unit="%"
              />
              <div className="hz-sess">
                {days.map((day) => {
                  const look = looks[day.status];
                  return (
                    <button
                      key={day.session_id}
                      type="button"
                      className={look?.look}
                      aria-pressed={day === picked}
                      aria-label={`${shortDay(day.starts_at)}, ${t.attendance.status[day.status as "present"]}`}
                      onClick={() => setOn(day.session_id)}
                    >
                      <span className="bar">
                        <span className="fl" />
                        {look && <Icon name={look.icon} size={18} />}
                      </span>
                      <span className="d">{new Date(day.starts_at).getDate()}</span>
                    </button>
                  );
                })}
              </div>
              {picked && (
                <div className="hz-sessd">
                  <b className="hz-grow hz-trunc">{picked.title}</b>
                  <span className="type-callout text-muted">
                    {shortDay(picked.starts_at)}, {clock(picked.starts_at)}
                  </span>
                  <b className="type-callout">{t.attendance.status[picked.status as "present"]}</b>
                </div>
              )}
            </Card>
          );
        }}
      </Loaded>
    </>
  );
}
