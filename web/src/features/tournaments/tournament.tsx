import { useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { download, request } from "../../data/client";
import type { View } from "../../data/gen/tournaments";
import { refresh, useSave } from "../../data/queries";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, IconButton, LinkButton, Tabs } from "../../ui/controls";
import { Empty, List, Loaded, Page, Row } from "../../ui/layout";
import { type Action, Confirm, MenuButton, Sheet } from "../../ui/overlay";
import { shareLink } from "../../ui/share";
import { Bracket, datesOf, StageBadge, type Teams } from "./bits";
import { byId, faceSeed, making, useChange, useTournament } from "./cup";
import { Fixtures } from "./fixtures";
import { MakeTeams, Picking } from "./making";
import { PointsField, type PointsRule } from "./points";
import { Entries } from "./sides";
import { BestPlayer, Boards, Squads, Standings } from "./tables";

type Tab = "fixtures" | "table" | "bracket" | "squads" | "leaders";

export function tabsOf(view: View): Tab[] {
  const tabs: Tab[] = ["fixtures"];
  if (view.format !== "knockout") tabs.push("table");
  if (view.format !== "league") tabs.push("bracket");
  return [...tabs, "squads", "leaders"];
}

export function Heading({ view, by }: { view: View; by?: string }) {
  return (
    <header className="hz-col gap-2">
      <h1 className="hz-h type-title-xl m-0 wrap-anywhere">{view.name}</h1>
      <div className="hz-row gap-2 flex-wrap text-muted">
        <StageBadge status={view.status} />
        <span>{[by, t.sports[view.sport], datesOf(view)].filter(Boolean).join(", ")}</span>
      </div>
    </header>
  );
}

export function Results({ view, at }: { view: View; at?: string }) {
  const [tab, setTab] = useState<Tab>("fixtures");
  const teams = byId(view.teams);
  return (
    <>
      <BestPlayer view={view} teams={teams} />
      <Tabs
        label={t.cup.parts}
        value={tab}
        onChange={setTab}
        options={tabsOf(view).map((value) => ({ value, label: t.cup.tabs[value] }))}
      />
      <Part tab={tab} view={view} teams={teams} at={at} />
    </>
  );
}

function Part({ tab, view, teams, at }: { tab: Tab; view: View; teams: Teams; at?: string }) {
  switch (tab) {
    case "fixtures":
      return <Fixtures view={view} teams={teams} at={at} />;
    case "table":
      return <Standings view={view} teams={teams} at={at} />;
    case "bracket":
      return (
        <Bracket fixtures={view.fixtures.filter((f) => f.stage === "knockout")} teams={teams} />
      );
    case "squads":
      return <Squads view={view} />;
    default:
      return <Boards view={view} teams={teams} />;
  }
}

function AwardPicker({ view, at, onDone }: { view: View; at: string; onDone: () => void }) {
  const change = useChange(at, { done: t.common.saved, after: onDone });
  const teams = byId(view.teams);
  const suggested = view.suggested.map((s) => s.player);
  const rank = (id: string) => (suggested.includes(id) ? suggested.indexOf(id) : suggested.length);
  const rows = view.players
    .filter((p) => p.team_id)
    .toSorted((a, b) => rank(a.id) - rank(b.id) || a.name.localeCompare(b.name));
  return (
    <List>
      {rows.map((p) => (
        <Row
          key={p.id}
          lead={<Avatar id={faceSeed(p)} size="sm" />}
          title={p.name}
          sub={[teams.get(p.team_id)?.name, suggested.includes(p.id) && t.cup.suggested]
            .filter(Boolean)
            .join(", ")}
          pressed={view.best_player === p.id}
          onPick={() => change.mutate({ method: "PUT", to: "/award", body: { player: p.id } })}
        />
      ))}
    </List>
  );
}

function PointsEditor({ view, at, onDone }: { view: View; at: string; onDone: () => void }) {
  const { points, tiebreakers } = view.settings;
  const [value, setValue] = useState<PointsRule>({ points, tiebreakers });
  const change = useChange(at, { done: t.common.saved, after: onDone });
  return (
    <div className="hz-col gap-4">
      <PointsField sport={view.sport} value={value} onChange={setValue} />
      <Button
        kind="primary"
        full
        busy={change.isPending}
        onClick={() => change.mutate({ method: "PUT", to: "/points", body: value })}
      >
        {t.common.save}
      </Button>
    </div>
  );
}

type Asking = "points" | "award" | "unschedule" | "delete" | "private";

