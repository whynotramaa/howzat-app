import { useState } from "react";
import type { VolleyballSet, VolleyballState, VolleyballTouch } from "../../data/gen/engine";
import { t } from "../../strings.en";
import { Button, Segmented } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { buzz } from "../../ui/motion";
import type { Desk, PanelProps, Side } from "./desk";
import { type Corners, everyone, FieldBody, FieldHead, other, SwapPanel, Tray } from "./field";
import { EachSide, Panel, PlayerKeys, SideKeys, sideStyle } from "./parts";

type VolleyballDesk = Desk<VolleyballState>;
type Props = PanelProps<VolleyballState>;
type How = "kill" | "block";

type Open =
  | { panel: "how"; how: How; side: Side }
  | { panel: "error"; side: Side }
  | { panel: "touch"; kind: "attempt" | "dig" }
  | { panel: "swap" | "libero"; side: Side }
  | { panel: "subside" | "liberoside" | "timeout" };

const setOf = (desk: VolleyballDesk) => desk.state.sets.at(-1);

function onCourt(desk: VolleyballDesk, side: Side): string[] {
  if (desk.fixing) return everyone(side);
  return setOf(desk)?.court[desk.sides.indexOf(side)] ?? [];
}

const benchOf = (desk: VolleyballDesk, side: Side) =>
  everyone(side).filter((id) => !onCourt(desk, side).includes(id));

function SetPanel({ desk }: { desk: VolleyballDesk }) {
  const last = setOf(desk);
  const starting = (side: Side) => side.players.filter((p) => p.starting).map((p) => p.id);
  const [serving, setServing] = useState(
    () => desk.sides[last ? 1 - (last.serving === 0 ? 0 : 1) : 0]?.id ?? "",
  );
  const [orders, setOrders] = useState<Record<string, string[]>>(() =>
    Object.fromEntries(desk.sides.map((side) => [side.id, starting(side)])),
  );
  const [editing, setEditing] = useState<Side>();
  if (editing) {
    const order = orders[editing.id] ?? [];
    const full = Math.min(desk.state.rules.on_court, starting(editing).length);
    return (
      <Panel title={t.scoring.servingOrder} sub={t.scoring.servingOrderHelp(full)}>
        <PlayerKeys
          desk={desk}
          label={t.scoring.servingOrder}
          players={editing.players.filter((p) => !p.libero).map((p) => p.id)}
          chosen={order}
          barred={(id) => !order.includes(id) && order.length >= full}
          onPick={(id) =>
            setOrders({
              ...orders,
              [editing.id]: order.includes(id) ? order.filter((x) => x !== id) : [...order, id],
            })
          }
        />
        <Button
          kind="primary"
          full
          disabled={order.length < full}
          onClick={() => setEditing(undefined)}
        >
          {t.common.done}
        </Button>
      </Panel>
    );
  }
  const number = desk.state.sets.length + 1;
  return (
    <Panel title={t.scoring.start(t.scoring.set(number))} sub={t.scoring.whoServes}>
      <Segmented
        label={t.scoring.whoServes}
        value={serving}
        onChange={setServing}
        options={desk.sides.map((side) => ({ value: side.id, label: side.name }))}
      />
      <EachSide desk={desk}>
        {(side) => (
          <>
            <ol className="hz-order">
              {(orders[side.id] ?? []).map((id) => (
                <li key={id}>
                  <span className="block hz-trunc">{desk.short(id)}</span>
                </li>
              ))}
            </ol>
            <Button size="sm" onClick={() => setEditing(side)}>
              {t.scoring.changeOrder}
            </Button>
          </>
        )}
      </EachSide>
      <Button
        kind="primary"
        size="lg"
        full
        icon="Whistle"
        onClick={() => void desk.enter("volleyball.set_start", { serving, order: orders })}
      >
        {t.scoring.startNow}
      </Button>
    </Panel>
  );
}

function ErrorPanel({
  desk,
  close,
  side,
  rally,
}: Props & { side: Side; rally: (payload: object) => Promise<boolean> }) {
  const set = setOf(desk);
  const at = desk.sides.indexOf(side);
  const server = set?.serving === at ? set.court[at]?.[0] : undefined;
  const lose = async (error?: VolleyballTouch) => {
    if (await rally({ winner: other(desk, side).id, how: "opponent_error", error })) close();
  };
  return (
    <Panel
      title={t.scoring.whoseError}
      sub={`${side.name}. ${t.scoring.pointTo(other(desk, side).name)}`}
      onClose={close}
      skip={t.scoring.notSure}
      onSkip={() => void lose()}
    >
      {server && !desk.fixing && (
        <Button size="lg" full onClick={() => void lose({ player: server, kind: "serve" })}>
          {t.scoring.serveError(desk.short(server))}
        </Button>
      )}
      {server && !desk.fixing && <b>{t.scoring.attackError}</b>}
      <PlayerKeys
        desk={desk}
        label={t.scoring.whoseError}
        players={onCourt(desk, side)}
        onPick={(player) => void lose({ player, kind: "attack" })}
      />
    </Panel>
  );
}

