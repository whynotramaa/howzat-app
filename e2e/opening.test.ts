import { afterAll, beforeAll, expect, setDefaultTimeout, test } from "bun:test";
import { Phone } from "./phone";
import { Stand } from "./stand";

setDefaultTimeout(60_000);

let stand: Stand;
let phone: Phone;

beforeAll(async () => {
  stand = await Stand.open();
  phone = await Phone.open(stand.url, stand.dir);
});
afterAll(async () => {
  phone?.close();
  await stand.close();
});

const playing = () =>
  phone.view.evaluate<boolean>('document.documentElement.hasAttribute("data-opening")');
const layer = () => phone.view.evaluate<boolean>('Boolean(document.getElementById("opening"))');

test("the opening plays once, then gets out of the way", async () => {
  await phone.view.evaluate('sessionStorage.removeItem("howzat-opened")');
  await phone.go("/sign-in");
  expect(await playing()).toBe(true);
  await phone.until("the opening leaving", async () => !(await layer()));
  expect(await playing()).toBe(false);
  await phone.go("/sign-up");
  expect(await playing()).toBe(false);
});

test("a shared link skips the opening", async () => {
  await phone.view.evaluate('sessionStorage.removeItem("howzat-opened")');
  await phone.go("/m/unknown");
  expect(await playing()).toBe(false);
});
