import {
  crestColors,
  crestMotifs,
  crestPatterns,
  crestShapes,
  letterSizes,
} from "../src/ui/crests";
import { markPath, wordPath } from "../src/ui/logo";

const listed = (paths: Record<string, string>) =>
  Object.entries(paths).map(([name, path]) => ({ name, path }));

const art = {
  shapes: Object.entries(crestShapes).map(([name, { at, ...shape }]) => {
    const [, x, y, scale] = at.match(/translate\((\S+) (\S+)\) scale\((\S+)\)/) ?? [];
    return { name, ...shape, at: [Number(x), Number(y), Number(scale)] };
  }),
  patterns: listed(crestPatterns),
  motifs: listed(crestMotifs),
  colors: crestColors,
  letters: letterSizes,
  mark: markPath,
  word: wordPath,
};

await Bun.write(
  new URL("../../server/internal/share/art.json", import.meta.url),
  `${JSON.stringify(art)}\n`,
);
