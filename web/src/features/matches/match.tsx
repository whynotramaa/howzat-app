import { useQuery, useQueryClient } from "@tanstack/react-query";
import { lazy, Suspense, useState } from "react";
import { useAsk, useParam } from "../../app/params";
import { usePlace } from "../../app/session";
import { LocalMatch } from "../../data/engine";
import type { CoachView, StudentRow } from "../../data/gen/academy";
import type { ListMatchReviewsRow } from "../../data/gen/db";
import type { Event } from "../../data/gen/engine";
import type { HistoryRow, LiveMatch, View } from "../../data/gen/matches";
import { keyOf, read, send, useSave } from "../../data/queries";
import { useStream } from "../../data/stream";
import { clock, dateAndTime } from "../../lib/format";
import { useOnline } from "../../lib/online";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import {
  Button,
  IconButton,
  LinkButton,
  Segmented,
  Switch,
  Tabs,
  TextField,
} from "../../ui/controls";
import {
  Badge,
  Banner,
  Card,
  Empty,
  List,
  Loaded,
  Page,
  Row,
  Section,
  Skeleton,
} from "../../ui/layout";
import { type Action, Confirm, MenuButton, Sheet } from "../../ui/overlay";
import { shareLink } from "../../ui/share";
import { lock } from "../scoring/lock";
import { isOver, MatchTitle } from "./bits";
import { Lineups, LiveBoard, ScoreTop } from "./board";

const StoryView = lazy(() => import("../analysis/story").then((m) => ({ default: m.StoryView })));
const Commentary = lazy(() => import("./commentary").then((m) => ({ default: m.Commentary })));
const LatestCall = lazy(() => import("./commentary").then((m) => ({ default: m.LatestCall })));
const PlanView = lazy(() => import("../analysis/plan").then((m) => ({ default: m.PlanView })));

type Tab = "score" | "commentary" | "story" | "plan" | "lineups" | "history";
type Asking = "scorer" | "kind" | "walkover" | "abandoned" | "cancelled" | "reopen";

export function MatchScreen() {
  const id = useParam("match");
  const path = `/matches/${id}`;
  const client = useQueryClient();
  const match = useQuery(read<View>(path));
  const connected = useStream(match.data && !match.error ? `${path}/stream` : undefined, (data) => {
    const live = JSON.parse(data) as LiveMatch;
    client.setQueryData<View>(keyOf(path), (old) =>
      old && (live.seq >= old.live.seq || live.epoch > old.live.epoch) ? { ...old, live } : old,
    );
  });
  return (
    <Page
      title={match.data?.live.title ?? t.match.one}
      heading={
        match.data && (
          <div className="mb-5">
            <MatchTitle live={match.data.live} />
          </div>
        )
      }
      back="/matches"
      actions={match.data && <Manage view={match.data} />}
      wide
    >
      <Loaded from={match}>{(view) => <Shown view={view} connected={connected} />}</Loaded>
    </Page>
  );
}

