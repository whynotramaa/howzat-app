import { phone } from "./phone";

const accents = ["en-IN", "en-GB", "en-AU", "en"];

export const canSpeak = Boolean(phone?.speak) || "speechSynthesis" in window;

function voiceFor() {
  const voices = speechSynthesis.getVoices();
  for (const accent of accents) {
    const voice = voices.find((v) => v.lang.replace("_", "-").startsWith(accent));
    if (voice) return voice;
  }
  return undefined;
}

export function speak(text: string) {
  if (phone?.speak) return phone.speak(text);
  const line = new SpeechSynthesisUtterance(text);
  const voice = voiceFor();
  if (voice) line.voice = voice;
  line.lang = voice?.lang ?? "en-IN";
  speechSynthesis.speak(line);
}

export function hush() {
  if (phone?.hush) return phone.hush();
  if (canSpeak) speechSynthesis.cancel();
}
