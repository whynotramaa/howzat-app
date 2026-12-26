import type { ReportContent } from "../../data/gen/progress";
import { fullDate } from "../../lib/format";
import { t } from "../../strings.en";
import { Card, List, Row, Section, Stat } from "../../ui/layout";

export function ReportBody({ content }: { content: ReportContent }) {
  const { attendance, previous } = content;
  return (
    <>
      <p className="m-0 text-muted">
        {t.reports.period(fullDate(content.from_day), fullDate(content.to_day))}
      </p>
      <Card>
        <div className="hz-grid2">
          <Stat
            label={t.attendance.title}
            value={attendance.percent ?? t.common.unknownDash}
            unit={attendance.percent === undefined || attendance.percent === null ? "" : "%"}
            note={
              typeof previous.percent === "number"
                ? t.reports.before(`${previous.percent}%`)
                : undefined
            }
          />
          <Stat label={t.stats.matches} value={content.matches} />
        </div>
      </Card>
      {content.comment && (
        <Section title={t.reports.comment}>
          <Card>
            <p className="type-body-lg m-0 whitespace-pre-line wrap-anywhere">{content.comment}</p>
            <p className="type-callout text-muted mb-0">{content.coach}</p>
          </Card>
        </Section>
      )}
      {content.ratings.length > 0 && (
        <Section title={t.reports.ratings}>
          <Card>
            <div className="hz-col gap-5">
              {content.ratings.map((r) => (
                <div key={r.skill}>
                  <div className="hz-row hz-between mb-2">
                    <b>{r.label}</b>
                    <span className="type-callout text-muted">{t.ratings[r.score]}</span>
                  </div>
                  <div className="hz-bar" role="img" aria-label={t.reports.outOf(r.label, r.score)}>
                    <i style={{ width: `${r.score * 20}%` }} />
                  </div>
                </div>
              ))}
            </div>
          </Card>
        </Section>
      )}
      {content.stats.length > 0 && (
        <Section title={t.progress.stats}>
          <Card>
            <div className="grid grid-cols-3 gap-x-3 gap-y-5">
              {content.stats.map((s) => (
                <Stat
                  key={s.key}
                  label={s.label}
                  value={s.text || t.common.unknownDash}
                  note={s.before && t.reports.before(s.before)}
                />
              ))}
            </div>
          </Card>
        </Section>
      )}
      {content.tags.length > 0 && (
        <Section title={t.trend.title}>
          <List>
            {content.tags.map((tag) => (
              <div key={`${tag.label}${tag.text}`} className="hz-li">
                <span className="hz-grow">
                  <span className="t block">{tag.label}</span>
                  <span className="s block">{tag.text}</span>
                </span>
              </div>
            ))}
          </List>
        </Section>
      )}
      {content.goals.length > 0 && (
        <Section title={t.progress.goals}>
          <List>
            {content.goals.map((goal) => (
              <Row
                key={goal.id}
                title={goal.title}
                sub={
                  goal.done_at
                    ? t.goals.done
                    : typeof goal.percent === "number"
                      ? t.reports.reached(goal.percent)
                      : undefined
                }
              />
            ))}
          </List>
        </Section>
      )}
    </>
  );
}
