import { afterAll, beforeAll, expect, setDefaultTimeout, test } from "bun:test";
import type { Member } from "./member";
import { Phone } from "./phone";
import { Stand } from "./stand";

setDefaultTimeout(90_000);

type Seen = { live: { id: string; seq: number }; public_token: string };

let stand: Stand;
let scorer: Member;

const ears = `
  window.said = [];
  speechSynthesis.speak = (line) => window.said.push(line.text);
`;

beforeAll(async () => {
  stand = await Stand.open();
  scorer = await stand.member("scorer@example.com", "Sam Rao");
});
afterAll(() => stand.close());

test("a shared scorecard shows, colours and speaks each big ball", async () => {
  const match = await scorer.match(4);
  await scorer.send("PUT", `/matches/${match}/sharing`, { public: true });
  const { public_token } = await scorer.send<Seen>("GET", `/matches/${match}`);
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

  await pad.tap("Four");
  await pad.tap("Midwicket");
  await pad.tap("Short, down leg");
  await viewer.until("the four on the scorecard", () =>
    viewer.view.evaluate<boolean>('Boolean(document.querySelector(".hz-burst.four"))'),
  );
  const told: { kind: string; text: string }[] = await (
    await fetch(`${stand.url}/api/v1/public/matches/${public_token}/commentary`)
  ).json();
  const line = told.findLast((call) => call.kind === "four")?.text ?? "";
  expect(line).toContain("Aarav pulls it through midwicket");
  await viewer.sees(line);
  await viewer.until("the four spoken", () =>
    viewer.view.evaluate<boolean>(
      `window.said.includes(${JSON.stringify(`Sam D to Aarav S. ${line}`)})`,
    ),
  );
  expect(
    await viewer.view.evaluate<number>(
      'document.querySelectorAll(".hz-mark.m4, .hz-moment.four").length',
    ),
  ).toBe(2);

  await pad.tap("Undo");
  await viewer.until("the four taken back", () =>
    viewer.view.evaluate<boolean>(
      '!document.querySelector(".hz-mark.m4, .hz-moment.four, .hz-burst")',
    ),
  );
  await viewer.tap("Stop commentary");
  viewer.close();
  pad.close();
});
