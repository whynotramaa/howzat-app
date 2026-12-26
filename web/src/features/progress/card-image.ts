import type { Card } from "../../data/gen/stats";
import { firstName } from "../../lib/format";
import { t } from "../../strings.en";
import { faceOf } from "../../ui/brand";
import type { Holder } from "./living-card";

const width = 1080;
const height = 1600;
const edge = 80;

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
  for (let radius = 400; radius < 1000; radius += 60) {
    pen.beginPath();
    pen.arc(width / 2, 560, radius, 0, Math.PI * 2);
    pen.stroke();
  }
  pen.globalAlpha = 1;
  pen.drawImage(await picture(faceOf(holder.id)), (width - 680) / 2, 220, 680, 680);

  const write = (text: string, x: number, y: number, font: string, room = width - edge * 2) => {
    pen.font = font;
    pen.fillText(text, x, y, room);
  };
  pen.fillStyle = style.color;
  write("Howzat", edge, 130, `600 56px ${display}`);
  write(holder.minor ? firstName(holder.name) : holder.name, edge, 1130, `600 112px ${display}`);
  const line = [t.roles[holder.role], holder.minor ? "" : holder.academy].filter(Boolean);
  write(line.join(", "), edge, 1200, `500 44px ${sans}`);
  pen.fillRect(edge, 1270, width - edge * 2, 3);
  const column = (width - edge * 2) / 4;
  card.stats.slice(0, 4).forEach((stat, i) => {
    const x = edge + column * i;
    write(stat.text || t.common.unknownDash, x, 1390, `600 84px ${display}`, column - 20);
    write(t.card.short[stat.key] ?? stat.label, x, 1450, `500 38px ${sans}`, column - 20);
  });
  return new Promise((resolve, reject) =>
    canvas.toBlob((blob) => (blob ? resolve(blob) : reject(new Error("no image"))), "image/png"),
  );
}
