import { type CSSProperties, type KeyboardEvent, useId, useState } from "react";
import type {
  Duel,
  LoadDay,
  Pair,
  Pressure,
  PressureRow,
  SkillLevel,
  SkillWeb,
  Story,
  Workload,
} from "../data/gen/engine";
import { monthOf, shortDay, weekday } from "../lib/format";
import { t } from "../strings.en";
import { Avatar } from "./brand";
import { Frame, useWidth } from "./charts";
import { Button } from "./controls";
import { faceOf, useLineup } from "./faces";
import { buzz, clamp } from "./motion";

export function pressable(label: string, on: boolean, pick: () => void) {
  const act = () => {
    buzz(6);
    pick();
  };
  return {
    role: "button",
    tabIndex: 0,
    "aria-label": label,
    "aria-pressed": on,
    className: on ? "on" : undefined,
    onClick: act,
    onKeyDown: (event: KeyboardEvent) => {
      if (event.key !== "Enter" && event.key !== " ") return;
      event.preventDefault();
      act();
    },
  } as const;
}

const signed = (value: number) => (value > 0 ? `+${value}` : String(value).replace("-", "−"));

const hub = { x: 180, y: 150, reach: 100 };
const onSpoke = (level: number, angle: number) =>
  [
    hub.x + (level / 100) * hub.reach * Math.sin(angle),
    hub.y - (level / 100) * hub.reach * Math.cos(angle),
  ] as const;

function twoLines(label: string) {
  if (label.length <= 9) return [label];
  const middle = label.length / 2;
  const gaps = [...label.matchAll(/ /g)].map((gap) => gap.index);
  const at = gaps.sort((a, b) => Math.abs(a - middle) - Math.abs(b - middle))[0];
  return at === undefined ? [label] : [label.slice(0, at), label.slice(at + 1)];
}

export function SkillChart({ web }: { web: SkillWeb }) {
  const [chosen, setChosen] = useState(web.next);
  const ready = web.levels.filter((level) => level.enough);
  const levels = ready.length > 2 ? ready : web.levels;
  const waiting = web.levels.filter((level) => !levels.includes(level));
  const next = web.levels.find((level) => level.key === web.next);
  const turn = (Math.PI * 2) / levels.length;
  const known = levels
    .map((level, i) => ({ level, angle: i * turn }))
    .filter(({ level }) => level.enough);
  const shown =
    web.levels.find((l) => l.key === chosen) ?? known[0]?.level ?? (web.levels[0] as SkillLevel);
  return (
    <>
      <svg className="hz-web" viewBox="0 0 360 300" role="group" aria-label={web.lead}>
        <circle className="turf" cx={hub.x} cy={hub.y} r={hub.reach} />
        {[25, 75].map((ring) => (
          <circle key={ring} className="ring" cx={hub.x} cy={hub.y} r={ring} />
        ))}
        {levels.map((level, i) => {
          const [x, y] = onSpoke(100, i * turn);
          return <line key={level.key} className="spoke" x1={hub.x} y1={hub.y} x2={x} y2={y} />;
        })}
        <circle className="usual" cx={hub.x} cy={hub.y} r="50" />
        {known.length > 2 && (
          <path
            className="shape"
            d={`M${known.map(({ level, angle }) => onSpoke(level.level, angle).join(" ")).join("L")}Z`}
          />
        )}
        {levels.map((level, i) => {
          const angle = i * turn;
          const [x, y] = onSpoke(level.enough ? level.level : 0, angle);
          const [u, v] = onSpoke(114, angle);
          const [h, k] = onSpoke(100, angle);
          const side = Math.abs(Math.sin(angle)) > 0.3 ? Math.sign(Math.sin(angle)) : 0;
          return (
            <g
              key={level.key}
              {...pressable(`${level.label}: ${level.text}`, shown.key === level.key, () =>
                setChosen(level.key),
              )}
            >
              <circle className="hit" cx={h} cy={k} r="34" />
              {level.enough && (
                <circle
                  className={`at${web.next === level.key ? " next" : ""}`}
                  cx={x}
                  cy={y}
                  r="6"
                />
              )}
              <text
                x={u}
                y={v + (Math.cos(angle) < -0.8 ? 10 : 4)}
                textAnchor={side > 0 ? "start" : side < 0 ? "end" : "middle"}
              >
                {twoLines(level.label).map((word, line) => (
                  <tspan key={word} x={u} dy={line ? 15 : 0}>
                    {word}
                  </tspan>
                ))}
              </text>
            </g>
          );
        })}
      </svg>
      <div className="hz-facts" aria-live="polite">
        <b>{shown.label}</b>
        <b>{shown.text}</b>
        <span>{shown.against}</span>
        <span>{shown.minutes > 0 ? t.analysis.trained(shown.minutes) : ""}</span>
      </div>
      {next && (
        <span className="hz-toward mt-3" style={{ "--c": "var(--chart-2)" } as CSSProperties}>
          {t.analysis.trainNext(next.label)}
        </span>
      )}
      {waiting.length > 0 && (
        <p className="hz-said mt-3">
          {t.analysis.waiting(waiting.map((level) => level.label).join(", "))}
        </p>
      )}
    </>
  );
}

