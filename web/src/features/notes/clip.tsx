import { useEffect, useRef, useState } from "react";
import { call } from "../../data/client";
import { explain } from "../../data/problems";
import { t } from "../../strings.en";
import { Button } from "../../ui/controls";
import { toast } from "../../ui/toast";

export const seconds = (ms: number) =>
  `0:${String(Math.max(1, Math.round(ms / 1000))).padStart(2, "0")}`;

export function ClipButton({ load, ms }: { load: () => Promise<Blob>; ms: number }) {
  const audio = useRef<HTMLAudioElement>(null);
  const [state, setState] = useState<"idle" | "loading" | "playing">("idle");
  const url = useRef("");
  useEffect(
    () => () => {
      audio.current?.pause();
      if (url.current) URL.revokeObjectURL(url.current);
    },
    [],
  );
  const toggle = async () => {
    if (state === "playing") {
      audio.current?.pause();
      return;
    }
    setState("loading");
    try {
      if (!audio.current) {
        url.current = URL.createObjectURL(await load());
        const player = new Audio(url.current);
        player.onended = () => setState("idle");
        player.onpause = () => setState("idle");
        audio.current = player;
      }
      await audio.current.play();
      setState("playing");
    } catch (error) {
      setState("idle");
      toast({ title: explain(error), tone: "live" });
    }
  };
  return (
    <Button
      size="sm"
      icon={state === "playing" ? "Pause" : "Play"}
      busy={state === "loading"}
      aria-label={state === "playing" ? t.notes.pause : t.notes.play}
      onClick={() => void toggle()}
    >
      <span className="hz-num">{seconds(ms)}</span>
    </Button>
  );
}

export const savedClip = (path: string) => async () => (await call(path)).blob();
