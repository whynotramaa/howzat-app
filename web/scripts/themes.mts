import { writeFileSync } from "node:fs";
import { ACCENTS, accentIn, accentVars, contrast, neutral } from "../src/ui/theme.ts";
const line = (v: Record<string, string>) => Object.entries(v).map(([k, x]) => `${k}: ${x};`).join(" ");
let css = `/* Written by \`npm run themes\` from src/ui/theme.ts. Change the accents there. */\n:root, [data-theme="lights"] { ${line(neutral("lights"))} }\n[data-theme="day"] { ${line(neutral("day"))} }\n`, worst = 99;
for (const a of ACCENTS) {
  for (const m of ["lights", "day"] as const) { const n = neutral(m), v = accentIn(m, a), g = [n["--canvas"]!, n["--s1"]!, n["--s2"]!]; const low = (c: string) => Math.min(...g.map((x) => contrast(c, x))); const r = { ink3: low(n["--ink3"]!), good: low(n["--good"]!), accent: low(v["--accent-text"]!), live: low(v["--live"]!), warn: low(v["--warn"]!), onAccent: contrast(v["--on-accent"]!, v["--accent"]!), onLive: contrast(v["--on-live"]!, v["--live"]!) }; const mark = low(v["--mark"]!);
    worst = Math.min(worst, ...Object.values(r)); if (mark < 3) worst = 0; console.log(a.id.padEnd(8), m.padEnd(7), Object.entries(r).map(([k, c]) => `${k} ${c.toFixed(2)}`).join("  "), ` mark ${mark.toFixed(2)}`); }
  css += `${a.id === "amber" ? ":root, " : ""}[data-accent="${a.id}"] { ${line(accentVars(a))} }\n`;
}
console.log("lowest text contrast", worst.toFixed(2)); if (worst < 4.5) process.exit(1);
writeFileSync("src/ui/themes.css", css);