function Lane({ row, reach, needed }: { row: PressureRow; reach: number; needed: number }) {
  const at = (value: number) => `${50 + (value / reach) * 46}%`;
  if (row.verdict === "early")
    return (
      <div className="hz-lane">
        <b>{row.label}</b>
        <span className="hz-said">{t.analysis.soFar(row.balls, needed)}</span>
        <small>{row.meaning}</small>
        <div className="track wait">
          <span className="fill" style={{ width: `${Math.min(row.balls / needed, 1) * 100}%` }} />
        </div>
      </div>
    );
  return (
    <div className={`hz-lane ${row.verdict}`}>
      <b>{row.label}</b>
      <span className="v">{signed(row.change)}</span>
      <small>{`${row.meaning}. ${t.analysis.balls(row.balls)}`}</small>
      <div
        className="track"
        role="img"
        aria-label={t.analysis.range(signed(row.low), signed(row.high))}
      >
        <span
          className="range"
          style={{ left: at(row.low), width: `${((row.high - row.low) / reach) * 46}%` }}
        />
        <span className="dot" style={{ left: at(row.change) }} />
      </div>
      <small>{t.analysis.verdicts[row.verdict]}</small>
    </div>
  );
}

export function PressureLanes({ pressure }: { pressure: Pressure }) {
  const reach = Math.max(...pressure.rows.flatMap((r) => [Math.abs(r.low), Math.abs(r.high)]), 1);
  const read = pressure.rows.some((r) => r.verdict !== "early");
  return (
    <div className="hz-lanes">
      {pressure.rows.map((row) => (
        <Lane key={row.key} row={row} reach={reach} needed={pressure.needed} />
      ))}
      {read && (
        <>
          <div className="hz-ends">
            <span>{t.analysis.below}</span>
            <span>{t.analysis.usual}</span>
            <span>{t.analysis.above}</span>
          </div>
          <p className="hz-said">{t.analysis.pressureKey(pressure.unit)}</p>
        </>
      )}
      {!read && <p className="hz-said">{t.analysis.needs(pressure.needed)}</p>}
    </div>
  );
}

const beadHue = (runs: number) =>
  runs >= 6 ? "var(--chart-2)" : runs === 4 ? "var(--chart-4)" : "var(--chart-1)";

const beadClass = (runs: number) => (runs < 0 ? "out" : runs === 0 ? "still" : undefined);

const duelsFirst = 4;

export type Named = { id: string; name: string };

export function DuelRows({
  duels,
  who,
  bowling,
}: {
  duels: Duel[];
  who: (id: string) => Named;
  bowling: boolean;
}) {
  const [all, setAll] = useState(false);
  const judged = duels.filter((duel) => duel.verdict !== "early").length;
  const shown = all ? duels : duels.slice(0, Math.max(judged, duelsFirst));
  return (
    <div>
      {shown.map((duel) => {
        const rival = who(duel.rival);
        return (
          <div key={duel.rival} className="hz-duel">
            <Avatar id={rival.id} size="md" />
            <b className="wrap-anywhere">{rival.name}</b>
            <span
              className={`hz-badge ${{ ahead: "good", behind: "warn" }[duel.verdict as string] ?? "plain"}`}
            >
              {(bowling ? t.analysis.bowlingDuel : t.analysis.battingDuel)[duel.verdict]}
            </span>
            <small>{duel.text}</small>
            <div
              className="hz-beads"
              role="img"
              aria-label={t.analysis.lastBalls(duel.strip.length)}
            >
              {duel.strip.map((runs, i) => (
                <i
                  key={`${i}/${duel.strip.length}`}
                  className={beadClass(runs)}
                  style={{ "--c": beadHue(runs) } as CSSProperties}
                >
                  {runs < 0 ? "W" : runs || ""}
                </i>
              ))}
            </div>
          </div>
        );
      })}
      {shown.length < duels.length && (
        <Button full onClick={() => setAll(true)}>
          {t.analysis.showAll(duels.length)}
        </Button>
      )}
    </div>
  );
}

const pairsShown = 6;

