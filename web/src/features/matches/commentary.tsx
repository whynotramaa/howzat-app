import { useQuery } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { ApiError, call as ask } from "../../data/client";
import type { Call } from "../../data/gen/engine";
import type { LiveMatch } from "../../data/gen/matches";
import { keyOf, read } from "../../data/queries";
import { canSpeak, hush, speak, warmUp } from "../../lib/speak";
import { t } from "../../strings.en";
import { Button } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import { Empty, Loaded } from "../../ui/layout";
import { Moment } from "../../ui/moment";
import { Mark } from "./marks";

type Source = { path: string; live: LiveMatch; open?: boolean };

const oversFirst = 4;
const spokenAtOnce = 2;

const glyphs: Record<string, IconName> = {
  miss: "Hand",
  bowler: "CircleDot",
  batter: "UserPlus",
  swap: "ArrowLeftRight",
  start: "Play",
  end: "Flag",
  note: "Info",
};

function useCalls({ path, live, open = false }: Source) {
  const at = `${path}/commentary`;
  return useQuery({
    ...read<Call[]>(at, open),
    queryKey: [...keyOf(at), String(live.epoch), String(live.seq)],
    placeholderData: (old) => old,
  });
}

const voiceOf = (path: string, open: boolean, call: Call) => async () => {
  try {
    return await (await ask(`${path}/commentary/${call.event_id}/voice`, { open })).blob();
  } catch (error) {
    if (error instanceof ApiError && error.status === 404) return undefined;
    throw error;
  }
};

function useListening(calls: Call[] | undefined, path: string, open: boolean) {
  const [on, setOn] = useState(false);
  const told = useRef(new Set<string>());
  useEffect(() => {
    if (!on || !calls) return;
    const fresh = calls.filter((call) => !told.current.has(call.event_id));
    for (const call of fresh) told.current.add(call.event_id);
    for (const call of fresh.slice(-spokenAtOnce)) speak(call.aloud, voiceOf(path, open, call));
  }, [on, calls, path, open]);
  useEffect(() => hush, []);
  const toggle = () => {
    hush();
    if (!on) {
      warmUp();
      const latest = calls?.at(-1);
      for (const call of calls ?? []) told.current.add(call.event_id);
      if (latest) speak(latest.aloud, voiceOf(path, open, latest));
    }
    setOn(!on);
  };
  return { on, toggle };
}

function Line({ call }: { call: Call }) {
  if (!call.ball && call.stamp)
    return (
      <li className="big">
        <Moment kind={call.kind} stamp={call.stamp}>
          <b>{call.text}</b>
        </Moment>
      </li>
    );
  if (!call.ball)
    return (
      <li className="aside">
        <Icon name={glyphs[call.kind] ?? "Info"} size={18} />
        <span>{call.text}</span>
      </li>
    );
  if (call.stamp)
    return (
      <li className="big">
        <Moment kind={call.stamp.length > 1 ? "fifty" : call.kind} stamp={call.stamp}>
          <small>
            <strong>{call.ball}</strong>
            {call.head}
          </small>
          <b>{call.text}</b>
          {call.extra && <span className="extra">{call.extra}</span>}
        </Moment>
      </li>
    );
  return (
    <li>
      <span className="at">
        <Mark kind={call.kind} text={call.mark} />
        <small>{call.ball}</small>
      </span>
      <div>
        <b>{call.head}</b>
        <p>{call.text}</p>
        {call.extra && <p className="extra">{call.extra}</p>}
      </div>
    </li>
  );
}

export function LatestCall(source: Source) {
  const { data } = useCalls(source);
  const { on, toggle } = useListening(data, source.path, Boolean(source.open));
  const latest = data?.findLast((call) => call.ball);
  if (!latest) return null;
  return (
    <div className="hz-col gap-2">
      <ol className="hz-calls" aria-live="polite">
        <Line key={latest.event_id} call={latest} />
      </ol>
      {canSpeak && (
        <Button
          full
          kind={on ? "primary" : "plain"}
          icon={on ? "CircleStop" : "Volume2"}
          aria-pressed={on}
          onClick={toggle}
        >
          {on ? t.commentary.stop : t.commentary.listen}
        </Button>
      )}
    </div>
  );
}

type Over = { key: string; innings: number; over: number; calls: Call[] };

function byOver(calls: Call[]): Over[] {
  const overs: Over[] = [];
  for (const call of calls) {
    const key = `${call.innings}/${call.over}`;
    const last = overs.at(-1);
    if (last?.key === key) last.calls.unshift(call);
    else overs.push({ key, innings: call.innings, over: call.over, calls: [call] });
  }
  return overs.toReversed();
}

export function Commentary(source: Source) {
  const calls = useCalls(source);
  const [all, setAll] = useState(false);
  return (
    <Loaded from={calls}>
      {(told) => {
        const overs = byOver(told);
        if (overs.length === 0) return <Empty icon="MessageSquare" title={t.commentary.none} />;
        return (
          <>
            {(all ? overs : overs.slice(0, oversFirst)).map(
              ({ key, innings, over, calls: own }) => {
                const end = own.find((call) => call.end)?.end;
                return (
                  <section key={key} className="hz-overtold">
                    <div className="hz-overline">
                      <b>{t.commentary.over(over + 1)}</b>
                      <span>
                        {end
                          ? t.commentary.gave(end.runs, end.wickets)
                          : t.commentary.innings(innings + 1)}
                      </span>
                      <hr />
                      {end && <b>{end.score}</b>}
                    </div>
                    <ol className="hz-calls">
                      {own.map((call) => (
                        <Line key={call.event_id} call={call} />
                      ))}
                    </ol>
                  </section>
                );
              },
            )}
            {!all && overs.length > oversFirst && (
              <Button full onClick={() => setAll(true)}>
                {t.commentary.earlier(overs.length - oversFirst)}
              </Button>
            )}
          </>
        );
      }}
    </Loaded>
  );
}
