import { useMutation, useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { type ReactNode, useMemo, useState } from "react";
import { useParam } from "../../app/params";
import { ApiError, request, Unreachable } from "../../data/client";
import { db } from "../../data/db";
import { RuleBroken } from "../../data/engine";
import { type Draft, type Playing, useGame } from "../../data/game";
import type {
  BasketballState,
  CricketState,
  Event,
  FootballState,
  HistoryItem,
  VolleyballState,
} from "../../data/gen/engine";
import type { View } from "../../data/gen/matches";
import { explain } from "../../data/problems";
import { refresh, useSave } from "../../data/queries";
import { useAwake } from "../../lib/awake";
import { clock } from "../../lib/format";
import { t } from "../../strings.en";
import { Button, IconButton, LinkButton } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Banner, Empty, List, Page, Row, Skeleton } from "../../ui/layout";
import { buzz } from "../../ui/motion";
import { Sheet } from "../../ui/overlay";
import { QR } from "../../ui/qr";
import { toast } from "../../ui/toast";
import { crestOf, isOver } from "../matches/bits";
import { SyncBadge } from "../settings/sync";
import { BasketballPad } from "./basketball-pad";
import { CricketHead, CricketPad } from "./cricket-pad";
import { type Desk, type Side, shortNames } from "./desk";
import { FootballPad } from "./football-pad";
import { lock } from "./lock";
import { Leave } from "./parts";
import { VolleyballPad } from "./volleyball-pad";

async function hold(match: string): Promise<"held" | "elsewhere"> {
  try {
    const view = await request<View>(`/matches/${match}`);
    if (isOver(view.live.status)) return "held";
    await lock(match, { action: "claim" });
    return "held";
  } catch (error) {
    if (error instanceof Unreachable && (await db.games.get(match))) return "held";
    if (error instanceof ApiError && error.code === "locked") return "elsewhere";
    throw error;
  }
}

export function Score() {
  const match = useParam("match");
  const back = `/matches/${match}`;
  const holding = useQuery({
    queryKey: ["lock", match],
    queryFn: () => hold(match),
    networkMode: "always",
    gcTime: 0,
    staleTime: Number.POSITIVE_INFINITY,
    meta: { keep: false },
  });
  if (holding.error)
    return (
      <Page title={t.scoring.title} back={back} heading={null}>
        <Empty
          icon="CircleAlert"
          title={t.scoring.cantOpen}
          action={<Button onClick={() => void holding.refetch()}>{t.common.tryAgain}</Button>}
        >
          {explain(holding.error)}
        </Empty>
      </Page>
    );
  if (!holding.data) return <Opening />;
  if (holding.data === "elsewhere")
    return <Elsewhere match={match} onTaken={() => void holding.refetch()} />;
  return <Table key={holding.dataUpdatedAt} match={match} onLost={() => void holding.refetch()} />;
}

const Opening = () => (
  <Page title={t.scoring.title} heading={null}>
    <Skeleton />
  </Page>
);

function Elsewhere({ match, onTaken }: { match: string; onTaken: () => void }) {
  const view = useQuery({
    queryKey: ["match", match, "holder"],
    queryFn: () => request<View>(`/matches/${match}`),
  });
  const take = useSave(() => lock(match, { action: "takeover" }), { after: onTaken });
  const canTake = view.data?.rights.manage;
  return (
    <Page title={t.scoring.elsewhere} back={`/matches/${match}`}>
      <p className="text-muted m-0">
        {t.scoring.elsewhereHelp(view.data?.scorer_name || t.scoring.someone)}
      </p>
      {canTake && (
        <>
          <Banner tone="warn" icon="TriangleAlert">
            {t.scoring.takeoverHelp}
          </Banner>
          <Button kind="danger" full busy={take.isPending} onClick={() => take.mutate()}>
            {t.scoring.takeover}
          </Button>
        </>
      )}
      <Button full onClick={onTaken}>
        {t.common.tryAgain}
      </Button>
    </Page>
  );
}