export function PairWeb({
  pairs,
  me,
  who,
}: {
  pairs: Pair[];
  me: string;
  who: (id: string) => Named;
}) {
  useLineup();
  const rows = pairs.slice(0, pairsShown);
  const [chosen, setChosen] = useState(rows[0]?.partner);
  const most = Math.max(...rows.map((p) => p.average), 1);
  const shown = rows.find((p) => p.partner === chosen);
  const face = (id: string, x: number, y: number, r: number) => (
    <>
      <circle cx={x} cy={y} r={r + 2} />
      <image href={faceOf(id)} x={x - r} y={y - r} width={r * 2} height={r * 2} />
    </>
  );
  const nodes = rows.map((pair, i) => {
    const angle = ((i + 0.5) * Math.PI * 2) / rows.length;
    return { pair, x: 180 + 128 * Math.sin(angle), y: 142 - 102 * Math.cos(angle) };
  });
  return (
    <>
      <svg className="hz-pairs" viewBox="0 -14 360 312" role="group" aria-label={t.analysis.pairs}>
        {nodes.map(({ pair, x, y }) => (
          <g key={pair.partner} className={pair.enough ? undefined : "early"}>
            <line
              x1="180"
              y1="142"
              x2={x}
              y2={y}
              strokeWidth={pair.enough ? 2 + (pair.average / most) * 12 : 2}
              strokeOpacity={pair.enough ? 0.35 + (pair.average / most) * 0.65 : 1}
            />
          </g>
        ))}
        {nodes.map(({ pair, x, y }) => {
          const partner = who(pair.partner);
          return (
            <g
              key={pair.partner}
              {...pressable(`${partner.name}: ${pair.text}`, chosen === pair.partner, () =>
                setChosen(pair.partner),
              )}
            >
              {face(partner.id, x, y, 21)}
              <text x={x} y={y < 142 ? y - 31 : y + 40}>
                {partner.name.split(" ")[0]}
              </text>
            </g>
          );
        })}
        {face(me, 180, 142, 30)}
      </svg>
      {shown && (
        <div className="hz-facts" aria-live="polite">
          <b>{who(shown.partner).name}</b>
          <b>{shown.enough ? Math.round(shown.average) : t.common.unknownDash}</b>
          <span>{shown.text}</span>
          <span>{shown.enough ? t.analysis.aStand : t.analysis.early}</span>
        </div>
      )}
    </>
  );
}

const cell = 26;
const steps = [0.25, 0.45, 0.7, 1];

function daySaid(day: LoadDay) {
  return t.analysis.day(shortDay(`${day.day}T12:00:00`), day.match, day.nets);
}

export function LoadCalendar({ load }: { load: Workload }) {
  const [chosen, setChosen] = useState<LoadDay>();
  const heat = (day: LoadDay) =>
    steps[Math.min(Math.floor(((day.match + day.nets) / load.peak) * steps.length), 3)];
  return (
    <>
      <svg className="hz-load" viewBox="0 0 346 206" role="group" aria-label={load.lead}>
        {[0, 2, 4, 6].map((row) => (
          <text key={row} x="0" y={22 + row * cell + 16}>
            {weekday(`${load.days[row]?.day}T12:00:00`)}
          </text>
        ))}
        {load.days.map((day, i) => {
          const [x, y] = [34 + Math.floor(i / 7) * cell, 22 + (i % 7) * cell];
          const total = day.match + day.nets;
          const month = monthOf(`${day.day}T12:00:00`).slice(0, 3);
          const before = load.days[i - 7];
          const starts = i % 7 === 0 && before?.day.slice(0, 7) !== day.day.slice(0, 7);
          const box = (
            <rect
              className={total ? undefined : "none"}
              x={x}
              y={y}
              width="22"
              height="22"
              rx="5"
              fillOpacity={total ? heat(day) : 1}
            />
          );
          return (
            <g key={day.day}>
              {starts &&
                (i === 0 ? load.days[7]?.day.slice(0, 7) === day.day.slice(0, 7) : true) && (
                  <text x={x} y="12">
                    {month}
                  </text>
                )}
              {total ? (
                <g {...pressable(daySaid(day), chosen === day, () => setChosen(day))}>
                  {box}
                  {day.match > 0 && <circle className="game" cx={x + 11} cy={y + 11} r="4" />}
                </g>
              ) : (
                box
              )}
            </g>
          );
        })}
      </svg>
      <div className="hz-scale mt-3">
        <span>{t.analysis.fewer}</span>
        {steps.map((step) => (
          <i key={step} style={{ opacity: step }} />
        ))}
        <span>{t.analysis.moreBalls}</span>
        <i className="game" />
        <span>{t.analysis.matchDay}</span>
      </div>
      <p className="hz-said mt-3" aria-live="polite">
        {chosen ? daySaid(chosen) : t.analysis.tapDay}
      </p>
    </>
  );
}

