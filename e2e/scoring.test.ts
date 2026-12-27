import { afterAll, beforeAll, expect, setDefaultTimeout, test } from "bun:test";
import type { Member } from "./member";
import { Phone } from "./phone";
import { Stand } from "./stand";

setDefaultTimeout(120_000);

type Seen = {
  public_token: string;
  live: {
    seq: number;
    snapshot: { state: { innings: { runs: number; balls: number }[] } };
  };
};
type Pitched = { length?: number; line?: number; spot_x?: number };
type Row = { event: { id: string; seq: number } };

let stand: Stand;
let scorer: Member;

beforeAll(async () => {
  stand = await Stand.open();
  scorer = await stand.member("scorer@example.com", "Meera Pillai");
});
afterAll(() => stand.close());

async function start(match: string, zones = "off", pitches = "off"): Promise<Phone> {
  const phone = await Phone.open(stand.url, stand.dir, scorer);
  await phone.go("/");
  await phone.installed();
  await phone.view.evaluate(`localStorage.setItem("howzat-zones", "${zones}")`);
  await phone.view.evaluate(`localStorage.setItem("howzat-pitch", "${pitches}")`);
  await phone.go(`/matches/${match}/score`);
  await phone.tap("Tigers won the toss");
  await phone.tap("Bat first");
  await phone.tap("Aarav");
  await phone.tap("Neel");
  await phone.tap("Sam");
  await phone.sees("All saved");
  await phone.kept(`["me"]`);
  return phone;
}

const innings = async (match: string) =>
  (await scorer.send<Seen>("GET", `/matches/${match}`)).live.snapshot.state.innings[0];

const history = (match: string) => scorer.send<Row[]>("GET", `/matches/${match}/history`);

test("five overs scored offline survive a restart and arrive once", async () => {
  const match = await scorer.match(6);
  let phone = await start(match);
  const before = (await history(match)).length;
  await stand.sleep();

  const over = ["1 run", "Dot ball", "Four", "2 runs", "Dot ball", "1 run"];
  for (let i = 0; i < 5; i++) {
    for (const ball of over) await phone.tap(ball);
    await phone.tap(["Leo", "Ayaan", "Sam"][i % 3] as string);
    if (i === 2) {
      phone.close();
      phone = await Phone.open(stand.url, stand.dir);
      await phone.go(`/matches/${match}/score`);
    }
  }
  await stand.wake();
  await phone.sees("All saved");

  expect(await innings(match)).toMatchObject({ runs: 40, balls: 30 });
  const rows = await history(match);
  expect(rows.length).toBe(before + 35);
  expect(new Set(rows.map((r) => r.event.id)).size).toBe(rows.length);
  expect(rows.map((r) => r.event.seq).toSorted((a, b) => a - b)).toEqual(rows.map((_, i) => i + 1));
  phone.close();
});

test("players to choose from sit four to a row, face above name", async () => {
  const match = await scorer.match(2);
  const phone = await Phone.open(stand.url, stand.dir, scorer);
  await phone.go(`/matches/${match}/score`);
  await phone.tap("Tigers won the toss");
  await phone.tap("Bat first");
  await phone.sees("Aarav");
  const laid = await phone.view.evaluate<{ across: number; stacked: boolean }>(`(() => {
    const picker = document.querySelector("fieldset.hz-who");
    const key = picker.querySelector("button:last-child");
    const [face, name] = [...key.children].map((node) => node.getBoundingClientRect());
    return {
      across: Math.floor(picker.clientWidth / key.clientWidth),
      stacked: face.bottom <= name.top,
    };
  })()`);
  expect(laid).toEqual({ across: 4, stacked: true });
  phone.close();
});

test("a substitute comes on, bowls and shows on the scorecard", async () => {
  const match = await scorer.match(4, ["Luka Pinto"]);
  const phone = await start(match);
  for (let i = 0; i < 6; i++) await phone.tap("Dot ball");
  await phone.tap("Scoring tools");
  await phone.tap("Substitute");
  await phone.tap("Falcons");
  await phone.tap("Ayaan");
  await phone.tap("Luka");
  await phone.tap("Luka");
  await phone.tap("Four");
  await phone.sees("All saved");
  await phone.go(`/matches/${match}`);
  await phone.sees("Luka Pinto on for Ayaan Mir");
  phone.close();
});

