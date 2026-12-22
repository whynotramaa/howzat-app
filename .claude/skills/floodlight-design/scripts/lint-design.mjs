import { readFileSync, readdirSync, statSync } from "node:fs";
import { join } from "node:path";
const root = process.argv[2] ?? "src"; const files = []; const walk = (d) => readdirSync(d).forEach((f) => { const p = join(d, f); statSync(p).isDirectory() ? walk(p) : /\.(tsx?|css)$/.test(p) && !p.endsWith("themes.css") && files.push(p); }); walk(root);
const STEP = new Set([0, 1, 2, 4, 8, 12, 16, 20, 24, 32, 48, 64]), ICON = new Set([12, 16, 20, 24, 32, 40]); const TW = new Set(["0", "px", "0.5", "1", "2", "3", "4", "5", "6", "8", "12", "16", "auto"]);
const R = [
  [/\bbox-shadow\s*:(?!\s*none)|\bboxShadow\s*:|\bdrop-shadow\(|className="[^"]*\b(?:shadow|ring)(?:-|\b)(?!ed)/, "no shadows: use a lighter surface and a hairline"],
  [/transition(?:-property)?\s*:\s*all\b|\btransition-all\b/, "name the properties that change"],
  [/(?<![-\w])ease-in(?!-out|-)\b|"easeIn"/, "ease-in feels slow to answer; use --out", /art\.tsx$/],
  [/scale\(0\)|scale:\s*0(?![.\d])/, "never grow from nothing; start at 0.9"],
  [/\u2014/, "no em dashes"],
  [/\p{Extended_Pictographic}/u, "no emoji", /©|®|™/],
  [/\bSparkles?\b/, "no sparkles icon"],
  [/\bCross\b.*(?:Icon|import)/, "close is `Close`"],
  [/font-size\s*:\s*(?!var\(--t-|inherit|16px|calc)[\d.]+(?:px|rem|em)|fontSize:\s*(?:\d|"\d)/, "use a type token"],
  [/font-style\s*:\s*italic|\bitalic\b(?=[^a-z]*")/, "no italics"],
];
let n = 0; const say = (p, i, m, l) => { n++; console.log(`${p}:${i + 1}  ${m}\n    ${l.trim().slice(0, 140)}`); };
for (const p of files) readFileSync(p, "utf8").split("\n").forEach((l, i) => {
  if (/lint-ok/.test(l)) return;
  for (const [re, m, skip] of R) if (re.test(l) && !(skip && skip.test(p))) say(p, i, m, l);
  if (p.endsWith(".css")) for (const m of l.matchAll(/(?<![-\w])(?:gap|row-gap|column-gap|padding(?:-\w+)*)\s*:\s*([^;}]+)/g)) for (const v of m[1].replace(/\w+\([^)]*\)+/g, "").matchAll(/(\d*\.?\d+)px/g)) if (!STEP.has(+v[1]) && +v[1] > 6) say(p, i, `${v[1]}px is not one of the nine distances`, m[0]);
  if (p.endsWith(".tsx")) for (const m of l.matchAll(/(?<![\w-])(?:gap|rowGap|columnGap|padding\w*)\s*:\s*(\d+(?:\.\d+)?|"[^"]*")(?=\s*[,}])/g)) for (const v of m[1].startsWith('"') ? [...m[1].matchAll(/([\d.]+)px/g)].map((x) => x[1]) : [m[1]]) if (!STEP.has(+v)) say(p, i, `${v} is not one of the nine distances`, m[0]);
  for (const m of l.matchAll(/<(?:U\.)?Icon [^>]*?size=\{(\d+)\}/g)) if (!ICON.has(+m[1])) say(p, i, `icon size ${m[1]} is not 12, 16, 20, 24, 32 or 40`, m[0]);
  for (const c of l.matchAll(/className="([^"]*)"/g)) for (const w of c[1].split(/\s+/)) { const g = w.match(/^-?(?:gap|gap-x|gap-y|p|px|py|pt|pb|pl|pr|m|mx|my|mt|mb|ml|mr)-([\d.]+|px|auto)$/); if (g && !TW.has(g[1])) say(p, i, `${w} produces no CSS here`, w); }
});
console.log(n ? `\n${n} to fix` : `clean: ${files.length} files`); process.exit(n ? 1 : 0);
