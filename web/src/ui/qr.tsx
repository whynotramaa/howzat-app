import { useMemo } from "react";
/** A real QR encoder: byte mode, level M, versions 1 to 6. Long enough for a payment link or an invite. */
const EC = [[10, 1, 16], [16, 1, 28], [26, 1, 44], [18, 2, 32], [24, 2, 43], [16, 4, 27]] as const;
const EXP = new Uint8Array(512), LOG = new Uint8Array(256); for (let i = 0, x = 1; i < 255; i++) { EXP[i] = EXP[i + 255] = x; LOG[x] = i; x <<= 1; if (x & 256) x ^= 285; }
const rs = (d: number[], n: number) => { let g = [1]; for (let i = 0; i < n; i++) g = [...g, 0].map((c, k) => c ^ (k && g[k - 1] ? EXP[LOG[g[k - 1]!]! + i]! : 0)); const r = [...d, ...Array<number>(n).fill(0)]; for (let i = 0; i < d.length; i++) { const f = r[i]!; if (f) g.forEach((c, k) => { if (c) r[i + k]! ^= EXP[LOG[c]! + LOG[f]!]!; }); } return r.slice(d.length); };
export function qr(text: string): boolean[][] {
  const by = [...new TextEncoder().encode(text)], v = EC.findIndex(([, b, k]) => by.length + 2 <= b * k); if (v < 0) throw new Error("Too long for this QR code"); const [ec, bl, dk] = EC[v]!, cap = bl * dk, S = 21 + v * 4;
  const bits: number[] = []; const put = (x: number, n: number) => { for (let i = n - 1; i >= 0; i--) bits.push((x >> i) & 1); }; put(4, 4); put(by.length, 8); by.forEach((b) => put(b, 8)); put(0, Math.min(4, cap * 8 - bits.length)); while (bits.length % 8) bits.push(0);
  const data: number[] = []; for (let i = 0; i < bits.length; i += 8) data.push(parseInt(bits.slice(i, i + 8).join(""), 2)); for (let p = 0; data.length < cap; p++) data.push(p % 2 ? 17 : 236);
  const blocks = Array.from({ length: bl }, (_, i) => data.slice(i * dk, (i + 1) * dk)), ecs = blocks.map((b) => rs(b, ec)); const out: number[] = []; for (let i = 0; i < dk; i++) blocks.forEach((b) => out.push(b[i]!)); for (let i = 0; i < ec; i++) ecs.forEach((b) => out.push(b[i]!));
  const M = Array.from({ length: S }, () => Array<boolean | null>(S).fill(null)); const set = (r: number, c: number, on: boolean) => { if (r >= 0 && c >= 0 && r < S && c < S) M[r]![c] = on; };
  for (const [R, C] of [[0, 0], [0, S - 7], [S - 7, 0]] as const) for (let r = -1; r < 8; r++) for (let c = -1; c < 8; c++) set(R + r, C + c, r >= 0 && r < 7 && c >= 0 && c < 7 && (r % 6 === 0 || c % 6 === 0 || (r > 1 && r < 5 && c > 1 && c < 5)));
  if (v) for (let r = -2; r < 3; r++) for (let c = -2; c < 3; c++) set(S - 7 + r, S - 7 + c, Math.max(Math.abs(r), Math.abs(c)) !== 1);
  for (let i = 8; i < S - 8; i++) { set(6, i, i % 2 === 0); set(i, 6, i % 2 === 0); }
  const fmt = 0b101010000010010; for (let i = 0; i < 15; i++) { const b = !!((fmt >> i) & 1); if (i < 6) set(i, 8, b); else if (i < 8) set(i + 1, 8, b); else set(S - 15 + i, 8, b); if (i < 8) set(8, S - 1 - i, b); else if (i < 9) set(8, 7, b); else set(8, 14 - i, b); } set(S - 8, 8, true);
  let k = 0, up = true; for (let c = S - 1; c > 0; c -= 2) { if (c === 6) c--; for (let j = 0; j < S; j++) { const r = up ? S - 1 - j : j; for (const q of [c, c - 1]) if (M[r]![q] === null) { const bit = k < out.length * 8 ? (out[k >> 3]! >> (7 - (k & 7))) & 1 : 0; k++; M[r]![q] = !!bit !== ((r + q) % 2 === 0); } } up = !up; }
  return M as boolean[][];
}
export function QrView({ value, size = 200, label }: { value: string; size?: number; label: string }) {
  const m = useMemo(() => qr(value), [value]), n = m.length; const eye = (r: number, c: number) => (r < 7 && (c < 7 || c >= n - 7)) || (r >= n - 7 && c < 7); const d = m.flatMap((row, r) => row.map((on, c) => (on && !eye(r, c) ? `M${c + 0.5} ${r}a.5 .5 0 0 1 0 1a.5 .5 0 0 1 0-1` : ""))).join("");
  return <div className="qr" style={{ width: size }} role="img" aria-label={label}><svg viewBox={`-2 -2 ${n + 4} ${n + 4}`} width="100%"><path d={d} fill="#0b0b0c" />{[[0, 0], [n - 7, 0], [0, n - 7]].map(([x, y]) => <g key={`${x}${y}`} fill="#0b0b0c"><path fillRule="evenodd" d={`M${x! + 2} ${y}h3a2 2 0 0 1 2 2v3a2 2 0 0 1-2 2h-3a2 2 0 0 1-2-2v-3a2 2 0 0 1 2-2zM${x! + 2} ${y! + 1}a1 1 0 0 0-1 1v3a1 1 0 0 0 1 1h3a1 1 0 0 0 1-1v-3a1 1 0 0 0-1-1z`} /><rect x={x! + 2} y={y! + 2} width="3" height="3" rx="0.9" /></g>)}</svg></div>;
}
