import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from "bun:test";
import { type Fault, faults } from "./faults";
import type { Member } from "./member";
import { Phone } from "./phone";
import { Stand } from "./stand";

setDefaultTimeout(120_000);

let stand: Stand;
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
  screens = [
    "/",
    "/schedule",
    "/squad",
    "/matches",
    "/matches/new",
    `/matches/${match}`,
    `/matches/${match}/score`,
    `/people/${squad[0]?.id}`,
    "/record",
    "/notes/review",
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