function Table({ match, onLost }: { match: string; onLost: () => void }) {
  const { playing, error, reload, lost } = useGame(match);
  useAwake();
  if (lost)
    return (
      <Page title={t.scoring.lost} back={`/matches/${match}`}>
        <p className="text-muted m-0">{t.scoring.lostHelp}</p>
        <Button full onClick={onLost}>
          {t.common.tryAgain}
        </Button>
      </Page>
    );
  if (error)
    return (
      <Page title={t.scoring.title} back={`/matches/${match}`} heading={null}>
        <Empty
          icon="CircleAlert"
          title={t.scoring.cantOpen}
          action={<Button onClick={reload}>{t.common.tryAgain}</Button>}
        >
          {explain(error)}
        </Empty>
      </Page>
    );
  if (!playing) return <Opening />;
  const { rights, live } = playing.view;
  const closed = live.status === "draft" || (isOver(live.status) && live.status !== "finished");
  if (closed || !(rights.score || rights.manage))
    return (
      <Page title={t.scoring.title} back={`/matches/${match}`} heading={null}>
        <Empty icon="Whistle" title={closed ? t.scoring.notOpen : t.states.denied}>
          {live.status === "draft" ? t.scoring.needsLineups : t.match.status[live.status]}
        </Empty>
      </Page>
    );
  return <Board match={match} playing={playing} />;
}

const fixable = new Set([
  "cricket.toss",
  "cricket.innings_start",
  "cricket.super_over_start",
  "cricket.ball",
  "cricket.batter_in",
  "cricket.bowler_change",
  "cricket.retire",
  "cricket.penalty_runs",
  "cricket.revised_target",
  "football.goal",
  "football.shot",
  "football.foul",
  "football.offside",
  "football.corner",
  "football.card",
  "football.penalty_kick",
  "basketball.shot",
  "basketball.free_throw",
  "basketball.rebound",
  "basketball.steal",
  "basketball.block",
  "basketball.turnover",
  "basketball.foul",
  "volleyball.rally",
]);

function castOf(view: View) {
  const { lineups } = view.setup;
  return {
    people: new Map(view.players.map((p) => [p.id, p.person_id])),
    names: shortNames(lineups.flatMap((team) => team.players)),
    sides: lineups.map((team, at) => ({
      ...team,
      crest: crestOf(view.live.teams[at]?.crest),
    })) as unknown as [Side, Side],
  };
}

function useDesk(playing: Playing, fixing: HistoryItem | undefined, onFixed: () => void) {
  const { view, snapshot } = playing;
  const { sides, people, names } = useMemo(() => castOf(view), [view]);
  const attempt = async (run: () => Promise<string>) => {
    try {
      const id = await run();
      buzz(8);
      return id;
    } catch (problem) {
      const broken =
        problem instanceof RuleBroken &&
        playing.history().find((item) => item.event.id === problem.event);
      toast({
        title: broken ? t.scoring.breaks(broken.text, problem.message) : explain(problem),
        tone: "live",
      });
      return undefined;
    }
  };
  const desk: Omit<Desk<unknown>, "state"> = {
    sport: view.live.sport,
    snapshot,
    sides,
    face: (id) => people.get(id) || id,
    short: (id) => names.get(id) ?? "",
    enter: async (type, payload, at) => {
      const draft: Draft = { type, payload, at };
      if (!fixing) return attempt(() => playing.record(draft));
      const id = await attempt(() => playing.amend(fixing.event.id, draft));
      if (id) {
        toast({ title: t.scoring.corrected });
        onFixed();
      }
      return id;
    },
    problems: (type, payloads) =>
      fixing || payloads.length === 0
        ? payloads.map(() => "")
        : playing.check(payloads.map((payload) => ({ type, payload }))).map((c) => c.problem),
    amend: (target, type, payload) => attempt(() => playing.amend(target, { type, payload })),
    lastOf: (type) => {
      const last = playing.history().findLast((x) => x.event.type === type && !x.voided);
      return last && { id: last.event.id, payload: currentPayload(playing.history(), last.event) };
    },
    stopFixing: onFixed,
    fixing: fixing && {
      ...fixing.event,
      payload: currentPayload(playing.history(), fixing.event),
    },
  };
  return { desk, undo: () => void attempt(playing.undo) };
}