test("shots, a dropped catch and a quick wicket reach the scorecard", async () => {
  const match = await scorer.match(4);
  const phone = await start(match, "on");
  await phone.tap("Four");
  await phone.tap("Cover");
  await phone.tap("Scoring tools");
  await phone.tap("Misfield");
  await phone.tap("Ayaan");
  await phone.tap("Other");
  await phone.tap("5");
  await phone.tap("Stop asking where the ball went");
  await phone.tap("Bye and runs");
  await phone.tap("2");
  await phone.tap("Bowled");
  await phone.sees("Who is in next?");
  await phone.until("the wicket saved", async () => (await innings(match))?.balls === 4);
  const row = (await history(match)).map((r) => (r as Row & { text: string }).text);
  expect(row).toContain("Aarav Shah dropped by Ayaan Mir");
  expect(await innings(match)).toMatchObject({ runs: 11, balls: 4 });
  await phone.go(`/matches/${match}`);
  await phone.sees("Tigers wagon wheel");
  phone.close();
});

test("the pad asks where each ball pitched and the commentary says it", async () => {
  const match = await scorer.match(4);
  const phone = await start(match, "off", "on");
  await phone.tap("Dot ball");
  await phone.tap("Good length, stumps");
  await phone.tap("Four");
  await phone.tap("Skip");
  await phone.tap("Bowled");
  await phone.tap("Yorker, stumps");
  await phone.sees("Who is in next?");
  await phone.until("the wicket saved", async () => (await innings(match))?.balls === 3);
  const balls = (await history(match))
    .map((row) => (row as Row & { event: { type: string; payload: Pitched } }).event)
    .filter((event) => event.type === "cricket.ball")
    .map((event) => event.payload);
  expect(balls.map((ball) => [ball.length ?? 0, ball.line ?? 0])).toEqual([
    [3, 2],
    [0, 0],
    [5, 2],
  ]);
  expect(balls[0]?.spot_x).toBeGreaterThan(30);
  await phone.go(`/matches/${match}`);
  await phone.sees("Sam Dsouza to Aarav Shah");
  await phone.tap("Story");
  await phone.sees("Win chance");
  await phone.tap("Commentary");
  const told = await scorer.send<{ kind: string; text: string }[]>(
    "GET",
    `/matches/${match}/commentary`,
  );
  const wicket = told.find((call) => call.kind === "wicket")?.text ?? "";
  expect(wicket).toMatch(/^Yorker\. .*Aarav.*!$/);
  await phone.sees(wicket);
  phone.close();
});

test("a takeover while the first phone is offline keeps its entries for review", async () => {
  const match = await scorer.match(2);
  const phone = await start(match);
  await phone.cutOff(true);
  await phone.tap("Four");
  await phone.tap("Six");
  await scorer.send("POST", `/matches/${match}/lock`, {
    action: "takeover",
    device_id: crypto.randomUUID(),
    seq: 0,
    code: "",
    person_id: "",
  });
  await phone.cutOff(false);

  const kept = await phone.until("both entries kept for review", async () => {
    const rows = await scorer.send<unknown[]>("GET", `/matches/${match}/reviews`);
    return rows.length === 2 && rows;
  });
  expect(kept).toHaveLength(2);
  expect(await innings(match)).toMatchObject({ runs: 0 });
  await phone.sees("Another phone took over");
  phone.close();
});

test("an entry shows at once and reaches someone watching in time", async () => {
  const match = await scorer.match(4);
  const phone = await start(match);
  await phone.view.cdp("Emulation.setCPUThrottlingRate", { rate: 4 });
  const drawn = await phone.view.evaluate<number>(`new Promise((done) => {
    const board = document.querySelector("main");
    const key = document.querySelector('[aria-label="Four"], [aria-label="4 runs"]');
    const from = performance.now();
    new MutationObserver(() => requestAnimationFrame(() => done(performance.now() - from)))
      .observe(board, { subtree: true, childList: true, characterData: true, attributes: true });
    key.click();
  })`);
  console.log(`entry drawn in ${Math.round(drawn)} ms with the processor slowed four times`);
  expect(drawn).toBeLessThan(100);
  await phone.view.cdp("Emulation.setCPUThrottlingRate", { rate: 1 });
  await phone.sees("All saved");

  await scorer.send("PUT", `/matches/${match}/sharing`, { public: true });
  const { public_token } = await scorer.send<Seen>("GET", `/matches/${match}`);
  const watcher = await Phone.open(stand.url, stand.dir);
  await watcher.go(`/m/${public_token}`);
  await watcher.sees("4/0");
  const from = Date.now();
  await phone.tap("Six");
  await watcher.sees("10/0");
  const late = Date.now() - from;
  console.log(`seen by a viewer in ${late} ms`);
  expect(late).toBeLessThan(2000);
  watcher.close();
  phone.close();
});