function Shown({ view, connected }: { view: View; connected: boolean }) {
  const { side } = usePlace();
  const cricket = view.live.sport === "cricket";
  const planned = cricket && side !== "player" && Boolean(view.academy_id);
  const [tab, setTab] = useState<Tab>(useAsk("tab") === "plan" && planned ? "plan" : "score");
  const online = useOnline();
  const { live, rights } = view;
  const canScore = (rights.score || rights.manage) && !isOver(live.status);
  const people = new Map(view.players.map((p) => [p.id, p.person_id]));
  return (
    <>
      <ScoreTop live={live} />
      {live.status === "live" && (!connected || !online) && (
        <Badge tone="warn" icon="WifiOff">
          {t.match.reconnecting}
        </Badge>
      )}
      {canScore && live.status === "draft" && rights.manage && (
        <Banner
          tone="info"
          icon="Users"
          action={
            <LinkButton to={`/matches/${live.id}/edit`} size="sm">
              {t.match.setLineups}
            </LinkButton>
          }
        >
          {t.match.lineupLater}
        </Banner>
      )}
      {canScore && live.status !== "draft" && (
        <LinkButton to={`/matches/${live.id}/score`} kind="primary" size="lg" icon="Pencil" full>
          {live.seq > 0 ? t.match.keepScoring : t.match.startScoring}
        </LinkButton>
      )}
      {view.scorer_name && !isOver(live.status) && (
        <p className="text-muted m-0">{t.match.scoredBy(view.scorer_name)}</p>
      )}
      {rights.manage && live.status === "finished" && <Confirming view={view} />}
      {view.reviews > 0 && <Reviews view={view} />}
      {cricket && live.status === "live" && (
        <Suspense>
          <LatestCall path={`/matches/${live.id}`} live={live} />
        </Suspense>
      )}
      <Tabs
        label={t.match.parts}
        value={tab}
        onChange={setTab}
        options={[
          { value: "score", label: t.match.scoreTab },
          ...(cricket ? [{ value: "commentary" as const, label: t.match.commentaryTab }] : []),
          ...(cricket ? [{ value: "story" as const, label: t.analysis.story }] : []),
          ...(planned ? [{ value: "plan" as const, label: t.analysis.plan }] : []),
          { value: "lineups", label: t.match.lineups },
          ...(cricket ? [] : [{ value: "history" as const, label: t.match.historyTab }]),
        ]}
      />
      {tab === "score" && <LiveBoard live={live} />}
      <Suspense fallback={<Skeleton />}>
        {tab === "story" && (
          <StoryView
            path={`/matches/${live.id}`}
            live={live}
            face={(player) => people.get(player) || player}
          />
        )}
        {tab === "commentary" && (
          <>
            <Commentary path={`/matches/${live.id}`} live={live} />
            <Entries match={live.id} seq={live.seq} />
          </>
        )}
        {tab === "plan" && <PlanView match={live.id} />}
      </Suspense>
      {tab === "lineups" && (
        <Lineups
          lineups={view.setup.lineups}
          lead={(id) => <Avatar id={people.get(id) || id} size="sm" />}
          end={(player) =>
            rights.manage &&
            view.academy_id &&
            !people.get(player.id) && <LinkGuest match={live.id} player={player.id} />
          }
        />
      )}
      {tab === "history" && <History match={live.id} seq={live.seq} />}
    </>
  );
}

function useStatus(view: View, done?: () => void) {
  const path = `/matches/${view.live.id}`;
  return useSave(
    (input: { status: string; winner?: string; reason?: string }) =>
      send("POST", `${path}/status`, { winner: "", reason: "", ...input }),
    { refresh: ["/matches", `/academies/${view.academy_id}/matches`], after: done },
  );
}

function Confirming({ view }: { view: View }) {
  const change = useStatus(view);
  return (
    <Card>
      <b>{t.match.checkResult}</b>
      <p className="text-muted mt-1 mb-3">{t.match.checkResultHelp}</p>
      <div className="hz-actions">
        <Button
          kind="primary"
          icon="Check"
          busy={change.isPending}
          onClick={() => change.mutate({ status: "confirmed" })}
        >
          {t.match.confirm}
        </Button>
        <LinkButton to={`/matches/${view.live.id}/score`} icon="Pencil">
          {t.match.correct}
        </LinkButton>
      </div>
    </Card>
  );
}

