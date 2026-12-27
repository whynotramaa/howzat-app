import { afterAll, beforeAll, expect, setDefaultTimeout, test } from "bun:test";
import { password } from "./member";
import { Phone } from "./phone";
import { Stand } from "./stand";

setDefaultTimeout(60_000);

let stand: Stand;
let phone: Phone;

beforeAll(async () => {
  stand = await Stand.open({ mail: true });
  phone = await Phone.open(stand.url, stand.dir);
  await phone.view.cdp("Emulation.setTimezoneOverride", { timezoneId: "Asia/Calcutta" });
});
afterAll(async () => {
  phone?.close();
  await stand.close();
});

const born = (day: string) =>
  phone.view.evaluate(`(() => {
    const field = document.querySelector("input[type=date]");
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value").set.call(field, "${day}");
    field.dispatchEvent(new Event("input", { bubbles: true }));
  })()`);

async function begin(email: string, name: string, day: string) {
  await phone.go("/");
  await phone.tap("Create an account");
  await phone.type("Email", email);
  await phone.type("Choose a password", password);
  await phone.tap("Email me a code");
  await phone.sees("Enter your code");
  await phone.type("Six-digit code", stand.code(email));
  await phone.type("Full name", name);
  await born(day);
  await phone.tap("Next");
}

test("a head coach goes from nothing to an academy without leaving the app", async () => {
  await begin("meera@example.com", "Meera Pillai", "1985-04-02");
  await phone.tap("Run an academy");
  await phone.type("Academy name", "Tigers");
  await phone.type("City", "Pune");
  await phone.sees("Kolkata, Asia");
  await phone.tap("Create academy");
  await phone.type("Batch name", "Under 14");
  await phone.tap("Add batch");
  await phone.sees("Your academy is ready");
  await phone.tap("Go to today");
  await phone.sees("Hello, Meera");
});

test("an email that is already signed up leads back to its own account", async () => {
  await phone.view.cdp("Network.clearBrowserCookies");
  await phone.view.evaluate("indexedDB.deleteDatabase('howzat')");
  await phone.go("/sign-up");
  await phone.type("Email", "meera@example.com");
  await phone.type("Choose a password", "not the password they had");
  await phone.tap("Email me a code");
  await phone.sees("Enter your code");
  await phone.type("Six-digit code", stand.code("meera@example.com"));
  await phone.sees("You already have an account");
  expect(await phone.view.evaluate<string>("location.pathname")).toBe("/sign-up");
  await phone.tap("Go to sign in");
  await phone.sees("Welcome back");
  await phone.type("Password", password);
  await phone.tap("Sign in");
  await phone.sees("Hello, Meera");
});

test("a coach is not shown pages that belong to players", async () => {
  for (const page of ["/progress", "/notes", "/fees", "/record"]) {
    await phone.go(page);
    await phone.sees("Hello, Meera");
    expect(await phone.view.evaluate<string>("location.pathname")).toBe("/");
  }
});

test("a forgotten password is replaced with a code", async () => {
  await phone.view.cdp("Network.clearBrowserCookies");
  await phone.go("/forgot");
  await phone.type("Email", "meera@example.com");
  await phone.tap("Email me a code");
  await phone.sees("Enter your code");
  await phone.type("Six-digit code", stand.code("meera@example.com"));
  await phone.type("Choose a password", "a different long one");
  await phone.tap("Save and sign in");
  await phone.sees("Hello, Meera");
});

test("a parent's code lets an under-18 player in", async () => {
  await phone.view.cdp("Network.clearBrowserCookies");
  await phone.view.evaluate("indexedDB.deleteDatabase('howzat')");
  await begin("kit@example.com", "Kit Young", "2014-01-01");
  await phone.tap("Play");
  await phone.tap("Batter");
  await phone.tap("Next");
  await phone.type("Parent or guardian's name", "Gita Young");
  await phone.type("Their email", "gita@example.com");
  await phone.tap("Email them the code");
  await phone.sees("Enter their code");
  await phone.type("Six-digit code", stand.code("gita@example.com"));
  await phone.sees("Join your academy");
  await phone.tap("I play on my own");
  await phone.sees("Hello, Kit");
  expect(await phone.view.evaluate<string>("location.pathname")).toBe("/");
});
