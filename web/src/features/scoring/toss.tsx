import { useEffect, useEffectEvent, useRef, useState } from "react";
import { t } from "../../strings.en";
import { Crest } from "../../ui/brand";
import { Icon } from "../../ui/icon";
import { buzz, clamp, onDrag, rubber, spring } from "../../ui/motion";
import type { Side } from "./desk";

export function TossPicker({
  sides,
  onWon,
}: {
  sides: [Side, Side];
  onWon: (side: Side | undefined) => void;
}) {
  const box = useRef<HTMLDivElement>(null);
  const [won, setWon] = useState(0);
  const land = useRef<(way: number, velocity?: number) => void>(() => undefined);
  const settle = useEffectEvent((way: number) => {
    setWon(way);
    if (way) buzz([8, 40, 16]);
    onWon(way === 0 ? undefined : sides[way < 0 ? 0 : 1]);
  });
  useEffect(() => {
    const track = box.current;
    const coin = track?.querySelector<HTMLElement>(".coin");
    if (!track || !coin) return;
    let x = 0;
    let moving: ReturnType<typeof spring> | undefined;
    let from = 0;
    const reach = () => track.clientWidth / 2 - 44;
    const paint = (next: number) => {
      x = next;
      coin.style.transform = `translateX(${next}px)`;
    };
    land.current = (way, velocity) => {
      moving?.();
      moving = spring(x, way * reach(), paint, { velocity, done: () => settle(way) });
    };
    return onDrag(coin, {
      start: () => {
        moving?.();
        from = x;
        settle(0);
      },
      move: ({ dx }) => {
        const to = from + dx;
        const limit = reach();
        const over = to - clamp(to, -limit, limit);
        paint(clamp(to, -limit, limit) + rubber(over, 20));
      },
      end: ({ vx }) => {
        const aim = x + vx * 0.18;
        land.current(Math.abs(aim) > reach() * 0.5 ? Math.sign(aim) : 0, vx);
      },
    });
  }, []);
  const winner = won === 0 ? undefined : sides[won < 0 ? 0 : 1];
  return (
    <>
      <div ref={box} className={`hz-toss${won ? " won" : ""}`}>
        <button
          type="button"
          aria-label={t.scoring.tossWonBy(sides[0].name)}
          onClick={() => land.current(-1)}
        >
          <Crest name={sides[0].name} crest={sides[0].crest} size="lg" />
        </button>
        <span className="arr">
          <Icon name="ChevronLeft" />
          <Icon name="ChevronLeft" />
        </span>
        <span className="arr">
          <Icon name="ChevronRight" />
          <Icon name="ChevronRight" />
        </span>
        <button
          type="button"
          aria-label={t.scoring.tossWonBy(sides[1].name)}
          onClick={() => land.current(1)}
        >
          <Crest name={sides[1].name} crest={sides[1].crest} size="lg" />
        </button>
        <span className="coin">
          {winner ? (
            <Crest name={winner.name} crest={winner.crest} />
          ) : (
            <Icon name="Coin" size={34} />
          )}
        </span>
      </div>
      <div className={`msg${won ? " ok" : ""}`} aria-live="polite">
        {winner && <Icon name="Check" />}
        {winner ? t.scoring.tossWonBy(winner.name) : t.scoring.tossHelp}
      </div>
    </>
  );
}
