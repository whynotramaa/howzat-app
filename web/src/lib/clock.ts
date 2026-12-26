import { useEffect, useState } from "react";
import type { Clock } from "../data/gen/engine";

export function useNow(ticking: boolean): number {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    if (!ticking) return;
    const timer = setInterval(() => setNow(Date.now()), 500);
    return () => clearInterval(timer);
  }, [ticking]);
  return ticking ? now : Date.now();
}

const minutes = (ms: number) => Math.floor(ms / 60_000);
const seconds = (ms: number) => String(Math.floor(ms / 1000) % 60).padStart(2, "0");

const played = (clock: Clock, now: number) =>
  clock.period_ms + (clock.running && clock.since ? Math.max(0, now - Date.parse(clock.since)) : 0);

export function countUp(clock: Clock, now: number): string {
  const ms = played(clock, now);
  const over = minutes(ms) - clock.length_min;
  if (over >= 0) return `${clock.from_min + clock.length_min}+${over + 1}`;
  return `${clock.from_min + minutes(ms)}:${seconds(ms)}`;
}

export function countDown(clock: Clock, now: number): string {
  const ms = Math.max(0, clock.length_min * 60_000 - played(clock, now));
  return `${minutes(ms)}:${seconds(ms)}`;
}