function LiberoPanel({ desk, close, side }: Props & { side: Side }) {
  const at = desk.sides.indexOf(side);
  const set = setOf(desk);
  const type = "volleyball.libero_swap";
  const on = set?.libero[at];
  const liberos = on ? [on] : side.players.filter((p) => p.libero).map((p) => p.id);
  const [libero, setLibero] = useState(liberos.length === 1 ? liberos[0] : "");
  const players = on ? [set?.replaced[at] ?? ""] : onCourt(desk, side);
  const payloads = players.map((player) => ({ team: side.id, libero, player }));
  const wrong = libero ? desk.problems(type, payloads) : [];
  if (!libero)
    return (
      <Panel title={t.scoring.whichLibero} sub={side.name} onClose={close}>
        <PlayerKeys
          desk={desk}
          label={t.scoring.whichLibero}
          players={liberos}
          onPick={setLibero}
        />
      </Panel>
    );
  return (
    <Panel
      title={on ? t.scoring.liberoOff(desk.short(on)) : t.scoring.liberoFor(desk.short(libero))}
      sub={side.name}
      onClose={close}
    >
      <PlayerKeys
        desk={desk}
        label={t.scoring.libero}
        players={players.filter((_, i) => !wrong[i])}
        onPick={async (player) => {
          if (await desk.enter(type, { team: side.id, libero, player })) close();
        }}
      />
    </Panel>
  );
}

function Serving({ desk, set, at }: { desk: VolleyballDesk; set?: VolleyballSet; at: number }) {
  const server = set?.serving === at ? set.court[at]?.[0] : undefined;
  return (
    <span className="hz-col items-center gap-1 min-w-0">
      {t.scoring.sets(desk.state.sets_won[at] ?? 0)}
      {server && (
        <span className="hz-badge info max-w-full">
          <Icon name="Volleyball" />
          <span className="hz-trunc">{t.scoring.serving(desk.short(server))}</span>
        </span>
      )}
    </span>
  );
}