function Manage({ view }: { view: View }) {
  const [asking, setAsking] = useState<Asking>();
  const { live, rights } = view;
  const close = () => setAsking(undefined);
  const change = useStatus(view, close);
  const path = `/matches/${live.id}`;
  const share = useSave((on: boolean) => send("PUT", `${path}/sharing`, { public: on }), {
    refresh: [path],
  });
  const setKind = useSave((kind: string) => send("PUT", `${path}/kind`, { kind }), {
    refresh: [path],
    done: t.common.saved,
    after: close,
  });
  if (!rights.manage && !rights.score) return null;
  const before = live.status === "draft" || live.status === "ready";
  const playing = live.status === "live" || live.status === "paused";
  const actions: Action[] = [];
  const add = (on: boolean, action: Action) => on && actions.push(action);
  add(playing, {
    label: live.status === "paused" ? t.match.resume : t.match.pause,
    icon: live.status === "paused" ? "Play" : "Pause",
    onPick: () => change.mutate({ status: live.status === "paused" ? "live" : "paused" }),
  });
  if (rights.manage) {
    add(!isOver(live.status) && Boolean(view.academy_id) && !view.locked_to, {
      label: t.match.chooseScorer,
      icon: "Users",
      onPick: () => setAsking("scorer"),
    });
    add(live.kind !== "tournament", {
      label: t.match.changeKind,
      icon: "ArrowLeftRight",
      onPick: () => setAsking("kind"),
    });
    add(live.status === "confirmed", {
      label: t.match.reopen,
      icon: "RotateCcw",
      onPick: () => change.mutate({ status: "finished" }),
    });
    add(["abandoned", "walkover", "cancelled"].includes(live.status), {
      label: t.match.reopen,
      icon: "RotateCcw",
      onPick: () => change.mutate({ status: "live" }),
    });
    add(playing || live.status === "ready", {
      label: t.match.walkover,
      icon: "Flag",
      onPick: () => setAsking("walkover"),
    });
    add(playing, {
      label: t.match.abandon,
      icon: "CircleX",
      danger: true,
      onPick: () => setAsking("abandoned"),
    });
    add(before, {
      label: t.match.cancel,
      icon: "X",
      danger: true,
      onPick: () => setAsking("cancelled"),
    });
  }
  const link = `${location.origin}/m/${view.public_token}`;
  return (
    <>
      {rights.manage && before && (
        <LinkButton to={`${path}/edit`} size="sm" icon="Pencil">
          {t.common.edit}
        </LinkButton>
      )}
      {rights.manage && (
        <IconButton
          icon="Share2"
          label={t.common.share}
          onClick={async () => {
            if (!view.public) await share.mutateAsync(true);
            await shareLink(link, live.title);
          }}
        />
      )}
      {actions.length > 0 && <MenuButton label={t.match.manage} actions={actions} />}
      <Sheet title={t.match.chooseScorer} open={asking === "scorer"} onClose={close}>
        {asking === "scorer" && <ScorerPicker view={view} onDone={close} />}
      </Sheet>
      <Sheet title={t.match.changeKind} open={asking === "kind"} onClose={close}>
        <div className="hz-col gap-4">
          <p className="text-muted m-0">{t.match.changeKindHelp}</p>
          <Segmented
            label={t.match.kind}
            value={live.kind}
            onChange={(kind) => setKind.mutate(kind)}
            options={[
              { value: "official", label: t.match.kinds.official ?? "" },
              { value: "practice", label: t.match.kinds.practice ?? "" },
            ]}
          />
          <Switch
            label={t.match.publicPage}
            help={t.match.publicHelp}
            checked={view.public}
            onChange={(on) => share.mutate(on)}
          />
        </div>
      </Sheet>
      <Sheet title={t.match.whoWins} open={asking === "walkover"} onClose={close}>
        <div className="hz-col gap-3">
          <p className="text-muted m-0">{t.match.walkoverHelp}</p>
          {live.teams.map((team) => (
            <Button
              key={team.id}
              full
              size="lg"
              busy={change.isPending}
              onClick={() => change.mutate({ status: "walkover", winner: team.id })}
            >
              {team.name}
            </Button>
          ))}
        </div>
      </Sheet>
      <Confirm
        open={asking === "abandoned" || asking === "cancelled"}
        onClose={close}
        title={asking === "abandoned" ? t.match.abandonTitle : t.match.cancelTitle}
        yes={asking === "abandoned" ? t.match.abandon : t.match.cancel}
        danger
        busy={change.isPending}
        onYes={() => asking && change.mutate({ status: asking })}
      >
        {asking === "abandoned" ? t.match.abandonHelp : t.match.cancelHelp}
      </Confirm>
    </>
  );
}

function PersonPicker({
  rows,
  onPick,
}: {
  rows?: { id: string; name: string }[];
  onPick: (id: string) => void;
}) {
  const [find, setFind] = useState("");
  const found = (rows ?? []).filter((p) => p.name.toLowerCase().includes(find.toLowerCase()));
  return (
    <div className="hz-col gap-4">
      <TextField label={t.squad.find} type="search" icon="Search" value={find} onChange={setFind} />
      <List>
        {found.map((p) => (
          <Row
            key={p.id}
            lead={<Avatar id={p.id} size="sm" />}
            title={p.name}
            onPick={() => onPick(p.id)}
          />
        ))}
      </List>
    </div>
  );
}

function ScorerPicker({ view, onDone }: { view: View; onDone: () => void }) {
  const { side } = usePlace();
  const academy = `/academies/${view.academy_id}`;
  const coaches = useQuery({
    ...read<CoachView[]>(`${academy}/coaches`),
    enabled: side === "head",
  });
  const people = useQuery(read<StudentRow[]>(`${academy}/people`));
  const assign = useSave(
    (person_id: string) => lock(view.live.id, { action: "assign", person_id }),
    { refresh: [`/matches/${view.live.id}`], done: t.common.saved, after: onDone },
  );
  return (
    <PersonPicker
      rows={[...(coaches.data ?? []), ...(people.data ?? [])]}
      onPick={(id) => assign.mutate(id)}
    />
  );
}

