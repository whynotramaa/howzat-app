import { useEffect, useEffectEvent, useRef, useState } from "react";
import { t } from "../../strings.en";
import { Crest } from "../../ui/brand";
import { IconButton } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { buzz, clamp, confetti, onDrag, rubber, spring } from "../../ui/motion";
import type { Side } from "./desk";

const cheer = 420;

export function TossPicker({
  sides,
  onWon,
}: {
  sides: [Side, Side];
  onWon: (side: Side | undefined) => void;
}) {
  const box = useRef<HTMLDivElement>(null);
  const [won, setWon] = useState(0);
  const slide = useRef<(way: number, velocity?: number) => void>(() => undefined);
  const settle = useEffectEvent((way: number) => {
    setWon(way);
    onWon(way === 0 ? undefined : sides[way < 0 ? 0 : 1]);
  });
  useEffect(() => {
    const track = box.current;
    const coin = track?.querySelector<HTMLElement>(".coin");
    if (!track || !coin) return;
    let x = 0;
    let from = 0;
    let landed = 0;
    let moving: ReturnType<typeof spring> | undefined;
    let resting: ReturnType<typeof setTimeout> | undefined;
    const reach = () => track.clientWidth / 2 - 44;
    const paint = (next: number) => {
      x = next;
      coin.style.transform = `translateX(${next}px)`;
    };
    const land = (way: number) => {
      landed = way;
      settle(way);
      if (way === 0) return;
      buzz([8, 40, 16]);
      confetti(track);
      resting = setTimeout(() => {
        moving = spring(x, -reach(), paint, {});
      }, cheer);
    };
    slide.current = (way, velocity) => {
      moving?.();
      clearTimeout(resting);
      if (way === 0 && landed !== 0) land(0);
      moving = spring(x, way * reach(), paint, { velocity, done: () => land(way) });
    };
    const drop = onDrag(coin, {
      start: () => {
        if (landed !== 0) return false;
        moving?.();
        from = x;
        return true;
      },
      move: ({ dx }) => {
        const to = from + dx;
        const limit = reach();
        const over = to - clamp(to, -limit, limit);
        paint(clamp(to, -limit, limit) + rubber(over, 20));
      },
      end: ({ vx }) => {
        const aim = x + vx * 0.18;
        slide.current(Math.abs(aim) > reach() * 0.5 ? Math.sign(aim) : 0, vx);
      },
    });
    return () => {
      drop();
      moving?.();
      clearTimeout(resting);
    };
  }, []);
  const winner = won === 0 ? undefined : sides[won < 0 ? 0 : 1];
  const pick = (side: Side, way: number) => (
    <button
      type="button"
      className="pick"
      disabled={won !== 0}
      aria-label={t.scoring.tossWonBy(side.name)}
      onClick={() => slide.current(way)}
    >
      <Crest name={side.name} crest={side.crest} />
      <span className="hz-trunc">{side.name}</span>
    </button>
  );
  return (
    <div ref={box} className={`hz-toss${won ? " won" : ""}`}>
      {pick(sides[0], -1)}
      <span className="arr">
        <Icon name="ChevronLeft" />
        <Icon name="ChevronLeft" />
      </span>
      <span className="arr">
        <Icon name="ChevronRight" />
        <Icon name="ChevronRight" />
      </span>
      {pick(sides[1], 1)}
      <span className="coin">
        {winner ? (
          <Crest name={winner.name} crest={winner.crest} />
        ) : (
          <Icon name="Coin" size={34} />
        )}
      </span>
      <b className="said" aria-live="polite">
        {winner && t.scoring.tossWonBy(winner.name)}
      </b>
      {winner && (
        <span className="again">
          <IconButton
            kind="plain"
            icon="RotateCcw"
            label={t.scoring.tossAgain}
            onClick={() => slide.current(0)}
          />
        </span>
      )}
    </div>
  );
}
