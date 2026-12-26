import { useEffect, useEffectEvent, useState } from "react";
import { ApiError, call, Unreachable } from "./client";

const slowest = 30_000;

async function read(response: Response, take: (data: string) => void) {
  const reader = response.body?.pipeThrough(new TextDecoderStream()).getReader();
  let rest = "";
  while (reader) {
    const { done, value } = await reader.read();
    if (done) return;
    const messages = (rest + value).split("\n\n");
    rest = messages.pop() ?? "";
    for (const message of messages) {
      const data = message.split("\n").find((line) => line.startsWith("data: "));
      if (data) take(data.slice(6));
    }
  }
}

async function follow(
  path: string,
  open: boolean,
  signal: AbortSignal,
  take: (data: string) => void,
  connected: (on: boolean) => void,
) {
  let wait = 1000;
  while (!signal.aborted) {
    try {
      const response = await call(path, { open, signal });
      connected(true);
      wait = 1000;
      await read(response, take);
    } catch (error) {
      if (error instanceof ApiError && error.status < 500 && error.status !== 429) return;
      if (error instanceof Unreachable && error.retryAfter) wait = error.retryAfter * 1000;
    }
    connected(false);
    await new Promise((done) => setTimeout(done, wait + Math.random() * 500));
    wait = Math.min(wait * 2, slowest);
  }
}

export function useStream(path: string | undefined, take: (data: string) => void, open = false) {
  const [connected, setConnected] = useState(false);
  const receive = useEffectEvent(take);
  useEffect(() => {
    if (!path) return;
    const stop = new AbortController();
    void follow(path, open, stop.signal, receive, setConnected);
    return () => {
      stop.abort();
      setConnected(false);
    };
  }, [path, open]);
  return connected;
}
