import { paintBars } from "../lib/phone";

const root = document.documentElement;
const least = 1100;
const began = performance.now();
let done = () => {};

export const opened = new Promise<void>((resolve) => {
  done = resolve;
});

if ("opening" in root.dataset)
  paintBars(getComputedStyle(root).getPropertyValue("--brand-ground").trim());

export async function finishOpening() {
  const layer = document.getElementById("opening");
  if ("opening" in root.dataset) {
    const still = matchMedia("(prefers-reduced-motion: reduce)").matches;
    await new Promise((resolve) =>
      setTimeout(resolve, still ? 0 : least - (performance.now() - began)),
    );
    done();
    root.dataset.opening = "leaving";
    await Promise.all(layer?.getAnimations().map((leaving) => leaving.finished) ?? []);
    delete root.dataset.opening;
  }
  done();
  layer?.remove();
}
