import { readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

const [, , wasm, support, ...files] = process.argv;
await import(pathToFileURL(support).href);
const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(readFileSync(wasm), go.importObject);
go.run(instance);

const results = files.map((file) => {
  const { setup, events } = JSON.parse(readFileSync(file, "utf8"));
  const engine = globalThis.howzatEngine;
  const { id } = JSON.parse(engine.open(JSON.stringify({ setup, events: [] })));
  let last = "";
  for (const event of events) last = engine.append(id, JSON.stringify(event));
  return { last, history: engine.history(id) };
});
process.stdout.write(JSON.stringify(results), () => process.exit(0));
