import { useEffect, useRef } from "react";

const B = [0, 32, 8, 40, 2, 34, 10, 42, 48, 16, 56, 24, 50, 18, 58, 26, 12, 44, 4, 36, 14, 46, 6, 38, 60, 28, 52, 20, 62, 30, 54, 22, 3, 35, 11, 43, 1, 33, 9, 41, 51, 19, 59, 27, 49, 17, 57, 25, 15, 47, 7, 39, 13, 45, 5, 37, 63, 31, 55, 23, 61, 29, 53, 21];

/** Floodlight falling from the top of the screen, drawn with an ordered dither so it never bands. One per screen. */
export function Glow({ tone = "var(--accent)", height = 320, strength = 0.42, px = 2, beams = true, day: dayK = 0.55 }: { tone?: string; height?: number; strength?: number; px?: number; beams?: boolean; day?: number }) {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const c = ref.current!, draw = () => {
      const w = Math.max(8, Math.ceil(c.clientWidth / px)), h = Math.ceil(height / px); c.width = w; c.height = h; const g = c.getContext("2d", { willReadFrequently: true })!;
      const base = getComputedStyle(c).color, rgb = (css: string) => { g.fillStyle = base; g.fillStyle = css; g.fillRect(0, 0, 1, 1); return g.getImageData(0, 0, 1, 1).data; };
      const hot = rgb(`color-mix(in oklab, ${base}, white 38%)`), far = rgb(`oklch(from ${base} calc(l * 0.9) c calc(h - 26))`); g.clearRect(0, 0, w, h); const im = g.createImageData(w, h), d = im.data; const day = !!c.closest('[data-theme="day"]'); const s = strength * (day ? dayK : 1), L = strength < 0.2 ? 150 : 22;
      for (let y = 0; y < h; y++) for (let x = 0; x < w; x++) {
        const u = x / w, v = y / h, k = w / h; let a = Math.exp(-(((u - 0.5) * k) ** 2 * 1.1 + v * v * 5.2)) * 0.62;
        if (beams) for (const [ox, dir] of [[0.08, 0.62], [0.92, -0.62]] as const) { const cx = ox + dir * v * 0.72, wd = 0.045 + v * 0.3; a += Math.exp(-(((u - cx) / wd) ** 2)) * (1 - v) ** 1.7 * 0.5; }
        a *= (1 - v) ** 1.15 * s; const o = (y * w + x) * 4, t = Math.min(1, a / (s * 0.62)); for (let k = 0; k < 3; k++) d[o + k] = far[k]! + (hot[k]! - far[k]!) * t; const q = a * L, f = Math.floor(q); d[o + 3] = ((f + (q - f > (B[(y % 8) * 8 + (x % 8)]! + 0.5) / 64 ? 1 : 0)) / L) * 255;
      }
      g.putImageData(im, 0, 0);
    };
    draw(); const ro = new ResizeObserver(draw); ro.observe(c); const mo = new MutationObserver(draw); mo.observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme", "data-accent", "style"] }); return () => { ro.disconnect(); mo.disconnect(); };
  }, [tone, height, strength, px, beams, dayK]);
  return <canvas ref={ref} className="glow" aria-hidden style={{ height, color: tone }} />;
}
/** The ground every screen stands on: neutral, with a little light at the top. Quiet enough that you only notice it when it goes. */
export const Wash = ({ height = 380 }: { height?: number }) => <Glow tone="var(--wash)" height={height} strength={0.115} day={5} beams={false} />;
