import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useAcademy, useMe } from "../../app/session";
import type { Overview } from "../../data/gen/academy";
import { read, send, useSave } from "../../data/queries";
import { money } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar, Crest } from "../../ui/brand";
import { Button, IconLink } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import { Banner, Card, List, Loaded, Page, Row, Section, Stat } from "../../ui/layout";
import { Confirm } from "../../ui/overlay";

const places: { to: string; icon: IconName; label: string }[] = [
  { to: "/academy/batches", icon: "Users", label: t.academy.batches },
  { to: "/academy/students", icon: "UserPlus", label: t.students.title },
  { to: "/academy/coaches", icon: "UserCog", label: t.academy.coaches },
  { to: "/academy/grounds", icon: "MapPin", label: t.academy.grounds },
  { to: "/academy/timetable", icon: "Calendar", label: t.academy.timetable },
  { to: "/academy/fees", icon: "Receipt", label: t.fees.title },
  { to: "/announcements", icon: "Send", label: t.news.title },
  { to: "/tournaments", icon: "Podium", label: t.nav.tournaments },
  { to: "/academy/branding", icon: "Shield", label: t.academy.branding },
  { to: "/academy/exports", icon: "FileDown", label: t.academy.exports },
  { to: "/academy/audit", icon: "History", label: t.academy.audit },
];

function DemoTools() {
  const { path } = useAcademy();
  const [asking, setAsking] = useState<"" | "reset" | "remove">("");
  const run = useSave(
    () =>
      asking === "reset" ? send("POST", `${path}/demo/reset`) : send("DELETE", `${path}/demo`),
    { after: () => window.location.assign("/") },
  );
  return (
    <Section title={t.academy.demo}>
      <div className="hz-grid2">
        <Button icon="RotateCcw" onClick={() => setAsking("reset")}>
          {t.academy.demoReset}
        </Button>
        <Button kind="danger" icon="Trash2" onClick={() => setAsking("remove")}>
          {t.common.remove}
        </Button>
      </div>
      <Confirm
        open={asking !== ""}
        onClose={() => setAsking("")}
        title={asking === "reset" ? t.academy.demoResetTitle : t.academy.demoRemoveTitle}
        yes={asking === "reset" ? t.academy.demoReset : t.common.remove}
        danger
        busy={run.isPending}
        onYes={() => run.mutate()}
      >
        {t.academy.demoHelp}
      </Confirm>
    </Section>
  );
}

export function AcademyHome() {
  const me = useMe();
  const { path, name, crest, currency, is_demo } = useAcademy();
  const overview = useQuery(read<Overview>(`${path}/overview`));
  return (
    <Page
      title={name}
      wide
      heading={
        <div className="hz-row mb-5">
          <Crest name={name} crest={crest} size="lg" />
          <h1 className="hz-h type-title-lg hz-grow wrap-anywhere">{name}</h1>
          <IconLink icon="Inbox" label={t.nav.inbox} to="/inbox" dot={me.unread > 0} />
        </div>
      }
    >
      <Loaded from={overview}>
        {(o) => (
          <>
            {o.joins > 0 && (
              <List>
                <Row
                  lead={<Icon name="UserPlus" />}
                  title={t.academy.waiting(o.joins)}
                  to="/academy/requests"
                />
              </List>
            )}
            {o.held_emails > 0 && <Banner icon="Mail">{t.academy.held(o.held_emails)}</Banner>}
            <Card>
              <div className="hz-grid2 gap-y-6">
                <Stat label={t.academy.active} value={o.students} />
                <Stat
                  label={t.academy.attendance}
                  value={o.attendance ?? t.common.unknownDash}
                  unit={typeof o.attendance === "number" ? "%" : ""}
                  note={
                    typeof o.attendance_prev === "number"
                      ? t.academy.lastMonth(`${o.attendance_prev}%`)
                      : undefined
                  }
                />
                <Stat
                  label={t.academy.outstanding}
                  value={money(o.outstanding, currency)}
                  note={
                    o.overdue_count > 0 ? t.academy.overdue(o.overdue_count) : t.academy.noneOverdue
                  }
                />
                <Stat label={t.academy.upcoming} value={o.matches.length} />
              </div>
            </Card>
            <Section title={t.academy.notesBy}>
              <List>
                {o.coaches.map((coach) => (
                  <Row
                    key={coach.id}
                    lead={<Avatar id={coach.id} size="sm" />}
                    title={coach.name}
                    end={<span className="type-figure">{t.academy.notes(coach.notes)}</span>}
                  />
                ))}
              </List>
            </Section>
          </>
        )}
      </Loaded>
      <Section title={t.academy.run}>
        <List>
          {places.map((place) => (
            <Row
              key={place.to}
              lead={<Icon name={place.icon} />}
              title={place.label}
              to={place.to}
            />
          ))}
        </List>
      </Section>
      {is_demo && <DemoTools />}
    </Page>
  );
}
