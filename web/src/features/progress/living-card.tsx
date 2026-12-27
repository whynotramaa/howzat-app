import { type PointerEvent, useRef, useState } from "react";
import type { Crest as CrestSpec } from "../../data/gen/api";
import type { Card } from "../../data/gen/stats";
import { t } from "../../strings.en";
import { Avatar, Crest } from "../../ui/brand";
import { Button } from "../../ui/controls";
import { toast } from "../../ui/toast";
import { drawCard } from "./card-image";

export type Holder = {
  id: string;
  name: string;
  minor: boolean;
  role: string;
  academy?: string;
  crest?: CrestSpec;
};

function tilt(event: PointerEvent<HTMLDivElement>) {
  const card = event.currentTarget;
  const box = card.getBoundingClientRect();
  const x = (event.clientX - box.left) / box.width;
  const y = (event.clientY - box.top) / box.height;
  card.classList.add("move");
  const now = {
    "--rx": `${(0.5 - y) * 14}deg`,
    "--ry": `${(x - 0.5) * 18}deg`,
    "--gx": `${x * 100}%`,
    "--gy": `${y * 100}%`,
  };
  for (const [name, value] of Object.entries(now)) card.style.setProperty(name, value);
}

function settle(event: PointerEvent<HTMLDivElement>) {
  event.currentTarget.classList.remove("move");
  event.currentTarget.removeAttribute("style");
}

export function LivingCard({ holder, card }: { holder: Holder; card: Card }) {
  const face = useRef<HTMLDivElement>(null);
  const [busy, setBusy] = useState(false);
  const share = async () => {
    if (!face.current) return;
    setBusy(true);
    try {
      const image = await drawCard(face.current, holder, card);
      const file = new File([image], "howzat-card.png", { type: "image/png" });
      if (navigator.canShare?.({ files: [file] })) await navigator.share({ files: [file] });
      else {
        const link = document.createElement("a");
        link.href = URL.createObjectURL(file);
        link.download = file.name;
        link.click();
        URL.revokeObjectURL(link.href);
      }
    } catch (error) {
      if (!(error instanceof DOMException && error.name === "AbortError"))
        toast({ title: t.card.shareFailed, tone: "live" });
    } finally {
      setBusy(false);
    }
  };
  const left = card.needed - card.matches;
  const changed = card.stats.filter((stat) => stat.before && stat.before !== stat.text);
  return (
    <div className="hz-col items-center gap-3">
      <div
        ref={face}
        className="hz-lcard"
        onPointerMove={tilt}
        onPointerLeave={settle}
        onPointerCancel={settle}
      >
        <span className="hz-grain rings" />
        {holder.academy && (
          <div className="top">
            {holder.crest && <Crest name={holder.academy} crest={holder.crest} />}
            <span className="type-callout hz-trunc">{holder.academy}</span>
          </div>
        )}
        <div className="bd">
          <Avatar id={holder.id} size="lg" />
          <div className="min-w-0">
            <b className="hz-h type-title-lg block hz-trunc">{holder.name}</b>
            <span className="type-callout hz-trunc block">{t.roles[holder.role]}</span>
            <div className="sts">
              {card.stats.map((stat) => (
                <div key={stat.key}>
                  {stat.text || t.common.unknownDash}
                  <small className="hz-trunc">{t.card.short[stat.key] ?? stat.label}</small>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>
      {card.unlocked ? (
        <>
          {changed.length > 0 && (
            <p className="type-callout text-muted m-0 text-center">
              {changed.map((s) => t.card.changed(s.label, s.before, s.text)).join(". ")}
            </p>
          )}
          <Button size="sm" icon="Share2" busy={busy} onClick={() => void share()}>
            {t.card.share}
          </Button>
        </>
      ) : (
        <p className="type-callout text-muted m-0">{t.card.locked(left)}</p>
      )}
    </div>
  );
}