function Manage({ view, at }: { view: View; at: string }) {
  const navigate = useNavigate();
  const [asking, setAsking] = useState<Asking>();
  const close = () => setAsking(undefined);
  const change = useChange(at, { after: close });
  const poster = useSave(() => download(`${at}/poster`, "poster.pdf"));
  const remove = useSave(() => request(at, { method: "DELETE" }), {
    after: () => {
      void refresh(at.slice(0, at.lastIndexOf("/")));
      void navigate({ to: "/tournaments", replace: true });
    },
  });
  const link = `${location.origin}/t/${view.public_token}`;
  const share = (on: boolean) => ({ method: "PUT", to: "/sharing", body: { public: on } }) as const;
  const publish = async (then: () => unknown) => {
    if (!view.public) await change.mutateAsync(share(true));
    await then();
  };
  const actions: Action[] = [];
  const add = (when: boolean, action: Action) => when && actions.push(action);
  add(making(view), {
    label: t.cup.settings,
    icon: "Settings",
    onPick: () => void navigate({ to: `/tournaments/${view.id}/edit` }),
  });
  add(!making(view) && view.format !== "knockout" && view.status === "scheduled", {
    label: t.cup.points,
    icon: "Settings",
    onPick: () => setAsking("points"),
  });
  add(!making(view), {
    label: t.cup.chooseBest,
    icon: "Star",
    onPick: () => setAsking("award"),
  });
  add(!making(view), {
    label: t.cup.poster,
    icon: "Printer",
    onPick: () => void publish(() => poster.mutateAsync()),
  });
  add(view.status === "scheduled", {
    label: t.cup.backToTeams,
    icon: "RotateCcw",
    onPick: () => setAsking("unschedule"),
  });
  add(view.public, {
    label: t.cup.stopSharing,
    icon: "Lock",
    onPick: () => setAsking("private"),
  });
  add(view.status === "draft", {
    label: t.cup.delete,
    icon: "Trash2",
    danger: true,
    onPick: () => setAsking("delete"),
  });
  return (
    <>
      <IconButton
        icon="Share2"
        label={t.common.share}
        onClick={() => void publish(() => shareLink(link, view.name))}
      />
      <MenuButton label={t.cup.manage} actions={actions} />
      <Sheet title={t.cup.points} open={asking === "points"} onClose={close}>
        {asking === "points" && <PointsEditor view={view} at={at} onDone={close} />}
      </Sheet>
      <Sheet title={t.cup.chooseBest} open={asking === "award"} onClose={close}>
        {asking === "award" && <AwardPicker view={view} at={at} onDone={close} />}
      </Sheet>
      <Confirm
        title={t.cup.backToTeams}
        open={asking === "unschedule"}
        yes={t.cup.backToTeams}
        danger
        busy={change.isPending}
        onClose={close}
        onYes={() => change.mutate({ method: "DELETE", to: "/fixtures" })}
      >
        {t.cup.backToTeamsHelp}
      </Confirm>
      <Confirm
        title={t.cup.stopSharing}
        open={asking === "private"}
        yes={t.cup.stopSharing}
        busy={change.isPending}
        onClose={close}
        onYes={() => change.mutate(share(false))}
      >
        {t.cup.stopSharingHelp}
      </Confirm>
      <Confirm
        title={t.cup.delete}
        open={asking === "delete"}
        yes={t.common.delete}
        danger
        busy={remove.isPending}
        onClose={close}
        onYes={() => remove.mutate()}
      >
        {t.cup.deleteHelp}
      </Confirm>
    </>
  );
}

function Preparing({ view, at }: { view: View; at: string }) {
  if (view.turn) return <Picking view={view} at={at} />;
  if (view.manage) return null;
  return view.teams.some((team) => team.size > 0) ? (
    <Squads view={view} />
  ) : (
    <Empty icon="Podium" title={t.cup.beingMade}>
      {t.cup.beingMadeHelp}
    </Empty>
  );
}

export function TournamentScreen() {
  const { at, tournament } = useTournament();
  const view = tournament.data;
  return (
    <Page
      title={view?.name ?? t.nav.tournaments}
      heading={
        view ? (
          <div className="mb-5">
            <Heading view={view} />
          </div>
        ) : null
      }
      back="/tournaments"
      sky="pitch"
      wide
      actions={view?.manage && <Manage view={view} at={at} />}
    >
      <Loaded from={tournament} rows={6}>
        {(cup) =>
          making(cup) ? (
            <>
              <Preparing view={cup} at={at} />
              {!cup.manage && cup.settings.method === "auction" && (
                <LinkButton to={`/tournaments/${cup.id}/auction`} icon="Gavel" full>
                  {t.auction.watch}
                </LinkButton>
              )}
              {cup.manage && (
                <>
                  <Entries view={cup} at={at} />
                  <MakeTeams view={cup} at={at} />
                </>
              )}
            </>
          ) : (
            <Results view={cup} at={cup.manage ? at : undefined} />
          )
        }
      </Loaded>
    </Page>
  );
}