export function VolleyballPad({
  desk,
  onUndo,
  ...corners
}: { desk: VolleyballDesk; onUndo: () => void } & Corners) {
  const [open, setOpen] = useState<Open>();
  const [touches, setTouches] = useState<VolleyballTouch[]>([]);
  const close = () => setOpen(undefined);
  const { board } = desk.snapshot;
  const set = setOf(desk);
  const next = desk.fixing ? "rally" : board.next;
  const props = { desk, close };
  const rally = async (payload: object) => {
    const extra = touches.length > 0 ? { touches } : {};
    const id = await desk.enter("volleyball.rally", { ...payload, ...extra });
    if (id) setTouches([]);
    return Boolean(id);
  };
  const ace = (side: Side) => {
    const at = desk.sides.indexOf(side);
    void rally({ winner: side.id, how: "ace", player: set?.court[at]?.[0] });
  };
  const hasLibero = desk.sides.some((side) => side.players.some((p) => p.libero));
  return (
    <div className="hz-fpad">
      <FieldHead
        desk={desk}
        {...corners}
        under={(at) => <Serving desk={desk} set={set} at={at} />}
      />
      <FieldBody desk={desk} onUndo={onUndo}>
        {!open && next === "set_start" && <SetPanel key={desk.state.sets.length} desk={desk} />}
        {!open && next === "rally" && (
          <>
            <div className="g2">
              {desk.sides.map((side, at) => (
                <div key={side.id} className="col">
                  <button
                    type="button"
                    className="hz-key goal"
                    style={sideStyle(desk.sides, at)}
                    aria-label={t.scoring.pointFor(side.name)}
                    onClick={() => {
                      buzz(10);
                      void rally({ winner: side.id });
                    }}
                  >
                    <span className="hz-row gap-2">
                      <Icon name="Plus" size={24} />
                      {t.scoring.point}
                    </span>
                    <small className="hz-trunc">{side.name}</small>
                  </button>
                  <button
                    type="button"
                    className="hz-key x"
                    disabled={set?.serving !== at || Boolean(desk.fixing)}
                    onClick={() => ace(side)}
                  >
                    {t.scoring.ace}
                  </button>
                  {(["kill", "block"] as const).map((how) => (
                    <button
                      key={how}
                      type="button"
                      className="hz-key x"
                      onClick={() => setOpen({ panel: "how", how, side })}
                    >
                      {t.scoring.rallies[how]}
                    </button>
                  ))}
                  <button
                    type="button"
                    className="hz-key x"
                    onClick={() => setOpen({ panel: "error", side })}
                  >
                    {t.scoring.theirError}
                    <small>{t.scoring.pointTo(other(desk, side).name)}</small>
                  </button>
                </div>
              ))}
            </div>
            {touches.length > 0 && (
              <div className="hz-row flex-wrap gap-2">
                {touches.map((touch, i) => (
                  <button
                    key={`${touch.player}${touch.kind}${i}`}
                    type="button"
                    className="hz-chip"
                    aria-label={t.scoring.dropTouch}
                    onClick={() => setTouches(touches.filter((_, at) => at !== i))}
                  >
                    {`${t.scoring.touches[touch.kind]}, ${desk.short(touch.player)}`}
                    <Icon name="X" size={14} />
                  </button>
                ))}
              </div>
            )}
            <Tray
              keys={[
                {
                  icon: "Plus",
                  label: t.scoring.touches.dig ?? "",
                  run: () => setOpen({ panel: "touch", kind: "dig" }),
                },
                {
                  icon: "Plus",
                  label: t.scoring.touches.attempt ?? "",
                  run: () => setOpen({ panel: "touch", kind: "attempt" }),
                },
                {
                  icon: "ArrowLeftRight",
                  label: t.scoring.sub,
                  run: () => setOpen({ panel: "subside" }),
                  off: Boolean(desk.fixing),
                },
                {
                  icon: "Clock",
                  label: t.scoring.timeout,
                  run: () => setOpen({ panel: "timeout" }),
                },
                ...(hasLibero
                  ? [
                      {
                        icon: "Jersey" as const,
                        label: t.scoring.libero,
                        run: () => setOpen({ panel: "liberoside" }),
                        off: Boolean(desk.fixing),
                      },
                    ]
                  : []),
              ]}
            />
          </>
        )}
        {open?.panel === "how" && (
          <Panel
            title={t.scoring.whoDid[open.how]}
            sub={open.side.name}
            onClose={close}
            skip={t.scoring.notSure}
            onSkip={async () => {
              if (await rally({ winner: open.side.id, how: open.how })) close();
            }}
          >
            <PlayerKeys
              desk={desk}
              label={t.scoring.whoDid[open.how]}
              players={onCourt(desk, open.side)}
              onPick={async (player) => {
                if (await rally({ winner: open.side.id, how: open.how, player })) close();
              }}
            />
          </Panel>
        )}
        {open?.panel === "error" && <ErrorPanel {...props} side={open.side} rally={rally} />}
        {open?.panel === "touch" && (
          <Panel
            title={t.scoring.whoTouched[open.kind] ?? ""}
            sub={t.scoring.touchHelp}
            onClose={close}
          >
            {desk.sides.map((side) => (
              <div key={side.id} className="hz-col gap-2">
                <b className="hz-trunc">{side.name}</b>
                <PlayerKeys
                  desk={desk}
                  label={side.name}
                  players={onCourt(desk, side)}
                  onPick={(player) => {
                    buzz(6);
                    setTouches([...touches, { player, kind: open.kind }]);
                    close();
                  }}
                />
              </div>
            ))}
          </Panel>
        )}
        {(open?.panel === "subside" ||
          open?.panel === "liberoside" ||
          open?.panel === "timeout") && (
          <Panel
            title={open.panel === "timeout" ? t.scoring.whoseTimeout : t.scoring.whichSide}
            onClose={close}
          >
            <SideKeys
              desk={desk}
              barred={(side) => open.panel === "liberoside" && !side.players.some((p) => p.libero)}
              onPick={async (side) => {
                if (open.panel === "subside") return setOpen({ panel: "swap", side });
                if (open.panel === "liberoside") return setOpen({ panel: "libero", side });
                if (await desk.enter("volleyball.timeout", { team: side.id })) close();
              }}
            >
              {(at) => {
                if (open.panel === "timeout") return t.scoring.timeouts(set?.timeouts[at] ?? 0);
                if (open.panel === "liberoside")
                  return set?.libero[at] ? t.scoring.liberoOn : t.scoring.liberoWaits;
                return t.scoring.subsLeft(desk.state.rules.max_subs - (set?.subs[at] ?? 0));
              }}
            </SideKeys>
          </Panel>
        )}
        {open?.panel === "swap" && (
          <SwapPanel
            {...props}
            side={open.side}
            playing={onCourt(desk, open.side)}
            bench={benchOf(desk, open.side)}
          />
        )}
        {open?.panel === "libero" && <LiberoPanel {...props} side={open.side} />}
      </FieldBody>
    </div>
  );
}
