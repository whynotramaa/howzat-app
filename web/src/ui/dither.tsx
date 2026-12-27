import { type CSSProperties, useEffect, useState } from "react";

const high = 44;
const pad = 2;
const order = [
  [0, 8, 2, 10],
  [12, 4, 14, 6],
  [3, 11, 1, 9],
  [15, 7, 13, 5],
];
const drawn = new Map<string, { mask: string; ratio: number }>();

async function draw(text: string) {
  const known = drawn.get(text);
  if (known) return known;
  const family = getComputedStyle(document.documentElement).getPropertyValue("--font-display");
  const font = `600 ${high}px ${family}`;
  await document.fonts.load(font, text).catch(() => undefined);
  const canvas = document.createElement("canvas");
  const paint = canvas.getContext("2d", { willReadFrequently: true });
  if (!paint) return undefined;
  paint.font = font;
  canvas.width = Math.ceil(paint.measureText(text).width) + pad * 2;
  canvas.height = Math.ceil(high * 0.82);
  paint.font = font;
  paint.textBaseline = "alphabetic";
  paint.fillText(text, pad, canvas.height - pad * 2);
  const image = paint.getImageData(0, 0, canvas.width, canvas.height);
  for (let y = 0; y < canvas.height; y++)
    for (let x = 0; x < canvas.width; x++) {
      const at = (y * canvas.width + x) * 4 + 3;
      const shade = 0.95 - (y / canvas.height) * 0.75;
      const level = ((order[y % 4]?.[x % 4] ?? 0) + 0.5) / 16;
      image.data[at] = ((image.data[at] ?? 0) / 255) * shade > level ? 255 : 0;
    }
  paint.putImageData(image, 0, 0);
  const made = { mask: `url(${canvas.toDataURL()})`, ratio: canvas.width / canvas.height };
  drawn.set(text, made);
  return made;
}

export function Dither({ text }: { text: string }) {
  const [art, setArt] = useState(() => drawn.get(text));
  useEffect(() => {
    let here = true;
    void draw(text).then((made) => here && setArt(made));
    return () => {
      here = false;
    };
  }, [text]);
  return (
    art && (
      <span
        className="hz-dither"
        aria-hidden="true"
        style={{ "--mask": art.mask, "--ratio": art.ratio } as CSSProperties}
      />
    )
  );
}
