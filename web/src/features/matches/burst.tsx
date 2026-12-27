import { type CSSProperties, useEffect, useRef, useState } from "react";
import type { CricketState, FootballState, Snapshot } from "../../data/gen/engine";
import { t } from "../../strings.en";
import { buzz } from "../../ui/motion";

type Kind = "four" | "six" | "wicket" | "goal";
type Moment = { id: string; kind: string };

const shown = 2200;

function momentsOf(snapshot?: Snapshot | null): Moment[] {
  if (snapshot?.sport === "cricket")
    return (
      (snapshot.state as CricketState).innings
        .at(-1)
        ?.this_over.map((mark) => ({ id: mark.event_id, kind: mark.kind })) ?? []
    );
  if (snapshot?.sport === "football")
    return (snapshot.state as FootballState).moments.map((m) => ({ id: m.event_id, kind: m.kind }));
  return [];
}

const isBig = (kind: string | undefined): kind is Kind =>
  kind === "four" || kind === "six" || kind === "wicket" || kind === "goal";

const paths = {
  four: "M-20 206H322",
  six: "M22 214C70 40 190 -10 392 -30",
  goal: "M20 214C90 90 210 90 306 168",
  wicket: "M-20 176Q180 214 296 190",
};
const fans = Array.from({ length: 19 }, (_, i) => i);
const sparks = [0, 45, 90, 135, 180, 225, 270, 315];

const Ball = ({ kind }: { kind: Kind }) => (
  <g className="fly" style={{ offsetPath: `path("${paths[kind]}")` }}>
    <g className="hop">
      <g className="grow">
        <g className="spin">
          <circle className="leather" r="11" />
          <path className="seam" d="M-2.6 -10V10M0 -11V11M2.6 -10V10" />
        </g>
      </g>
    </g>
  </g>
);

const Hit = ({ x, y }: { x: number; y: number }) => (
  <g transform={`translate(${x} ${y})`}>
    <g className="hit">
      {sparks.map((turn) => (
        <line key={turn} y1="-16" y2="-28" transform={`rotate(${turn})`} />
      ))}
    </g>
  </g>
);

const Crowd = () => (
  <g>
    {fans.map((i) => (
      <g key={i} transform={`translate(${i * 20} ${i % 2 ? 150 : 156})`}>
        <path
          className="fan"
          style={{ "--i": i } as CSSProperties}
          d="M-5 -11a5 5 0 1 0 10 0a5 5 0 1 0 -10 0M-8 22V2Q-8 -4 0 -4T8 2V22Z"
        />
      </g>
    ))}
  </g>
);

const Stumps = () => (
  <g transform="translate(300 238)">
    {[-13, 0, 13].map((x, i) => (
      <rect key={x} className={`stump s${i}`} x={x - 3} y="-62" width="6" height="62" rx="3" />
    ))}
    <rect className="bail left" x="-15" y="-68" width="14" height="5" rx="2.5" />
    <rect className="bail right" x="1" y="-68" width="14" height="5" rx="2.5" />
  </g>
);

const Scene = ({ kind }: { kind: Kind }) => (
  <svg viewBox="0 0 360 250" preserveAspectRatio="xMidYMax meet" aria-hidden="true">
    {kind === "four" && <path className="rope" d="M322 166V250" />}
    {kind === "goal" && (
      <path
        className="net"
        d="M286 140H344V236M286 140V236M300 140V236M315 140V236M330 140V236M286 160H344M286 180H344M286 200H344M286 220H344"
      />
    )}
    {kind === "wicket" && <Stumps />}
    <path className="streak" pathLength="1" strokeWidth={kind === "six" ? 9 : 6} d={paths[kind]} />
    <Ball kind={kind} />
    {kind === "four" && <Hit x={322} y={206} />}
    {kind === "six" && <Hit x={22} y={214} />}
    {kind === "goal" && <Hit x={306} y={168} />}
    {kind === "wicket" && <Hit x={300} y={190} />}
  </svg>
);

export function Burst({ snapshot }: { snapshot?: Snapshot | null }) {
  const seen = useRef<Set<string>>(undefined);
  const [now, setNow] = useState<{ id: string; kind: Kind }>();
  useEffect(() => {
    const moments = momentsOf(snapshot);
    const latest = moments.at(-1);
    const known = seen.current;
    seen.current = new Set([...(known ?? []), ...moments.map((m) => m.id)]);
    if (!known || !latest || known.has(latest.id) || !isBig(latest.kind)) return;
    buzz(20);
    setNow({ id: latest.id, kind: latest.kind });
  }, [snapshot]);
  useEffect(() => {
    if (!now) return;
    const end = setTimeout(() => setNow(undefined), shown);
    return () => clearTimeout(end);
  }, [now]);
  if (!now) return null;
  const word = t.match.bursts[now.kind];
  return (
    <div key={now.id} className={`hz-burst ${now.kind}`} role="status">
      {now.kind === "six" && (
        <svg viewBox="0 0 360 250" preserveAspectRatio="xMidYMax meet" aria-hidden="true">
          <Crowd />
        </svg>
      )}
      <div className="band" />
      <b aria-hidden="true">
        {[...word].map((letter, i) => (
          <i key={`${letter}${i}`} style={{ "--i": i } as CSSProperties}>
            {letter}
          </i>
        ))}
      </b>
      <Scene kind={now.kind} />
      <span className="sr-only">{word}</span>
    </div>
  );
}
