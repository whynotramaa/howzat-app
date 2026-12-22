import { useEffect, useRef, useState } from "react";
import { AnimatePresence, useMotionValue, useTransform, type MotionValue } from "motion/react";
import * as m from "motion/react-m";
import { Lock, Mic, Pause, Play } from "runeicons-react";
import { Icon } from "./icons";
import { T, clamp, haptic, startDrag } from "./motion";

const hash = (s: string) => [...s].reduce((a, c) => Math.imul(a ^ c.charCodeAt(0), 16777619) >>> 0, 2166136261);
/** Hold to talk, slide up to lock, release to send. `level` is the microphone's loudness from 0 to 1. */
export function VoiceRecorder({ level, onDone, onStart, max = 30 }: { level: MotionValue<number>; onDone: (seconds: number) => void; onStart?: () => void; max?: number }) {
  const [mode, setMode] = useState<"idle" | "rec" | "lock">("idle"); const [sec, setSec] = useState(0); const t0 = useRef(0), pull = useMotionValue(0); const ring = useTransform(level, (v) => 1 + v * 0.2); const ring2 = useTransform(level, (v) => 1 + v * 0.42); const live = useRef(mode); live.current = mode; const arrow = useTransform(pull, [-70, 0], [1, 0.5]);
  const stop = () => { if (live.current === "idle") return; const s = Math.min(max, (performance.now() - t0.current) / 1000); live.current = "idle"; setMode("idle"); setSec(0); haptic([8, 30, 8]); if (s >= 0.6) onDone(s); };
  useEffect(() => { if (mode === "idle") return; const i = setInterval(() => { const s = (performance.now() - t0.current) / 1000; setSec(s); if (s >= max) stop(); }, 100); return () => clearInterval(i); }, [mode === "idle"]);
  const begin = () => { t0.current = performance.now(); setSec(0); setMode("rec"); haptic(14); onStart?.(); }; const rec = mode !== "idle", late = sec >= max - 5;
  return (
    <div className="grid justify-items-center gap-4 select-none">
      <div style={{ height: 40 }} className="grid place-items-center"><AnimatePresence mode="popLayout" initial={false}>
        {mode === "rec" ? <m.span key="lock" className="badge" data-tone="neutral" style={{ y: pull, opacity: arrow }} initial={{ opacity: 0 }} exit={{ opacity: 0 }}><Icon of={Lock} size={16} />Slide up to lock</m.span> : mode === "lock" ? <m.span key="on" className="badge" data-tone="accent" initial={{ opacity: 0, scale: 0.9 }} animate={{ opacity: 1, scale: 1 }} exit={{ opacity: 0 }} transition={T.pop}><Icon of={Lock} size={16} />Locked. Tap to finish</m.span> : null}
      </AnimatePresence></div>
      <button type="button" className="rec-halo" data-rec={rec || undefined} aria-label={rec ? "Recording. Release or press to finish" : "Hold to record a note"} aria-pressed={rec} onContextMenu={(e) => e.preventDefault()}
        onKeyDown={(e) => { if ((e.key === " " || e.key === "Enter") && !e.repeat) { e.preventDefault(); rec ? stop() : (begin(), setMode("lock")); } }}
        onPointerDown={(e) => { if (mode === "lock") return stop(); begin(); startDrag(e, { move: (d) => { pull.set(clamp(d.dy, -70, 0)); if (d.dy < -64 && live.current === "rec") { setMode("lock"); haptic(16); } }, end: () => { pull.set(0); if (live.current === "rec") stop(); } }); }}>
        {rec && <><m.i className="absolute" style={{ width: 116, height: 116, borderRadius: 99, background: "color-mix(in oklab, var(--live) 14%, transparent)", scale: ring2 }} /><m.i className="absolute" style={{ width: 116, height: 116, borderRadius: 99, background: "color-mix(in oklab, var(--live) 24%, transparent)", scale: ring }} /></>}
        <svg className="absolute" width="156" height="156" viewBox="0 0 156 156" aria-hidden style={{ transform: "rotate(-90deg)" }}><circle cx="78" cy="78" r="75" fill="none" stroke="var(--line)" strokeWidth="3" /><circle cx="78" cy="78" r="75" fill="none" stroke={late ? "var(--warn)" : "var(--ink)"} strokeWidth="3" strokeLinecap="round" strokeDasharray="471.200" strokeDashoffset={471.2 * (1 - (rec ? sec / max : 0))} style={{ transition: "stroke-dashoffset 100ms linear" }} opacity={rec ? 1 : 0} /></svg>
        <m.span className="rec-core relative" style={{ transition: "background-color 180ms ease" }} animate={{ scale: rec ? 0.84 : 1, borderRadius: mode === "lock" ? 34 : 999 }} transition={T.pop}><Icon of={Mic} size={40} /></m.span>
      </button>
      <p className="text-center" aria-live="polite" style={{ height: 48 }}>{rec ? <><b className="num font-semibold text-heading block">0:{String(Math.floor(sec)).padStart(2, "0")}</b><span className={late ? "text-warn" : "text-ink2"}>{late ? `Stops in ${Math.max(0, Math.ceil(max - sec))}` : "Say the skill, then what to fix"}</span></> : <><b className="font-medium block">Hold to talk</b><span className="text-ink2">Say the skill, then what to fix</span></>}</p>
    </div>
  );
}

