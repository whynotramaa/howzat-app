import { useEffect, useRef, useState } from "react";

export const longest = 30_000;
export const warnAt = 25_000;
const shortest = 700;
const kinds = ["audio/webm;codecs=opus", "audio/mp4", "audio/ogg;codecs=opus"];
const bars = 24;

export type Recording = { blob: Blob; ms: number; at: string };
export type Trouble = "" | "blocked" | "missing" | "short";

type Session = {
  recorder: MediaRecorder;
  stream: MediaStream;
  sound: AudioContext;
  started: number;
  wanted: boolean;
};

export function useRecorder(onClip: (clip: Recording) => void) {
  const session = useRef<Session>(null);
  const pressed = useRef(false);
  const [on, setOn] = useState(false);
  const [elapsed, setElapsed] = useState(0);
  const [levels, setLevels] = useState<number[]>(() => Array(bars).fill(0));
  const [trouble, setTrouble] = useState<Trouble>("");
  const give = useRef(onClip);
  give.current = onClip;

  const close = (keep: boolean) => {
    pressed.current = false;
    const now = session.current;
    if (!now || now.recorder.state === "inactive") return;
    now.wanted = keep;
    now.recorder.stop();
  };

  const start = async () => {
    if (session.current) return;
    pressed.current = true;
    setTrouble("");
    if (!navigator.mediaDevices || !("MediaRecorder" in window)) {
      setTrouble("missing");
      return;
    }
    let stream: MediaStream;
    try {
      stream = await navigator.mediaDevices.getUserMedia({
        audio: { channelCount: 1, noiseSuppression: true, echoCancellation: true },
      });
    } catch (error) {
      const denied = error instanceof DOMException && error.name === "NotAllowedError";
      setTrouble(denied ? "blocked" : "missing");
      return;
    }
    const mimeType = kinds.find((kind) => MediaRecorder.isTypeSupported(kind));
    const recorder = new MediaRecorder(stream, { mimeType, audioBitsPerSecond: 32_000 });
    const sound = new AudioContext();
    const analyser = sound.createAnalyser();
    analyser.fftSize = 512;
    sound.createMediaStreamSource(stream).connect(analyser);
    const now: Session = { recorder, stream, sound, started: Date.now(), wanted: false };
    session.current = now;
    const chunks: Blob[] = [];
    recorder.ondataavailable = (event) => chunks.push(event.data);

    const wave = new Uint8Array(analyser.fftSize);
    const ticker = setInterval(() => {
      const ms = Date.now() - now.started;
      analyser.getByteTimeDomainData(wave);
      const loud = Math.max(...wave.map((x) => Math.abs(x - 128))) / 128;
      setLevels((old) => [...old.slice(1), Math.min(1, loud * 2)]);
      setElapsed(ms);
      if (ms >= longest) close(true);
    }, 80);

    recorder.onstop = () => {
      clearInterval(ticker);
      for (const track of stream.getTracks()) track.stop();
      void sound.close();
      session.current = null;
      setOn(false);
      setElapsed(0);
      setLevels(Array(bars).fill(0));
      const ms = Math.min(longest, Date.now() - now.started);
      if (!now.wanted) return;
      if (ms < shortest) {
        setTrouble("short");
        return;
      }
      const type = (recorder.mimeType || mimeType || "audio/webm").split(";")[0];
      give.current({
        blob: new Blob(chunks, { type }),
        ms,
        at: new Date(now.started).toISOString(),
      });
    };
    recorder.start();
    setOn(true);
    if (!pressed.current) close(false);
  };

  useEffect(
    () => () => {
      pressed.current = false;
      const now = session.current;
      if (now && now.recorder.state !== "inactive") now.recorder.stop();
    },
    [],
  );

  return { on, elapsed, levels, trouble, start, stop: () => close(true), drop: () => close(false) };
}
