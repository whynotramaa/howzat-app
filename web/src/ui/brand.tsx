import { createAvatarDataUri } from "inkfolk";
import { type CSSProperties, useId } from "react";
import type { Crest as CrestSpec } from "../data/gen/api";
import {
  crestMotifs,
  crestPatterns,
  crestShapes,
  dotGlyphs,
  metals,
  sportGlyphs,
} from "./drawings";
import { badgeArch, badgeName, badgeRings, markPath, wordPath } from "./logo";

const faces = new Map<string, string>();

export function faceOf(seed: string): string {
  let face = faces.get(seed);
  if (!face) {
    face = createAvatarDataUri({ style: "folk", seed, size: 96, shape: "circle", motion: false });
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
  ["#1D4FA8", "#12336F"],
  ["#D9480F", "#B53A08"],
  ["#8C1D2F", "#6B1020"],
  ["#0C5C57", "#084440"],
  ["#5B2A86", "#451C69"],
  ["#22303C", "#141E27"],
  ["#EBBE4D", "#D9A62B"],
  ["#F2F4F6", "#D5DBE2"],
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
  const [a, b] = pick(crestColors, 3);
  const motif = pick(Object.keys(crestMotifs), 11);
  return {
    shape: pick(Object.keys(crestShapes), 7),
    pattern: pick(Object.keys(crestPatterns), 15),
    motif,
    text: motif === "none" ? initialsOf(name) : "",
    a,
    b,
    c: inkOn(a),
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
  const bare = spec.motif === "none";
  return (
    <span className={`hz-crest ${size}`}>
      <svg viewBox="0 0 64 64" aria-hidden="true">
        <defs>
          <clipPath id={clip}>
            <path d={shape} />
          </clipPath>
        </defs>
        <g clipPath={`url(#${clip})`}>
          <path fill={spec.a} d="M0 0h64v64H0z" />
          <Drawing fill={spec.b} html={crestPatterns[spec.pattern as Pattern] ?? ""} />
          <path d={shape} fill="none" stroke={spec.c} strokeOpacity=".9" strokeWidth="5" />
        </g>
        <Drawing fill={spec.c} ground={spec.a} html={crestMotifs[spec.motif as Motif] ?? ""} />
        {spec.text && (
          <text
            x="32"
            y={bare ? 33 : 52}
            textAnchor="middle"
            dominantBaseline="central"
            fontFamily="var(--font-display)"
            fontWeight="700"
            fontSize={bare ? (spec.text.length > 2 ? 18 : 25) : 10}
            letterSpacing="-.5"
            fill={spec.c}
          >
            {spec.text}
          </text>
        )}
      </svg>
    </span>
  );
}

function Drawing({ html, fill, ground }: { html: string; fill: string; ground?: string }) {
  return (
    <g
      fill={fill}
      style={ground ? ({ "--crest-ground": ground } as CSSProperties) : undefined}
      dangerouslySetInnerHTML={{ __html: html }}
    />
  );
}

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

export function Logo({ size = 28, named }: { size?: number; named?: boolean }) {
  return (
    <svg
      role="img"
      aria-label="Howzat"
      viewBox={`0 0 ${named ? 437 : 82} 100`}
      height={size}
      fill="currentColor"
      fillRule="evenodd"
    >
      <path d={markPath} />
      {named && <path transform="translate(110 74.3) scale(.964)" d={wordPath} />}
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
  const path = crestShapes[shape];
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