const peaks = (seed: string, n: number) => { let h = hash(seed); return Array.from({ length: n }, (_, i) => { h = (h * 1103515245 + 12345) & 0x7fffffff; return 0.22 + 0.78 * Math.abs(Math.sin(i * 0.55 + (h % 100) / 60)) * (0.45 + (h % 55) / 100); }); };
/** Scrub anywhere on the wave. Pass `src` for a real clip; without one it runs on its own clock. */
export function NotePlayer({ id, seconds, src, label }: { id: string; seconds: number; src?: string; label: string }) {
  const [on, setOn] = useState(false), [at, setAt] = useState(0); const audio = useRef<HTMLAudioElement>(null); const p = useRef(peaks(id, 38)).current;
  useEffect(() => { if (!on) return; if (src) void audio.current?.play(); let raf = 0, last = performance.now(); const tick = (n: number) => { setAt((a) => { const v = src ? audio.current!.currentTime : a + (n - last) / 1000; if (v >= seconds) { setOn(false); return 0; } return v; }); last = n; raf = requestAnimationFrame(tick); }; raf = requestAnimationFrame(tick); return () => { cancelAnimationFrame(raf); audio.current?.pause(); }; }, [on]);
  const seek = (e: { clientX: number }, el: HTMLElement) => { const r = el.getBoundingClientRect(), v = clamp((e.clientX - r.x) / r.width, 0, 0.995) * seconds; setAt(v); if (audio.current) audio.current.currentTime = v; };
  return <div className="flex items-center gap-3">{src && <audio ref={audio} src={src} preload="none" />}<m.button type="button" className="round" style={{ background: "var(--ink)", color: "var(--canvas)", transition: "none" }} whileTap={{ scale: 0.93 }} transition={T.press} aria-label={on ? `Pause ${label}` : `Play ${label}`} onClick={() => setOn(!on)}><Icon of={on ? Pause : Play} size={20} /></m.button><div className="wave flex-1" style={{ touchAction: "none", cursor: "pointer" }} onPointerDown={(e) => { const el = e.currentTarget; seek(e, el); startDrag(e, { move: (d) => seek({ clientX: d.x }, el), end: () => undefined }); }} aria-hidden>{p.map((h, i) => <i key={i} data-on={i / p.length < at / seconds || undefined} style={{ height: `${h * 100}%` }} />)}</div><span className="num text-ink2" style={{ width: 36, textAlign: "right" }}>0:{String(Math.round(on || at ? seconds - at : seconds)).padStart(2, "0")}</span></div>;
}

