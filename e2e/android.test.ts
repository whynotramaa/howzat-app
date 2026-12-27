import { afterAll, beforeAll, expect, setDefaultTimeout, test } from "bun:test";
import { Phone } from "./phone";
import { Stand } from "./stand";

setDefaultTimeout(60_000);

let stand: Stand;
let phone: Phone;

const shell = `
  window.kept = [];
  window.howzatPhone = {
    share() {},
    keep: (...file) => window.kept.push(file),
    awake() {},
    paper() {},
    canMove: () => false,
    move() {},
  };
`;

beforeAll(async () => {
  stand = await Stand.open();
  phone = await Phone.open(stand.url, stand.dir, await stand.member("app@example.com", "Leo Rao"));
  await phone.view.cdp("Page.enable", {});
  await phone.view.cdp("Page.addScriptToEvaluateOnNewDocument", { source: shell });
});
afterAll(async () => {
  phone?.close();
  await stand.close();
});

test("the app hands a download to the phone", async () => {
  await phone.go("/settings/data");
  await phone.tap("Download as JSON");
  const [name, type, body, share] = await phone.until("the saved file", () =>
    phone.view.evaluate<[string, string, string, boolean] | undefined>("window.kept[0]"),
  );
  expect([name, share]).toEqual(["howzat-data.json", false]);
  expect(type).toStartWith("application/json");
  expect(Buffer.from(body, "base64").toString()).toContain("Leo Rao");
});

test("the back button closes an open sheet first", async () => {
  await phone.go("/settings/profile");
  await phone.settled();
  const back = () => phone.view.evaluate<boolean>("window.howzatBack()");
  expect(await back()).toBe(false);
  await phone.tap("I have a player code");
  const open = () =>
    phone.view.evaluate<boolean>('Boolean(document.querySelector("dialog[open]"))');
  await phone.until("the sheet", open);
  expect(await back()).toBe(true);
  await phone.until("the sheet closing", async () => !(await open()));
});

test("the app keeps no second offline copy", async () => {
  const workers = "navigator.serviceWorker.getRegistrations().then((all) => all.length)";
  expect(await phone.view.evaluate<number>(workers)).toBe(0);
});
