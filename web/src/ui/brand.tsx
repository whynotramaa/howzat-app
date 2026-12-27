import { createAvatarDataUri } from "inkfolk";
import { type CSSProperties, useId } from "react";
import type { Crest as CrestSpec } from "../data/gen/api";
import { crestMotifs, crestPatterns, crestShapes } from "./crests";
import { dotGlyphs, metals, sportGlyphs } from "./drawings";
import { badgeArch, badgeName, badgeRings, markPath, wordPath } from "./logo";

const faces = new Map<string, string>();
const cuts = ["crop", "curls", "coils", "spiky", "afro", "mohawk", "beanie", "bald"] as const;

function traitsOf(seed: string) {
  let hash = 0;
  for (const letter of seed) hash = (hash * 31 + letter.charCodeAt(0)) >>> 0;
  return {
    gender: "masculine",
    hair: cuts[hash % cuts.length] ?? "crop",
    extra: hash % 7 === 0 ? "headphones" : "none",
  } as const;
}

export function faceOf(seed: string): string {
  let face = faces.get(seed);
  if (!face) {
    face = createAvatarDataUri({
      style: "folk",
      seed,
      size: 96,
      shape: "circle",
      motion: false,
      traits: traitsOf(seed),
    });
    faces.set(seed, face);
  }
  return face;
}

type AvatarSize = "xs" | "sm" | "md" | "lg" | "xl";

export function Avatar({ id, size = "md" }: { id: string; size?: AvatarSize }) {
  return (
    <span className={`hz-av ${size}`}>
      <img src={faceOf(id)} alt="" width="100%" height="100%" decoding="async" />
    </span>
  );
}

export function AvatarStack({ ids, total }: { ids: string[]; total: number }) {
  return (
    <span className="hz-avs">
      {ids.map((id) => (
        <Avatar key={id} id={id} size="xs" />
      ))}
      {total > ids.length && <span className="hz-av xs more">+{total - ids.length}</span>}
    </span>
  );
}

export type Shape = keyof typeof crestShapes;
export type Pattern = keyof typeof crestPatterns;
export type Motif = keyof typeof crestMotifs;

export const crestColors = [
  ["#17418F", "#0E2C66", "#F6E7C1"],
  ["#D9480F", "#A83407", "#FFF1DC"],
  ["#7C1730", "#560D20", "#F2C96B"],
  ["#0C5C4C", "#073F34", "#F6E7C1"],
  ["#4B2482", "#33165C", "#E3D2FF"],
  ["#14212B", "#0A1218", "#16CE6E"],
  ["#C4183C", "#8F0D28", "#FFFFFF"],
  ["#1A78AD", "#105A85", "#FFFFFF"],
  ["#EBBE4D", "#D19C22", "#14212B"],
  ["#F2F4F6", "#CFD6DE", "#17418F"],
] as const;

