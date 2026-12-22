/** The ground never changes: near-black at night, near-white by day. An accent is the only colour an app chooses, and it only reaches things you act on, things that are selected, and data. */
export type Accent = { id: string; name: string; hex: string; /** The deeper partner from the same palette, for use on white. */ day?: string };
export type Vars = Record<`--${string}`, string>;
type V3 = [number, number, number];
const lin = (c: number) => (c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4), gam = (c: number) => (c <= 0.0031308 ? c * 12.92 : 1.055 * c ** (1 / 2.4) - 0.055);
const rgb = (h: string): V3 => [1, 3, 5].map((i) => lin(parseInt(h.slice(i, i + 2), 16) / 255)) as V3;
const hex = (c: V3) => `#${c.map((x) => Math.round(gam(Math.min(1, Math.max(0, x))) * 255).toString(16).padStart(2, "0")).join("")}`;
const toLab = (h: string): V3 => { const [r, g, b] = rgb(h); const l = Math.cbrt(0.4122214708 * r + 0.5363325363 * g + 0.0514459929 * b), m = Math.cbrt(0.2119034982 * r + 0.6806995451 * g + 0.1073969566 * b), s = Math.cbrt(0.0883024619 * r + 0.2817188376 * g + 0.6299787005 * b); return [0.2104542553 * l + 0.793617785 * m - 0.0040720468 * s, 1.9779984951 * l - 2.428592205 * m + 0.4505937099 * s, 0.0259040371 * l + 0.7827717662 * m - 0.808675766 * s]; };
const raw = ([L, a, b]: V3): V3 => { const l = (L + 0.3963377774 * a + 0.2158037573 * b) ** 3, m = (L - 0.1055613458 * a - 0.0638541728 * b) ** 3, s = (L - 0.0894841775 * a - 1.291485548 * b) ** 3; return [4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s, -1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s, -0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s]; };
/** Gives up colour before it gives up lightness. */
const fromLab = ([L, a, b]: V3): string => { let k = 1; for (let i = 0; i < 24; i++, k *= 0.92) { const c = raw([L, a * k, b * k]); if (c.every((x) => x >= -0.002 && x <= 1.002)) return hex(c); } return hex(raw([L, 0, 0])); };
const lum = (h: string) => { const [r, g, b] = rgb(h); return 0.2126 * r + 0.7152 * g + 0.0722 * b; };
export const contrast = (a: string, b: string) => { const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p) as [number, number]; return (x + 0.05) / (y + 0.05); };
export const mix = (a: string, b: string, t: number) => { const p = toLab(a), q = toLab(b); return fromLab(p.map((v, i) => v + (q[i]! - v) * t) as V3); };
/** What a see-through wash of `h` looks like once it is painted on `g`. */
const wash = (g: string, h: string, t: number) => `#${[1, 3, 5].map((i) => Math.round(parseInt(g.slice(i, i + 2), 16) * (1 - t) + parseInt(h.slice(i, i + 2), 16) * t).toString(16).padStart(2, "0")).join("")}`;
/** Moves a colour's lightness only as far as it must to be readable on every ground given. */
const solve = (h: string, on: string[], need: number, up: boolean, tint = 0) => { const [L, a, b] = toLab(h); for (let i = 0; i <= 100; i++) { const l = L + ((up ? 1 : 0) - L) * (i / 100), c = fromLab([l, a, b]); if (on.every((g) => contrast(c, g) >= need && (!tint || contrast(c, wash(g, c, tint)) >= need))) return c; } return up ? "#ffffff" : "#000000"; };
const rgba = (h: string, a: number) => `${h}${Math.round(a * 255).toString(16).padStart(2, "0")}`;

const pick = (h: string) => (contrast("#ffffff", h) >= 4.5 && contrast("#ffffff", h) > contrast("#0b0b0c", h) * 0.8 ? "#ffffff" : contrast("#0b0b0c", h) >= 4.5 ? "#0b0b0c" : "#ffffff");
const GROUND = { lights: "#0b0b0c", day: "#f2f2f3" }; type Mode = keyof typeof GROUND;
const surfaces = (m: Mode) => { const c = GROUND[m], dark = m === "lights"; return { canvas: c, s1: dark ? mix(c, "#ffffff", 0.055) : "#ffffff", s2: mix(c, dark ? "#ffffff" : "#0b0b0c", dark ? 0.1 : 0.055), s3: mix(c, dark ? "#ffffff" : "#0b0b0c", dark ? 0.17 : 0.12) }; };
/** Everything that does not depend on the accent. */
export function neutral(m: Mode): Vars {
  const dark = m === "lights", { canvas, s1, s2, s3 } = surfaces(m), g = [canvas, s1, s2]; const ink = dark ? "#fafafa" : "#0f0f10", ink2 = solve(mix(ink, canvas, 0.3), g, 6.4, dark), ink3 = solve(mix(ink2, canvas, 0.34), g, 4.55, dark);
  return { "--canvas": canvas, "--s1": s1, "--s2": s2, "--s3": s3, "--ink": ink, "--ink2": ink2, "--ink3": ink3, "--line": rgba(ink, dark ? 0.08 : 0.11), "--edge": solve(mix(canvas, ink, 0.3), g, 3, dark), "--track": rgba(ink, dark ? 0.12 : 0.11), "--good": solve("#4ade80", g, 4.55, dark, dark ? 0.16 : 0.12), "--tint": dark ? "16%" : "12%" };
}
/** An orange or red accent would read as an error, so errors move to pink and warnings to yellow. */
const near = (h: string) => { const [, a, b] = toLab(h), hue = (Math.atan2(b, a) * 180) / Math.PI; return Math.hypot(a, b) > 0.1 && hue > 0 && hue < 62; };
export function accentIn(m: Mode, a: Pick<Accent, "hex" | "day">): Vars {
  const dark = m === "lights", { canvas, s1, s2 } = surfaces(m), g = [canvas, s1, s2], c = dark ? a.hex : a.day ?? a.hex, t = dark ? 0.16 : 0.12; const st = near(a.hex) ? ["#ff5c93", "#ffd23f"] : ["#ff5a52", "#ff9142"]; const live = solve(st[0]!, g, 4.55, dark, t);
  return { "--accent": c, "--on-accent": pick(c), "--accent-text": solve(c, g, 4.55, dark, dark ? 0.2 : 0.12), "--mark": solve(c, g, 3.05, dark), "--live": live, "--on-live": pick(live), "--warn": solve(st[1]!, g, 4.55, dark, t) };
}
/** Both sides in one set. `light-dark()` follows whichever side the element is on. */
export const accentVars = (a: Pick<Accent, "hex" | "day">): Vars => { const n = accentIn("lights", a), d = accentIn("day", a); return Object.fromEntries(Object.keys(n).map((k) => [k, `light-dark(${d[k as "--accent"]}, ${n[k as "--accent"]})`])) as Vars; };

export const ACCENTS: Accent[] = [
  { id: "amber", name: "Amber", hex: "#ffc629" },
  { id: "denim", name: "Denim", hex: "#275ccc" },
  { id: "lime", name: "Lime", hex: "#cef17b", day: "#084734" },
  { id: "vanilla", name: "Vanilla", hex: "#eeebda", day: "#282b4a" },
  { id: "lilac", name: "Lilac", hex: "#bcacce", day: "#23003f" },
  { id: "orange", name: "Orange", hex: "#f54f1b" },
  { id: "court", name: "Court", hex: "#2fd6a3" },
  { id: "ink", name: "Ink", hex: "#fafafa", day: "#0f0f10" },
];