function currentPayload(history: HistoryItem[], event: Event): unknown {
  const fix = history.findLast(
    (item) =>
      item.event.type === "core.amend" &&
      !item.voided &&
      (item.event.payload as { target: string }).target === event.id,
  );
  return fix ? (fix.event.payload as { payload: unknown }).payload : event.payload;
}

type Shown = "more" | "history" | "handover";

function Board({ match, playing }: { match: string; playing: Playing }) {
  const [shown, setShown] = useState<Shown>();
  const [fixing, setFixing] = useState<HistoryItem>();
  const { desk, undo } = useDesk(playing, fixing, () => setFixing(undefined));
  const { board, result } = playing.snapshot;
  const close = () => setShown(undefined);
  const leave = <Leave match={match} />;
  const corner = (
    <span className="hz-row gap-2 shrink-0">
      <SyncBadge />
      <IconButton icon="Menu" label={t.scoring.more} onClick={() => setShown("more")} />
    </span>
  );
  const tools = (
    <List>
      <Row
        lead={<Icon name="History" />}
        title={t.scoring.history}
        sub={t.scoring.historyHelp}
        onPick={() => setShown("history")}
      />
      {!isOver(playing.view.live.status) && (
        <Row
          lead={<Icon name="Qr" />}
          title={t.scoring.handover}
          sub={t.scoring.handoverHelp}
          onPick={() => setShown("handover")}
        />
      )}
      <Row lead={<Icon name="Eye" />} title={t.scoring.scorecard} to={`/matches/${match}`} />
    </List>
  );
  const notice = (
    <>
      {fixing && (
        <div className="px-4 pt-3">
          <Banner
            tone="warn"
            icon="Pencil"
            action={
              <Button size="sm" onClick={() => setFixing(undefined)}>
                {t.common.cancel}
              </Button>
            }
          >
            {t.scoring.fixing(fixing.text)}
          </Banner>
        </div>
      )}
      {!fixing && board.next === "" && (
        <div className="px-4 pt-3">
          <Finished match={match} summary={result.summary} />
        </div>
      )}
    </>
  );
  const pad = { leave, corner, onUndo: undo };
  const { state } = playing.snapshot;
  return (
    <main className="hz-desk">
      <h1 className="sr-only">{t.scoring.title}</h1>
      {desk.sport === "cricket" && (
        <>
          <CricketHead
            desk={{ ...desk, state: state as CricketState }}
            leave={leave}
            corner={corner}
          />
          {notice}
          <CricketPad
            key={fixing?.event.id}
            desk={{ ...desk, state: state as CricketState }}
            onUndo={undo}
            more={shown === "more"}
            onMore={(open) => setShown(open ? "more" : undefined)}
            matchTools={tools}
          />
        </>
      )}
      {desk.sport !== "cricket" && notice}
      {desk.sport === "football" && (
        <FootballPad
          key={fixing?.event.id}
          desk={{ ...desk, state: state as FootballState }}
          {...pad}
        />
      )}
      {desk.sport === "basketball" && (
        <BasketballPad
          key={fixing?.event.id}
          desk={{ ...desk, state: state as BasketballState }}
          {...pad}
        />
      )}
      {desk.sport === "volleyball" && (
        <VolleyballPad
          key={fixing?.event.id}
          desk={{ ...desk, state: state as VolleyballState }}
          {...pad}
        />
      )}
      {desk.sport !== "cricket" && (
        <Sheet title={t.scoring.more} open={shown === "more"} onClose={close}>
          {tools}
        </Sheet>
      )}
      <Sheet title={t.scoring.history} open={shown === "history"} onClose={close}>
        {shown === "history" && (
          <Entries
            items={playing.history()}
            canFix={playing.view.live.status !== "finished" || playing.view.rights.manage}
            onFix={(item) => {
              close();
              setFixing(item);
            }}
          />
        )}
      </Sheet>
      <Sheet title={t.scoring.handover} open={shown === "handover"} onClose={close}>
        {shown === "handover" && <Handover match={match} seq={playing.snapshot.seq} />}
      </Sheet>
    </main>
  );
}

