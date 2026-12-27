import { phone } from "./phone";

export type Clip = () => Promise<Blob | undefined>;

type Spoken = { text: string; sound: Promise<Blob | undefined> };

const accents = ["en-IN", "en-GB", "en-AU", "en"];

export const canSpeak =
  Boolean(phone?.speak) || "speechSynthesis" in window || "AudioContext" in window;

let desk: AudioContext | undefined;
let playing: AudioBufferSourceNode | undefined;
let session = 0;
let last = Promise.resolve();

function voiceFor() {
  const voices = speechSynthesis.getVoices();
  for (const accent of accents) {
    const voice = voices.find((v) => v.lang.replace("_", "-").startsWith(accent));
    if (voice) return voice;
  }
  return undefined;
}

function deviceVoice(text: string) {
  if (phone?.speak) return phone.speak(text);
  if (!("speechSynthesis" in window)) return;
  const line = new SpeechSynthesisUtterance(text);
  const voice = voiceFor();
  if (voice) line.voice = voice;
  line.lang = voice?.lang ?? "en-IN";
  speechSynthesis.speak(line);
}

async function play(clip: Blob, mine: number) {
  if (!desk) throw new Error("no sound");
  const buffer = await desk.decodeAudioData(await clip.arrayBuffer());
  if (mine !== session) return;
  const source = desk.createBufferSource();
  source.buffer = buffer;
  source.connect(desk.destination);
  playing = source;
  const ended = new Promise((done) => {
    source.onended = done;
  });
  source.start();
  await ended;
}

async function tell({ text, sound }: Spoken, mine: number) {
  if (mine !== session) return;
  try {
    const clip = await sound;
    if (clip && mine === session) await play(clip, mine);
  } catch {
    if (mine === session) deviceVoice(text);
  }
}

export function speak(text: string, clip: Clip) {
  const mine = session;
  const sound = clip();
  sound.catch(() => undefined);
  last = last.then(() => tell({ text, sound }, mine));
}

export function warmUp() {
  if (!("AudioContext" in window)) return;
  if ("audioSession" in navigator) (navigator.audioSession as { type: string }).type = "playback";
  desk ??= new AudioContext();
  void desk.resume();
}

export function hush() {
  session++;
  playing?.stop();
  playing = undefined;
  last = Promise.resolve();
  phone?.hush?.();
  if ("speechSynthesis" in window) speechSynthesis.cancel();
}