function LinkGuest({ match, player }: { match: string; player: string }) {
  const { academy } = usePlace();
  const [open, setOpen] = useState(false);
  const people = useQuery({
    ...read<StudentRow[]>(`/academies/${academy?.id}/people`),
    enabled: open,
  });
  const link = useSave(
    (person_id: string) => send("PUT", `/matches/${match}/players/${player}/person`, { person_id }),
    { refresh: [`/matches/${match}`], done: t.common.saved, after: () => setOpen(false) },
  );
  return (
    <>
      <Button size="sm" onClick={() => setOpen(true)}>
        {t.match.linkGuest}
      </Button>
      <Sheet title={t.match.linkGuestTitle} open={open} onClose={() => setOpen(false)}>
        {open && <PersonPicker rows={people.data} onPick={(id) => link.mutate(id)} />}
      </Sheet>
    </>
  );
}

function Entries({ match, seq }: { match: string; seq: number }) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button full kind="quiet" icon="History" onClick={() => setOpen(true)}>
        {t.match.allEntries}
      </Button>
      <Sheet title={t.match.allEntries} open={open} onClose={() => setOpen(false)}>
        {open && <History match={match} seq={seq} />}
      </Sheet>
    </>
  );
}

function History({ match, seq }: { match: string; seq: number }) {
  const path = `/matches/${match}/history`;
  const history = useQuery({
    ...read<HistoryRow[]>(path),
    queryKey: [...keyOf(path), String(seq)],
    placeholderData: (old) => old,
  });
  return (
    <Loaded from={history}>
      {(rows) =>
        rows.length === 0 ? (
          <Empty icon="History" title={t.scoring.nothing} />
        ) : (
          <List>
            {rows.toReversed().map((row) => (
              <Row
                key={row.event.id}
                lead={<span className="hz-mono text-muted">{clock(row.event.occurred_at)}</span>}
                title={
                  <span className={row.voided ? "line-through text-muted" : ""}>{row.text}</span>
                }
                sub={[row.by, row.amended && t.scoring.wasCorrected].filter(Boolean).join(", ")}
              />
            ))}
          </List>
        )
      }
    </Loaded>
  );
}

function useWords(view: View, rows: ListMatchReviewsRow[] | undefined) {
  return useQuery({
    queryKey: ["words", view.live.id, view.live.seq, rows?.map((r) => r.id)],
    enabled: Boolean(rows),
    queryFn: async () => {
      const history = await send<HistoryRow[]>("GET", `/matches/${view.live.id}/history`);
      const match = await LocalMatch.open(
        view.setup,
        history.map((row) => row.event),
      );
      const checks = match.check((rows ?? []).map((row) => row.event as Event));
      match.close();
      return checks;
    },
    meta: { keep: false },
  });
}

function Reviews({ view }: { view: View }) {
  const path = `/matches/${view.live.id}/reviews`;
  const reviews = useQuery(read<ListMatchReviewsRow[]>(path));
  const words = useWords(view, reviews.data);
  const decide = useSave(
    ({ id, how }: { id: string; how: "add" | "dismiss" }) => send("POST", `${path}/${id}/${how}`),
    { refresh: [`/matches/${view.live.id}`] },
  );
  return (
    <Section title={t.match.toReview(view.reviews)}>
      <p className="text-muted m-0">{t.match.reviewHelp}</p>
      <Loaded from={reviews}>
        {(rows) => (
          <List>
            {rows
              .filter((row) => !row.resolution)
              .map((row) => {
                const at = rows.indexOf(row);
                const event = row.event as Event;
                const problem = words.data?.[at]?.problem;
                return (
                  <div key={row.id} className="hz-li flex-col items-stretch py-4">
                    <div>
                      <span className="t block wrap-anywhere">
                        {words.data?.[at]?.text ?? event.type}
                      </span>
                      <span className="s block">
                        {`${row.sent_by_name}, ${dateAndTime(event.occurred_at)}`}
                      </span>
                      {problem && <span className="s block text-live">{problem}</span>}
                    </div>
                    <div className="hz-actions">
                      <Button
                        kind="primary"
                        disabled={decide.isPending || Boolean(problem)}
                        onClick={() => decide.mutate({ id: row.id, how: "add" })}
                      >
                        {t.common.add}
                      </Button>
                      <Button
                        disabled={decide.isPending}
                        onClick={() => decide.mutate({ id: row.id, how: "dismiss" })}
                      >
                        {t.match.dismiss}
                      </Button>
                    </div>
                  </div>
                );
              })}
          </List>
        )}
      </Loaded>
    </Section>
  );
}