function Finished({ match, summary }: { match: string; summary: string }) {
  return (
    <div className="hz-card raised hz-col gap-3 text-center">
      <span className="hz-h type-title">{summary || t.scoring.over}</span>
      <p className="text-muted m-0">{t.scoring.overHelp}</p>
      <LinkButton to={`/matches/${match}`} kind="primary" full>
        {t.scoring.seeResult}
      </LinkButton>
    </div>
  );
}

const shownAtOnce = 60;

function Entries({
  items,
  canFix,
  onFix,
}: {
  items: HistoryItem[];
  canFix: boolean;
  onFix: (item: HistoryItem) => void;
}) {
  const [count, setCount] = useState(shownAtOnce);
  const newest = items.toReversed();
  if (items.length === 0) return <Empty icon="History" title={t.scoring.nothing} />;
  return (
    <>
      {canFix && <p className="type-callout text-muted m-0">{t.scoring.historyTap}</p>}
      <List>
        {newest.slice(0, count).map((item) => (
          <Row
            key={item.event.id}
            lead={<span className="hz-mono text-muted">{clock(item.event.occurred_at)}</span>}
            title={
              <span className={item.voided ? "line-through text-muted" : ""}>{item.text}</span>
            }
            sub={item.amended ? t.scoring.wasCorrected : undefined}
            {...(canFix &&
              !item.voided &&
              fixable.has(item.event.type) && {
                onPick: () => onFix(item),
                end: <Icon name="Pencil" size={18} />,
              })}
          />
        ))}
      </List>
      {items.length > count && (
        <Button full onClick={() => setCount(count + shownAtOnce)}>
          {t.common.older}
        </Button>
      )}
    </>
  );
}

function Handover({ match, seq }: { match: string; seq: number }) {
  const offer = useQuery({
    queryKey: ["handover", match, seq],
    queryFn: () => lock(match, { action: "offer", seq }),
    gcTime: 0,
    retry: false,
    meta: { keep: false },
  });
  if (offer.error)
    return (
      <Panelled>
        <p className="text-live m-0">{explain(offer.error)}</p>
        <Button full onClick={() => void offer.refetch()}>
          {t.common.tryAgain}
        </Button>
      </Panelled>
    );
  if (!offer.data) return <Skeleton />;
  return (
    <Panelled>
      <QR
        text={`${location.origin}/matches/${match}/take/${offer.data.code}`}
        label={t.scoring.handover}
      />
      <p className="text-muted m-0 text-center">{t.scoring.handoverScan}</p>
    </Panelled>
  );
}

const Panelled = ({ children }: { children: ReactNode }) => (
  <div className="hz-col gap-4">{children}</div>
);

export function TakeScoring() {
  const match = useParam("match");
  const code = useParam("code");
  const navigate = useNavigate();
  const take = useMutation({
    mutationFn: () => lock(match, { action: "accept", code }),
    onSuccess: () => {
      void refresh(`/matches/${match}`);
      void navigate({ to: `/matches/${match}/score`, replace: true });
    },
  });
  return (
    <Page title={t.scoring.takeTitle} back={`/matches/${match}`}>
      <p className="text-muted m-0">{t.scoring.takeHelp}</p>
      {take.error && (
        <Banner tone="bad" icon="CircleAlert">
          {explain(take.error)}
        </Banner>
      )}
      <Button kind="primary" size="lg" full busy={take.isPending} onClick={() => take.mutate()}>
        {t.scoring.takeYes}
      </Button>
    </Page>
  );
}
