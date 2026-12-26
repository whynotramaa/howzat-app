import { useState } from "react";
import { useMe, usePlace, useSport } from "../../app/session";
import { t } from "../../strings.en";
import { Segmented, Tabs } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { List, Page, Row } from "../../ui/layout";
import { AttendanceView } from "./attendance-view";
import { GhostView } from "./ghost-view";
import { GoalsView } from "./goals-view";
import { StatsView } from "./stats-view";
import { me as mine } from "./subject";
import { TrendView } from "./trend-view";

type Tab = "stats" | "ghost" | "skills" | "goals" | "attendance";

export function Progress() {
  const me = useMe();
  const { academy } = usePlace();
  const [sport, setSport] = useState(useSport());
  const [tab, setTab] = useState<Tab>("stats");
  const subject = mine(
    sport,
    academy ? `/academies/${academy.id}/people/${me.person?.id}/tags` : undefined,
  );
  const tabs: { value: Tab; label: string }[] = [
    { value: "stats", label: t.progress.stats },
    { value: "ghost", label: t.progress.ghost },
    { value: "skills", label: t.progress.skills },
    { value: "goals", label: t.progress.goals },
    { value: "attendance", label: t.attendance.title },
  ];
  return (
    <Page title={t.nav.progress} sky="pitch">
      {!academy && me.sports.length > 1 && (
        <Segmented
          label={t.progress.sport}
          value={sport}
          onChange={setSport}
          options={me.sports.map((s) => ({ value: s.sport, label: t.sports[s.sport] ?? s.sport }))}
        />
      )}
      <Tabs
        label={t.nav.progress}
        value={tab}
        onChange={setTab}
        options={academy ? tabs : tabs.slice(0, 2)}
      />
      {tab === "stats" && (
        <>
          {academy && (
            <List>
              <Row lead={<Icon name="MessageSquare" />} title={t.notes.title} to="/notes" />
              <Row lead={<Icon name="FileText" />} title={t.reports.title} to="/reports" />
              <Row lead={<Icon name="Receipt" />} title={t.fees.title} to="/fees" />
            </List>
          )}
          <StatsView key={sport} subject={subject} />
        </>
      )}
      {tab === "ghost" && <GhostView key={sport} subject={subject} />}
      {tab === "skills" && subject.tags && <TrendView path={subject.tags} sport={sport} />}
      {tab === "goals" && <GoalsView path={subject.goals} />}
      {tab === "attendance" && <AttendanceView path={subject.attendance} />}
    </Page>
  );
}
