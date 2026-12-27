import { useQuery } from "@tanstack/react-query";
import { useParam } from "../../app/params";
import { download } from "../../data/client";
import type { ListPersonReportsRow } from "../../data/gen/db";
import type { Report } from "../../data/gen/progress";
import { read, useSave } from "../../data/queries";
import { fullDate } from "../../lib/format";
import { t } from "../../strings.en";
import { Button } from "../../ui/controls";
import { Empty, List, Loaded, Page, Row } from "../../ui/layout";
import { ReportBody } from "./content";

export function MyReports() {
  const reports = useQuery(read<ListPersonReportsRow[]>("/me/reports"));
  return (
    <Page title={t.reports.title} help={t.help.myCards} back="/progress">
      <Loaded from={reports}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="FileText" title={t.reports.empty}>
              {t.reports.emptyMine}
            </Empty>
          ) : (
            <List>
              {rows.map((r) => (
                <Row
                  key={r.id}
                  to={`/reports/${r.id}`}
                  title={t.reports.period(fullDate(r.from_day), fullDate(r.to_day))}
                  sub={r.academy}
                />
              ))}
            </List>
          )
        }
      </Loaded>
    </Page>
  );
}

export function MyReport() {
  const path = `/me/reports/${useParam("report")}`;
  const report = useQuery(read<Report>(path));
  const pdf = useSave(() => download(`${path}/pdf`, "report-card.pdf"));
  return (
    <Page
      title={t.reports.one}
      back="/reports"
      actions={
        report.data && (
          <Button size="sm" icon="FileDown" busy={pdf.isPending} onClick={() => pdf.mutate()}>
            {t.common.pdf}
          </Button>
        )
      }
    >
      <Loaded from={report}>{(r) => <ReportBody content={r.content} />}</Loaded>
    </Page>
  );
}
