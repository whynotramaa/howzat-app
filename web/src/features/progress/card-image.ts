import type { Card } from "../../data/gen/stats";
import { firstName } from "../../lib/format";
import { t } from "../../strings.en";
import { faceOf } from "../../ui/brand";
import type { Holder } from "./living-card";

const width = 1600;
const height = 1000;
const edge = 80;
const portrait = 340;
const text = edge + portrait + 80;

function picture(source: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const image = new Image(640, 640);
    image.onload = () => resolve(image);
    image.onerror = reject;
    image.src = source;
  });
}

export async function drawCard(face: HTMLElement, holder: Holder, card: Card): Promise<Blob> {
  const style = getComputedStyle(face);
  const token = (name: string) => style.getPropertyValue(name).trim();
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const pen = canvas.getContext("2d");
  if (!pen) throw new Error("no canvas");
  const display = token("--font-display");
  const sans = token("--font-sans");
  await Promise.all([
    document.fonts.load(`600 80px ${display}`),
    document.fonts.load(`500 40px ${sans}`),
  ]);

  const ground = pen.createLinearGradient(0, 0, width * 0.4, height);
  ground.addColorStop(0, token("--lc-top"));
  ground.addColorStop(0.52, token("--lc-mid"));
  ground.addColorStop(1, token("--lc-end"));
  pen.fillStyle = ground;
  pen.fillRect(0, 0, width, height);

  pen.strokeStyle = style.color;
  pen.globalAlpha = 0.08;
  for (let radius = 230; radius < 1400; radius += 60) {
    pen.beginPath();
    pen.arc(edge + portrait / 2, 460, radius, 0, Math.PI * 2);
    pen.stroke();
  }
  pen.globalAlpha = 1;
  pen.drawImage(await picture(faceOf(holder.id)), edge, 290, portrait, portrait);

  const write = (words: string, x: number, y: number, font: string, room = width - edge - x) => {
    pen.font = font;
    pen.fillText(words, x, y, room);
  };
  pen.fillStyle = style.color;
  write("Howzat", edge, 150, `600 56px ${display}`);
  if (holder.academy && !holder.minor) {
    pen.textAlign = "right";
    write(holder.academy, width - edge, 150, `500 44px ${sans}`, width / 2);
    pen.textAlign = "left";
  }
  write(holder.minor ? firstName(holder.name) : holder.name, text, 380, `600 104px ${display}`);
  write(t.roles[holder.role] ?? "", text, 455, `500 44px ${sans}`);
  pen.fillRect(text, 510, width - edge - text, 3);
  const column = (width - edge - text) / 2;
  card.stats.slice(0, 4).forEach((stat, i) => {
    const x = text + column * (i % 2);
    const y = 625 + 180 * Math.floor(i / 2);
    write(stat.text || t.common.unknownDash, x, y, `600 88px ${display}`, column - 40);
    write(t.card.short[stat.key] ?? stat.label, x, y + 58, `500 38px ${sans}`, column - 40);
  });
  return new Promise((resolve, reject) =>
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("no image"))), "image/png"),
  );
}
