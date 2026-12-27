import { mkdir, mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { basename, dirname, join } from "node:path";

const source = join(import.meta.dir, "../../design/avatars");
const work = await mkdtemp(join(tmpdir(), "faces-"));
await Bun.$`python3 -B ${join(source, "make.py")} ${work}/svg`;

const view = new Bun.WebView({
  width: 320,
  height: 320,
  dataStore: { directory: join(work, "browser") },
  backend: { type: "chrome", url: false, argv: ["--no-sandbox"] },
});
await view.navigate("data:text/html,<title>faces</title>");

const drawings = [...new Bun.Glob("*/*.svg").scanSync(join(work, "svg"))].sort();
let total = 0;
for (const path of drawings) {
  const drawing = Buffer.from(await Bun.file(join(work, "svg", path)).bytes()).toString("base64");
  const picture = await view.evaluate<string>(`(async () => {
    const image = new Image();
    image.src = "data:image/svg+xml;base64,${drawing}";
    await image.decode();
    const canvas = document.createElement("canvas");
    canvas.width = canvas.height = 320;
    canvas.getContext("2d").drawImage(image, 0, 0, 320, 320);
    return canvas.toDataURL("image/webp", 0.82).split(",")[1];
  })()`);
  const target = join(source, "art", dirname(path), `${basename(path, ".svg")}.webp`);
  const bytes = Buffer.from(picture, "base64");
  await mkdir(dirname(target), { recursive: true });
  await Bun.write(target, bytes);
  total += bytes.length;
}
view.close();
await rm(work, { recursive: true });
console.log(`${drawings.length} faces, ${Math.round(total / 1024)} KB`);
