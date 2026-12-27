import { Member, password } from "../e2e/member";

const url = process.env.APP_URL ?? "http://localhost:5173";
const email = "coach@howzat.test";

for (let i = 0; i < 100; i++) {
  if ((await fetch(`${url}/api/v1/app`).catch(() => undefined))?.ok) break;
  await Bun.sleep(200);
}
const head = await Member.join(url, email, "Meera Pillai").catch(() => undefined);
const { sports } = (await (await fetch(`${url}/api/v1/app`)).json()) as {
  sports: { id: string; enabled: boolean }[];
};
const { timeZone } = Intl.DateTimeFormat().resolvedOptions();
for (const { id, enabled } of sports)
  if (head && enabled) await head.send("POST", "/demo", { sport: id, timezone: timeZone });
console.log(`\nOpen ${url} and sign in as ${email} with the password "${password}".\n`);
