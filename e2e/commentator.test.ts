import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from "bun:test";
import type { Member } from "./member";
import { Phone } from "./phone";
import { Stand } from "./stand";

setDefaultTimeout(90_000);

const model = process.env.SPEECH_MODEL_DIR ?? "";
const voice = process.env.COMMENTARY_VOICE_DIR ?? "";

const ears = `
  window.lengths = [];
  window.robot = [];
  speechSynthesis.speak = (line) => window.robot.push(line.text);
  const start = AudioBufferSourceNode.prototype.start;
  AudioBufferSourceNode.prototype.start = function () {
    window.lengths.push(this.buffer.duration);
    return start.call(this);
  };
`;

type Shared = { public_token: string };

let stand: Stand;
let scorer: Member;

describe.skipIf(!model || !voice)("the commentator", () => {
  beforeAll(async () => {
    stand = await Stand.open({ model });
    scorer = await stand.member("scorer@example.com", "Sam Rao");
  });
  afterAll(() => stand?.close());

  test("speaks each ball on the shared scorecard, never in the phone's voice", async () => {
    const match = await scorer.match(4);
    await scorer.send("PUT", `/matches/${match}/sharing`, { public: true });
    const { public_token } = await scorer.send<Shared>("GET", `/matches/${match}`);
    const pad = await Phone.open(stand.url, stand.dir, scorer);
    await pad.go(`/matches/${match}/score`);
    for (const step of ["Tigers won the toss", "Bat first", "Aarav", "Neel", "Sam"])
      await pad.tap(step);
    await pad.tap("Dot ball");
    await pad.tap("Good length, stumps");
    await pad.sees("All saved");

    const viewer = await Phone.open(stand.url, stand.dir);
    await viewer.view.cdp("Page.enable", {});
    await viewer.view.cdp("Page.addScriptToEvaluateOnNewDocument", { source: ears });
    await viewer.go(`/m/${public_token}`);
    await viewer.tap("Listen to commentary");
    const played = (count: number) =>
      viewer.until(`${count} clips played`, () =>
        viewer.view.evaluate<boolean>(`window.lengths.length >= ${count}`),
      );
    await played(1);
    await pad.tap("Four");
    await pad.tap("Midwicket");
    await pad.tap("Short, down leg");
    const began = Date.now();
    await played(2);
    console.log(`the four was heard after ${Date.now() - began} ms`);
    const lengths = await viewer.view.evaluate<number[]>("window.lengths");
    for (const length of lengths) expect(length).toBeGreaterThan(1.5);
    expect(await viewer.view.evaluate<string[]>("window.robot")).toEqual([]);
    await viewer.tap("Stop commentary");
    await viewer.sees("Listen to commentary");
  });
});