function luminance(hex: string): number {
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((i) => {
    const part = Number.parseInt(hex.slice(i, i + 2), 16) / 255;
    return part <= 0.03928 ? part / 12.92 : ((part + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

export function contrast(a: string, b: string): number {
  const [low = 0, high = 0] = [luminance(a), luminance(b)].sort((x, y) => x - y);
  return (high + 0.05) / (low + 0.05);
}

export const inkOn = (ground: string) => (contrast(ground, "#FFFFFF") >= 3 ? "#FFFFFF" : "#14181F");

export const initialsOf = (name: string) =>
  name
    .trim()
    .split(/\s+/)
    .map((word) => word[0] ?? "")
    .join("")
    .slice(0, 3)
    .toUpperCase();

export function autoCrest(name: string): CrestSpec {
  let hash = 2166136261;
  for (const char of name) hash = Math.imul(hash ^ char.charCodeAt(0), 16777619) >>> 0;
  const pick = <T,>(from: readonly T[], shift: number) => from[(hash >>> shift) % from.length] as T;
  const [a, b, c] = pick(crestColors, 3);
  const motif = pick(Object.keys(crestMotifs), 11);
  return {
    shape: pick(Object.keys(crestShapes), 7),
    pattern: pick(Object.keys(crestPatterns), 15),
    motif,
    text: motif === "none" ? initialsOf(name) : "",
    a,
    b,
    c,
  };
}

export function Crest({
  crest,
  name,
  size = "md",
}: {
  crest?: CrestSpec | null;
  name: string;
  size?: "sm" | "md" | "lg" | "xl";
}) {
  const clip = useId();
  const spec = crest?.shape ? crest : autoCrest(name);
  const shape = crestShapes[spec.shape as Shape] ?? crestShapes.shield;
  const ink = spec.c || inkOn(spec.a);
  return (
    <span className={`hz-crest ${size}`}>
      <svg viewBox="0 0 64 64" aria-hidden="true">
        <clipPath id={clip}>
          <path d={shape.field} />
        </clipPath>
        <path fill={spec.b} d={shape.rim} />
        <path fill={ink} d={shape.line} />
        <path fill={spec.a} d={shape.field} />
        <path
          fill={spec.b}
          clipPath={`url(#${clip})`}
          d={crestPatterns[spec.pattern as Pattern] ?? ""}
        />
        <g fill={ink} transform={shape.at}>
          <path fillRule="evenodd" d={crestMotifs[spec.motif as Motif] ?? ""} />
          {spec.text && (
            <text
              x="32"
              y="33"
              textAnchor="middle"
              dominantBaseline="central"
              fontFamily="var(--font-display)"
              fontWeight="700"
              fontSize={letterSizes[spec.text.length] ?? 17}
              letterSpacing="-.5"
            >
              {spec.text}
            </text>
          )}
        </g>
      </svg>
    </span>
  );
}

const letterSizes = [0, 32, 25, 17];

export function Badge({ size }: { size: number }) {
  return (
    <svg
      role="img"
      aria-label="Howzat"
      viewBox="0 0 240 240"
      width={size}
      height={size}
      fill="currentColor"
      fillRule="evenodd"
    >
      <path d={badgeArch} />
      <path d={badgeRings} />
      <path d={badgeName} />
    </svg>
  );
}

export function Logo({ size = 22, named }: { size?: number; named?: boolean }) {
  return (
    <svg
      role="img"
      aria-label="Howzat"
      viewBox={`0 0 ${named ? 566 : 82} 102`}
      height={size}
      fill="currentColor"
      fillRule="evenodd"
    >
      <path d={markPath} />
      {named && <path d={wordPath} />}
    </svg>
  );
}

export function Award({
  shape = "badge",
  metal = "gold",
  icon = "Medal",
}: {
  shape?: Shape;
  metal?: keyof typeof metals;
  icon?: keyof typeof sportGlyphs;
}) {
  const id = useId();
  const [light, main, dark, ink] = metals[metal];
  const path = crestShapes[shape].rim;
  return (
    <span className="m">
      <svg viewBox="0 0 64 64" aria-hidden="true">
        <defs>
          <linearGradient id={`${id}a`} x1="0" y1="0" x2=".3" y2="1">
            <stop stopColor={light} />
            <stop offset=".55" stopColor={main} />
            <stop offset="1" stopColor={dark} />
          </linearGradient>
          <linearGradient id={`${id}b`} x1="0" y1="0" x2=".2" y2="1">
            <stop stopColor={main} />
            <stop offset="1" stopColor={dark} />
          </linearGradient>
        </defs>
        <path d={path} fill={`url(#${id}a)`} />
        <g transform="translate(32 32) scale(.76) translate(-32 -32)">
          <path d={path} fill={`url(#${id}b)`} />
          <path d={path} fill="none" stroke={ink} strokeOpacity=".28" strokeWidth="1.5" />
        </g>
        <g
          transform="translate(18.5 18.5) scale(1.12)"
          fill="none"
          stroke={ink}
          strokeWidth="2"
          strokeLinecap="round"
          strokeLinejoin="round"
          dangerouslySetInnerHTML={{ __html: sportGlyphs[icon] }}
        />
      </svg>
    </span>
  );
}

export function DotMatrix({ value, height = 40 }: { value: string; height?: number }) {
  let x = 0;
  const dots = [...value.toUpperCase()].flatMap((char) => {
    const rows = dotGlyphs[char] ?? dotGlyphs[" "] ?? "";
    const width = char === ":" ? 2 : 4;
    const from = x;
    x += width + 1;
    return [...rows].flatMap((row, y) =>
      Array.from({ length: width }, (_, column) => {
        const bits = Number.parseInt(row, 16);
        const on = char === ":" ? column === 0 && bits > 0 : (bits >> (3 - column)) & 1;
        return { x: from + column + 0.5, y: y + 0.5, on: Boolean(on) };
      }),
    );
  });
  return (
    <span
      className="hz-dotm"
      role="img"
      aria-label={value}
      style={{ "--dh": `${height}px` } as CSSProperties}
    >
      <svg viewBox={`0 0 ${x - 1} 7`} fill="currentColor" aria-hidden="true">
        {dots.map((dot) => (
          <circle
            key={`${dot.x}/${dot.y}`}
            cx={dot.x}
            cy={dot.y}
            r=".42"
            opacity={dot.on ? 1 : 0.13}
          />
        ))}
      </svg>
    </span>
  );
}

const digits = [0, 1, 2, 3, 4, 5, 6, 7, 8, 9];

export function Odometer({ value }: { value: string }) {
  const chars = [...value];
  return (
    <span className="hz-odo" role="img" aria-label={value}>
      {chars.map((char, i) => {
        const key = chars.length - i;
        return /\d/.test(char) ? (
          <span
            key={key}
            aria-hidden="true"
            style={{ transform: `translateY(${-Number(char)}em)` }}
          >
            {digits.map((digit) => (
              <b key={digit}>{digit}</b>
            ))}
          </span>
        ) : (
          <span key={key} aria-hidden="true">
            {char}
          </span>
        );
      })}
    </span>
  );
}
