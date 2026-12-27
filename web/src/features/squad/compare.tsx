import { useQueries } from "@tanstack/react-query";
import { type CSSProperties, Fragment } from "react";
import { useParam } from "../../app/params";
import { useAcademy } from "../../app/session";
import type { StudentView } from "../../data/gen/academy";
import type { Stat } from "../../data/gen/engine";
import type { PersonStats } from "../../data/gen/stats";
import { read } from "../../data/queries";
import { firstName } from "../../lib/format";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Card, Empty, Loaded, Page, Section } from "../../ui/layout";
import { groupsOf } from "../progress/stats-view";

const grow = (stat: Stat | undefined): CSSProperties => ({
  flexGrow: Math.max(stat?.value ?? 0, 0.001),
});

const bothCount = (left: Stat, right: Stat | undefined) =>
  left.value !== undefined && right?.value !== undefined && left.value + right.value > 0;

export function Compare() {
  const { path } = useAcademy();
  const ids = [useParam("one"), useParam("two")];
  const people = useQueries({
    queries: ids.map((id) => read<StudentView>(`${path}/people/${id}`)),
  });
  const stats = useQueries({
    queries: ids.map((id) => read<PersonStats>(`${path}/people/${id}/stats`)),
  });
  const [one, two] = stats;
  if (!one || !two) return null;
  return (
    <Page title={t.squad.compare} help={t.help.compare} back="/squad">
      <div className="hz-duo">
        {people.map((p, i) => (
          <div key={ids[i]}>
            <Avatar id={ids[i] ?? ""} />
            <span className="min-w-0">
              <b className="hz-trunc block">{p.data ? firstName(p.data.name) : ""}</b>
              <i />
            </span>
          </div>
        ))}
      </div>
      <Loaded from={one}>
        {(a) => (
          <Loaded from={two}>
            {(b) =>
              a.stats.length === 0 ? (
                <Empty icon="ChartBar" title={t.stats.empty}>
                  {t.stats.emptyHelp}
                </Empty>
              ) : (
                groupsOf(a.stats).map((group) => (
                  <Section key={group} title={group}>
                    <Card>
                      <div className="hz-cmp">
                        {a.stats
                          .filter((s) => s.group === group)
                          .map((left) => {
                            const right = b.stats.find((s) => s.key === left.key);
                            return (
                              <Fragment key={left.key}>
                                <span>{left.text || t.common.unknownDash}</span>
                                <span>{left.label}</span>
                                <span>{right?.text || t.common.unknownDash}</span>
                                <span className="bars" aria-hidden="true">
                                  {bothCount(left, right) && (
                                    <>
                                      <i style={grow(left)} />
                                      <i style={grow(right)} />
                                    </>
                                  )}
                                </span>
                              </Fragment>
                            );
                          })}
                      </div>
                    </Card>
                  </Section>
                ))
              )
            }
          </Loaded>
        )}
      </Loaded>
    </Page>
  );
}
