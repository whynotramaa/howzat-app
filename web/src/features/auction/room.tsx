import { useState } from "react";
import { useParam } from "../../app/params";
import { useAcademy } from "../../app/session";
import type { AuctionEvent, AuctionView } from "../../data/gen/tournaments";
import { keyOf, queryClient, refresh, send, useSave } from "../../data/queries";
import { useAwake } from "../../lib/awake";
import { grouped } from "../../lib/format";
import { newId } from "../../lib/id";
import { t } from "../../strings.en";
import { Avatar } from "../../ui/brand";
import { Button, Chips, HoldButton, LinkButton } from "../../ui/controls";
import type { IconName } from "../../ui/icon";
import { Badge, Banner, List, Loaded, Page, Row, Section } from "../../ui/layout";
import { type Action, Confirm, MenuButton } from "../../ui/overlay";
import { shareLink } from "../../ui/share";
import { faceSeed } from "../tournaments/cup";
import { LotBoard } from "./lot";
import { pursesOf, untouched, useAuction } from "./sale";

type Step = Pick<AuctionEvent, "type"> & Partial<AuctionEvent>;

function useAuctioneer(path: string, view: AuctionView) {
  return useSave(
    (step: Step) =>
      send<AuctionView>("POST", `${path}/events`, {
        id: newId(),
        seq: view.state.seq + 1,
        team: "",
        amount: 0,
        ...step,
      } satisfies AuctionEvent),
    {
      after: (next) => queryClient.setQueryData(keyOf(path), next),
    },
  );
}

function Floor({ view, path, connected }: { view: AuctionView; path: string; connected: boolean }) {
  const { state, settings } = view;
  const [raise, setRaise] = useState(String(settings.increments[0]));
  const act = useAuctioneer(path, view);
  const [finishing, setFinishing] = useState(false);
  const live = view.status === "live" && connected;
  const busy = act.isPending || !connected;
  const run = (type: string) => () => act.mutate({ type }, { onError: () => void refresh(path) });
  const bid = !live || !state.player ? undefined : nextBid(view, Number(raise));
  const main = view.status === "paused" || live ? mainStep(view) : undefined;
  return (
    <LotBoard
      view={view}
      bid={bid}
      onBid={(team) => !act.isPending && act.mutate({ type: "bid", team: team.id, amount: bid })}
    >
      <div className="hz-col gap-3 mt-4">
        {live && state.player && (
          <div className="hz-row min-h-11">
            {state.leader ? (
              <Chips
                label={t.auction.steps}
                value={raise}
                onChange={setRaise}
                options={settings.increments.map((n) => ({
                  value: String(n),
                  label: t.auction.step(grouped(n)),
                }))}
              />
            ) : (
              <span className="text-muted">{t.auction.firstBid}</span>
            )}
          </div>
        )}
        {main && (
          <Button
            kind={main.quiet ? "plain" : "primary"}
            size="lg"
            full
            icon={main.icon}
            disabled={busy}
            onClick={run(main.type)}
          >
            {main.label}
          </Button>
        )}
        {live && !state.player && state.queue.length === 0 && (
          <>
            {state.passed.length > 0 && (
              <Button icon="Repeat" full disabled={busy} onClick={run("lot_reopened")}>
                {t.auction.bringBack(state.passed.length)}
              </Button>
            )}
            <HoldButton
              icon="Flag"
              busy={act.isPending}
              disabled={!connected}
              onHold={() => (state.short.length > 0 ? setFinishing(true) : run("finished")())}
            >
              {t.auction.holdFinish}
            </HoldButton>
          </>
        )}
        <div className="hz-row gap-2 hz-between">
          <Button
            kind="quiet"
            icon="RotateCcw"
            disabled={busy || !state.undo}
            onClick={run("voided")}
          >
            {state.undo ? t.auction.undo(t.auction.acts[state.undo] ?? "") : t.auction.nothingUndo}
          </Button>
          {live && (
            <Button kind="quiet" icon="Pause" disabled={busy} onClick={run("paused")}>
              {t.auction.pause}
            </Button>
          )}
        </div>
      </div>
      <Confirm
        title={t.auction.finish}
        open={finishing}
        yes={t.auction.finish}
        onClose={() => setFinishing(false)}
        onYes={() => {
          setFinishing(false);
          run("finished")();
        }}
      >
        {t.auction.short(
          state.short.map((id) => view.teams.find((team) => team.id === id)?.name ?? ""),
        )}
      </Confirm>
    </LotBoard>
  );
}

