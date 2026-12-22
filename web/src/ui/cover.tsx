import { useEffect, useRef, type CSSProperties, type ReactNode } from "react";

const B = [0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5];
const hash = (s: string) => [...s].reduce((a, c) => Math.imul(a ^ c.charCodeAt(0), 16777619) >>> 0, 2166136261);
/** A picture made from an ID, for anything that has no photo yet. Two hues, four shapes, one dither. With `src` it sits behind the photo until that loads. */
export function Cover({ seed, src, alt = "", ratio = 16 / 9, hue, children, className, style }: { seed: string; src?: string; alt?: string; ratio?: number | "fill"; hue?: number; children?: ReactNode; className?: string; style?: CSSProperties }) {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const c = ref.current!, g = c.getContext("2d")!, h0 = hash(seed), W = Math.max(24, Math.min(400, Math.round(c.clientWidth / 2))) || 160, H = Math.round(W / (ratio === "fill" ? 1 : ratio)); c.width = W; c.height = H;
    const hu = hue ?? h0 % 360, col = (l: number, ch: number, h: number) => { g.fillStyle = `oklch(${l} ${ch} ${h})`; g.fillRect(0, 0, 1, 1); return [...g.getImageData(0, 0, 1, 1).data]; };
    const ramp = [col(0.2, 0.05, hu + 30), col(0.36, 0.1, hu + 16), col(0.55, 0.15, hu), col(0.74, 0.15, hu - 18), col(0.9, 0.09, hu - 34)]; const k = (h0 >> 9) % 4, a = ((h0 >> 4) % 100) / 100, b = ((h0 >> 13) % 100) / 100; const im = g.createImageData(W, H);
    for (let y = 0; y < H; y++) for (let x = 0; x < W; x++) {
      const u = x / W, v = y / H, r = Math.hypot((u - 0.2 - a * 0.6) * (W / H), v - 0.2 - b * 0.7); let f = k === 0 ? 1.05 - r * 1.1 : k === 1 ? Math.abs(Math.sin((u * (1.2 + a) + v * (0.6 + b)) * 4.4 + a * 6)) * 0.8 + (1 - v) * 0.2 : k === 2 ? (Math.sin(r * 15 + b * 6) * 0.5 + 0.5) * (1 - r * 0.5) + 0.05 : v * 0.75 + Math.sin(u * 5 + a * 7) * 0.2 + Math.sin(u * 11 + b * 5) * 0.07;
      f = Math.max(0, Math.min(0.999, f)) * 4; const i = Math.floor(f), t = f - i > (B[(y % 4) * 4 + (x % 4)]! + 0.5) / 16 ? 1 : 0; const q = ramp[Math.min(4, i + t)]!; im.data.set([q[0]!, q[1]!, q[2]!, 255], (y * W + x) * 4);
    }
    g.putImageData(im, 0, 0);
  }, [seed, ratio, hue]);
  return <div className={`cover ${className ?? ""}`} style={{ ...(ratio === "fill" ? { position: "absolute", inset: 0 } : { aspectRatio: ratio }), ...style }} role={alt && !src ? "img" : undefined} aria-label={src ? undefined : alt || undefined}><canvas ref={ref} aria-hidden />{src && <img src={src} alt={alt} loading="lazy" onLoad={(e) => { e.currentTarget.dataset.on = ""; }} />}{children}</div>;
}