export function WeekBars({ weeks, rise }: { weeks: number[]; rise: boolean }) {
  const most = Math.max(...weeks, 1);
  return (
    <span className={`hz-weeks${rise ? " rise" : ""}`} aria-hidden="true">
      {weeks.map((balls, i) => (
        <i key={`${i}/${weeks.length}`} style={{ height: `${(balls / most) * 100}%` }} />
      ))}
    </span>
  );
}

export function Butterfly({ levels }: { levels: SkillLevel[] }) {
  const rows = levels
    .filter((l) => l.enough)
    .map((l) => ({ ...l, need: Math.round(100 - l.level) }))
    .sort((a, b) => b.need - a.need);
  const longest = Math.max(...rows.map((r) => r.minutes), 1);
  return (
    <div className="hz-butterfly">
      <div className="hz-ends">
        <span>{t.analysis.room}</span>
        <span className="text-right">{t.analysis.minutes}</span>
      </div>
      {rows.map((row) => (
        <div key={row.key}>
          <b>{row.label}</b>
          <span className="bar need">
            {row.need}
            <i style={{ width: `${row.need * 0.7}%` }} />
          </span>
          <span className="bar time">
            <i style={{ width: `${(row.minutes / longest) * 70}%` }} />
            {row.minutes}
          </span>
        </div>
      ))}
    </div>
  );
}

const race = { top: 24, height: 176, all: 226 };

export function ChanceChart({ story, home, away }: { story: Story; home: string; away: string }) {
  const [svg, width] = useWidth();
  const [at, setAt] = useState<number>();
  const id = useId();
  const { points } = story;
  const x = (i: number) => 1 + (i / Math.max(points.length - 1, 1)) * (width - 2);
  const y = (chance: number) => race.top + (1 - chance / 100) * race.height;
  const middle = y(50);
  const line = points.map((p, i) => `${i ? "L" : "M"}${x(i)} ${y(p.chance)}`).join("");
  const area = `${line}V${middle}H${x(0)}Z`;
  const second = points.findIndex((p) => p.innings > 0);
  const point = at === undefined ? undefined : points[at];
  return (
    <Frame
      svg={svg}
      label={`${story.lead}. ${t.analysis.chanceLabel(home, away)}`}
      height={race.all}
      className="hz-race"
      tip={
        point && at !== undefined
          ? {
              x: clamp(x(at), 90, width - 90),
              y: y(Math.max(point.chance, 50)),
              text: t.analysis.chanceAt(
                `${point.score}/${point.wickets}`,
                point.chance >= 50 ? home : away,
                Math.round(Math.max(point.chance, 100 - point.chance)),
              ),
            }
          : undefined
      }
      onPointerMove={(event) => {
        const box = event.currentTarget.getBoundingClientRect();
        const part = clamp((event.clientX - box.left) / box.width, 0, 1);
        setAt(Math.round(part * (points.length - 1)));
      }}
      onPointerLeave={() => setAt(undefined)}
    >
      <defs>
        <clipPath id={`${id}h`}>
          <rect x="0" y="0" width={width} height={middle} />
        </clipPath>
        <clipPath id={`${id}a`}>
          <rect x="0" y={middle} width={width} height={race.height} />
        </clipPath>
      </defs>
      <path className="home" d={area} clipPath={`url(#${id}h)`} />
      <path className="away" d={area} clipPath={`url(#${id}a)`} />
      <line className="half" x1="0" x2={width} y1={middle} y2={middle} />
      {second > 0 && (
        <>
          <line
            className="break"
            x1={x(second)}
            x2={x(second)}
            y1={race.top}
            y2={race.top + race.height}
          />
          <text x={x(second) + 6} y={race.top + race.height + 20}>
            {t.analysis.secondInnings}
          </text>
        </>
      )}
      <text x="0" y={race.top + race.height + 20}>
        {t.analysis.firstInnings}
      </text>
      <path className="line" d={line} />
      {at !== undefined && (
        <line className="cursor" x1={x(at)} x2={x(at)} y1={race.top} y2={race.top + race.height} />
      )}
      {story.turns.map((turn, i) => {
        const [u, v] = [clamp(x(turn.point), 11, width - 11), y(points[turn.point]?.chance ?? 50)];
        return (
          <g key={turn.point}>
            <circle className="turn" cx={u} cy={v} r="11" />
            <text className="no" x={u} y={v + 4}>
              {i + 1}
            </text>
          </g>
        );
      })}
    </Frame>
  );
}
