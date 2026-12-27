import { afterAll, beforeAll, expect, setDefaultTimeout, test } from "bun:test";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { Member } from "./member";
import { Phone } from "./phone";
import { freePort, Stand } from "./stand";

setDefaultTimeout(60_000);

type Rule = {
  src: string;
  dest: string;
  transforms: { target: { key: string }; args: string }[];
};

const port = freePort();
const address = `http://localhost:${port}`;
const build = join(import.meta.dir, "../deploy/vercel/front.mjs");

let stand: Stand;
let front: Bun.Server<undefined>;
let folder: string;

async function ruled(server: string): Promise<Rule> {
  const made = Bun.spawn(["bun", build], {
    cwd: folder,
    env: { ...process.env, HOWZAT_SERVER: server, FRONT_SECRET: "a-front-secret" },
  });
  expect(await made.exited).toBe(0);
  const { routes } = await Bun.file(join(folder, ".vercel/output/config.json")).json();
  return routes[0];
}

beforeAll(async () => {
  folder = await mkdtemp(join(tmpdir(), "front-"));
  stand = await Stand.open({ front: address });
  const rule = await ruled("https://howzat.example");
  front = Bun.serve({
    port,
    idleTimeout: 60,
    fetch(request) {
      const { pathname, search } = new URL(request.url);
      const target = pathname
        .replace(new RegExp(rule.src), rule.dest)
        .replace("https://howzat.example", stand.url);
      const headers = new Headers(request.headers);
      headers.set("X-Vercel-Forwarded-For", "203.0.113.9");
      for (const { target, args } of rule.transforms) headers.set(target.key, args);
      return fetch(target + search, {
        method: request.method,
        headers,
        body: request.body,
        redirect: "manual",
        decompress: false,
      });
    },
  });
});
afterAll(async () => {
  await front.stop(true);
  await stand.close();
  await rm(folder, { recursive: true, force: true });
});

test("the short address runs the whole app, live scores included", async () => {
  const scorer = await Member.join(address, "scorer@example.com", "Sam Rao");
  const match = await scorer.match(4);
  await scorer.send("PUT", `/matches/${match}/sharing`, { public: true });
  const { public_token } = await scorer.send<{ public_token: string }>("GET", `/matches/${match}`);
  const page = await (await fetch(`${address}/m/${public_token}`)).text();
  expect(page).toContain(`content="${address}/m/${public_token}/card.png`);

  const viewer = await Phone.open(address, stand.dir);
  await viewer.go(`/m/${public_token}`);
  await viewer.sees("Tigers");
  const pad = await Phone.open(address, stand.dir, scorer);
  await pad.go(`/matches/${match}/score`);
  for (const step of ["Tigers won the toss", "Bat first", "Aarav", "Neel", "Sam", "Six"])
    await pad.tap(step);
  await pad.tap("Midwicket");
  await pad.tap("Short, down leg");
  await viewer.sees("0.1");
});

test("the older address still signs people in", async () => {
  const early = await Member.join(stand.url, "early@example.com", "Asha Rao");
  const me = await early.send<{ person: { name: string } }>("GET", "/me");
  expect(me.person.name).toBe("Asha Rao");
  const stranger = await fetch(`${stand.url}/api/auth/sign-in/email`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
      Origin: "https://elsewhere.example",
      Cookie: "a=b",
    },
    body: JSON.stringify({ email: "early@example.com", password: "correct horse battery" }),
  });
  expect(stranger.status).toBe(403);
});
