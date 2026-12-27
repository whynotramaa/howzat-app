import { join } from "node:path";
import { brotliCompressSync, constants, gzipSync } from "node:zlib";

const dist = join(import.meta.dir, "../dist");
const kb = 1024;
const sizes = new Map<string, number>();

for (const path of new Bun.Glob("**/*.{js,css,html,svg,wasm,webmanifest}").scanSync(dist)) {
  const file = join(dist, path);
  const bytes = await Bun.file(file).bytes();
  const small = brotliCompressSync(bytes, {
    params: {
      [constants.BROTLI_PARAM_QUALITY]: 11,
      [constants.BROTLI_PARAM_SIZE_HINT]: bytes.length,
    },
  });
  await Bun.write(`${file}.br`, small);
  await Bun.write(`${file}.gz`, gzipSync(bytes, { level: 9 }));
  sizes.set(path, small.length);
}

const page = await Bun.file(join(dist, "index.html")).text();
const total = (paths: string[]) => paths.reduce((sum, path) => sum + (sizes.get(path) ?? 0), 0);
const budgets = [
  {
    name: "First load JavaScript",
    size: total([...page.matchAll(/"\/(assets\/[^"]+\.js)"/g)].map(([, path]) => path ?? "")),
    most: 250 * kb,
  },
  {
    name: "Rules engine",
    size: total([...sizes.keys()].filter((path) => path.endsWith(".wasm"))),
    most: 1536 * kb,
  },
];
for (const { name, size, most } of budgets) {
  console.log(`${name}: ${Math.round(size / kb)} KB of ${most / kb} KB compressed`);
  if (size > most) process.exitCode = 1;
}