type Main = { type: string; label: string; icon: IconName; quiet?: boolean };

function mainStep({ status, state }: AuctionView): Main | undefined {
  if (status === "paused") return { type: "resumed", label: t.auction.resume, icon: "Play" };
  if (state.player)
    return state.leader
      ? { type: "sold", label: t.auction.sold, icon: "Gavel" }
      : { type: "unsold", label: t.auction.unsold, icon: "X", quiet: true };
  if (state.queue.length === 0) return undefined;
  return {
    type: "lot_opened",
    label: untouched(state) ? t.auction.first : t.auction.next,
    icon: "ArrowRight",
  };
}

const nextBid = ({ state, settings }: AuctionView, raise: number) =>
  state.leader ? state.price + raise : settings.base;

function Bought({ view }: { view: AuctionView }) {
  const teams = pursesOf(view).filter((team) => team.squad.length > 0);
  return (
    <div className="hz-squads">
      {teams.map((team) => (
        <Section key={team.id} title={team.name}>
          <p className="type-callout text-muted m-0">
            {t.auction.spent(
              team.squad.length,
              grouped(team.squad.reduce((total, { price }) => total + price, 0)),
            )}
          </p>
          <List>
            {team.squad.map(({ player, price }) => (
              <Row
                key={player?.id}
                lead={<Avatar id={player ? faceSeed(player) : ""} size="sm" />}
                title={player?.name}
                sub={t.roles[player?.role ?? ""]}
                end={<span className="hz-mono">{grouped(price)}</span>}
              />
            ))}
          </List>
        </Section>
      ))}
    </div>
  );
}

function Tools({ view, path }: { view: AuctionView; path: string }) {
  const [asking, setAsking] = useState(false);
  const take = useSave(() => send<AuctionView>("POST", `${path}/control`), {
    refresh: [path],
    after: () => setAsking(false),
  });
  const screen = `${location.origin}/a/${view.screen_token}`;
  const actions: Action[] = [
    {
      label: t.auction.openScreen,
      icon: "Tv",
      onPick: () => window.open(screen, "_blank", "noopener"),
    },
    {
      label: t.auction.shareScreen,
      icon: "Share2",
      onPick: () => void shareLink(screen, view.tournament),
    },
  ];
  if (!view.control && view.status !== "finished")
    actions.push({ label: t.auction.take, icon: "Gavel", onPick: () => setAsking(true) });
  return (
    <>
      <MenuButton label={t.auction.manage} actions={actions} />
      <Confirm
        title={t.auction.take}
        open={asking}
        yes={t.auction.take}
        busy={take.isPending}
        onClose={() => setAsking(false)}
        onYes={() => take.mutate()}
      >
        {t.auction.takeHelp}
      </Confirm>
    </>
  );
}

export function AuctionRoom() {
  const path = `${useAcademy().path}/auctions/${useParam("auction")}`;
  const { auction, connected } = useAuction(path);
  const view = auction.data;
  const back = view ? `/tournaments/${view.tournament_id}` : "/tournaments";
  useAwake();
  return (
    <Page
      title={view?.tournament ?? t.auction.title}
      sky="gold"
      back={back}
      wide
      actions={view?.manage && <Tools view={view} path={path} />}
    >
      <Loaded from={auction}>
        {(sale) => (
          <>
            {!connected && sale.status !== "finished" && (
              <Banner tone="warn" icon="WifiOff">
                {sale.control ? t.auction.dropped : t.match.reconnecting}
              </Banner>
            )}
            {sale.control && ["live", "paused"].includes(sale.status) ? (
              <Floor view={sale} path={path} connected={connected} />
            ) : (
              <LotBoard view={sale} />
            )}
            {sale.status === "finished" && (
              <>
                <Badge tone="good" icon="Check">
                  {t.auction.squadsMoved}
                </Badge>
                <LinkButton to={back} kind="primary" full>
                  {t.auction.toTournament}
                </LinkButton>
              </>
            )}
            <Bought view={sale} />
          </>
        )}
      </Loaded>
    </Page>
  );
}
