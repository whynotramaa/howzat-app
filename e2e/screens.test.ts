import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from "bun:test";
import { type Fault, faults } from "./faults";
import type { Member } from "./member";
import { Phone } from "./phone";
import { Stand } from "./stand";

setDefaultTimeout(120_000);

type Hub = { loads: { id: string }[]; next: { id: string }[] };
type Analysed = { workload: { week: number } };

let stand: Stand;
let academy: string;
let bowler: string;
let head: Member;
let phone: Phone;
let screens: string[];

beforeAll(async () => {
  stand = await Stand.open();
  head = await stand.member("head@example.com", "Meera Pillai");
  const { id } = await head.send<{ id: string }>("POST", "/demo", {
    sport: "cricket",
    timezone: "Asia/Kolkata",
  });
  const squad = await head.send<{ id: string }[]>("GET", `/academies/${id}/people?role=player`);
  const cups = await head.send<{ id: string }[]>("GET", `/academies/${id}/tournaments`);
  const match = await head.match(20);
  const hub = await head.send<Hub>("GET", `/academies/${id}/analysis`);
  academy = `/academies/${id}`;
  bowler = hub.loads[0]?.id ?? "";
  screens = [
    "/",
    "/schedule",
    "/squad",
    "/analysis",
    `/people/${bowler}?tab=analysis`,
    `/matches/${hub.next[0]?.id}?tab=plan`,
    "/matches",
    "/matches/new",
    `/matches/${match}`,
    `/matches/${match}/score`,
    `/people/${squad[0]?.id}`,
    `/people/${squad[1]?.id}`,
    "/teams",
    "/academy",
    "/academy/students",
    "/academy/fees",
    "/academy/branding",
    "/report-cards",
    "/tournaments",
    `/tournaments/${cups[0]?.id}`,
    "/inbox",
    "/settings",
  ];
  phone = await Phone.open(stand.url, stand.dir, head);
});
afterAll(async () => {
  phone?.close();
  await stand.close();
});

async function inspect(large: boolean): Promise<Record<string, Fault[]>> {
  const found: Record<string, Fault[]> = {};
  for (const screen of screens) {
    await phone.go(screen);
    await phone.settled();
    if (large) await phone.enlarge();
    const seen = await phone.view.evaluate<Fault[]>(`(${faults})(${large})`);
    if (seen.length > 0) found[screen] = seen;
  }
  return found;
}

test("the first visit loads under 250 KB of script", async () => {
  await phone.go("/");
  await phone.settled();
  const size = await phone.view.evaluate<number>(
    'performance.getEntriesByType("resource").filter((r) => r.name.endsWith(".js")).reduce((sum, r) => sum + r.encodedBodySize, 0)',
  );
  console.log(`first visit loads ${Math.round(size / 1024)} KB of script`);
  expect(size).toBeGreaterThan(0);
  expect(size).toBeLessThan(250 * 1024);
});

test("nets entered without a signal reach the bowler's workload later", async () => {
  const week = async () =>
    (await head.send<Analysed>("GET", `${academy}/people/${bowler}/analysis`)).workload.week;
  const before = await week();
  await phone.go(`/people/${bowler}?tab=analysis`);
  await phone.sees("Bowling workload");
  await phone.cutOff(true);
  await phone.tap("Add nets");
  await phone.flip("Mark where they pitched");
  await phone.tap("Good length, stumps");
  await phone.tap("Save");
  await phone.sees("24 balls saved");
  expect(await week()).toBe(before);
  await phone.cutOff(false);
  await phone.until("the nets saved", async () => (await week()) === before + 24);
});

describe("every main screen", () => {
  for (const theme of ["light", "dark"])
    test(`has names, order and contrast in the ${theme} theme`, async () => {
      await head.send("PATCH", "/me", { theme });
      expect(await inspect(false)).toEqual({});
    });

  test("still fits with text at 200%", async () => {
    expect(await inspect(true)).toEqual({});
  });

  test("works from a keyboard", async () => {
    await phone.go("/");
    await phone.settled();
    await phone.view.press("Tab");
    const outline = await phone.view.evaluate<string>(
      "getComputedStyle(document.activeElement).outlineStyle",
    );
    expect(outline).not.toBe("none");
    expect(await phone.reach("Matches")).toBe(true);
    await phone.view.press("Enter");
    await phone.until("the matches screen", () =>
      phone.view.evaluate<boolean>('location.pathname === "/matches"'),
    );
  });
});
