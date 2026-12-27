import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from "bun:test";
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import type { Member } from "./member";
import { Phone } from "./phone";
import { Stand } from "./stand";

setDefaultTimeout(90_000);

const model = process.env.SPEECH_MODEL_DIR ?? "";
const silence = "";
const spoken = 5_500;

type Note = { id: string; status: string; transcript: string; skill: string; suggestions: string };
type Shared = { id: string; skill: string; direction: string; transcript: string };

let stand: Stand;
let balance: string;
let coach: Member;
let player: Member;
let academy: string;
let person: { id: string; name: string };

const waiting = () => coach.send<Note[]>("GET", `/academies/${academy}/notes`);
const received = () => player.send<Shared[]>("GET", "/me/notes");

async function heard(): Promise<Note> {
  for (let i = 0; i < 100; i++) {
    const note = (await waiting()).find((n) =>
      ["needs_review", "transcription_failed"].includes(n.status),
    );
    if (note) return note;
    await Bun.sleep(100);
  }
  throw new Error(`the note was never read: ${JSON.stringify(await waiting())}`);
}

async function talk(phone: Phone) {
  await phone.go(`/record?person=${person.id}`);
  await phone.hold("Hold to talk", spoken);
  await phone.sees(`Note for ${person.name} saved`);
}

describe.skipIf(!model)("voice notes", () => {
  beforeAll(async () => {
    stand = await Stand.open({ model });
    balance = (await readFile(join(import.meta.dir, "clips", "balance.wav"))).toString("base64");
    coach = await stand.member("coach@example.com", "Meera Pillai");
    player = await stand.member("player@example.com", "Krish Rao");
    academy = (
      await coach.send<{ id: string }>("POST", "/demo", {
        sport: "cricket",
        timezone: "Asia/Kolkata",
      })
    ).id;
    const now = Date.now();
    const [from, to] = [-1, 1].map((day) => new Date(now + day * 86_400_000).toISOString());
    const sessions = await coach.send<{ batch_id: string; title: string }[]>(
      "GET",
      `/academies/${academy}/sessions?from=${from}&to=${to}`,
    );
    const batch = sessions.find((session) => session.title === "Extra nets")?.batch_id ?? "";
    const squad = await coach.send<{ id: string; name: string; batches: string[] }[]>(
      "GET",
      `/academies/${academy}/people?role=player`,
    );
    person = squad.find((p) => p.batches.includes(batch)) ?? { id: "", name: "" };
    const { code } = await coach.send<{ code: string }>(
      "POST",
      `/academies/${academy}/people/${person.id}/claim-code`,
    );
    await player.send("POST", "/claims", { code });
    for (const note of await waiting())
      await coach.send("DELETE", `/academies/${academy}/notes/${note.id}`);
  });
  afterAll(() => stand?.close());

  test("a spoken note is written down, tagged, confirmed and then heard by the player", async () => {
    const before = await received();
    const phone = await Phone.open(stand.url, stand.dir, coach);
    await phone.hears(balance);
    await talk(phone);
    const note = await heard();
    expect(note.transcript).toContain("work on the balance");
    expect(await received()).toHaveLength(before.length);

    await phone.go("/notes/review");
    await phone.sees("Balance");
    await phone.sees("Needs work");
    expect(await received()).toHaveLength(before.length);
    await phone.tap("Share with");
    await phone.sees("Nothing to review");
    phone.close();

    const [first] = await received();
    expect(first).toMatchObject({ id: note.id, skill: "balance", direction: "needs_work" });

    const other = await Phone.open(stand.url, stand.dir, player);
    await other.forget();
    await other.go("/notes");
    await other.sees("work on the balance");
    await other.tap("Play the note");
    await other.until("the note playing", () =>
      other.view.evaluate<boolean>(`Boolean(document.querySelector('button[aria-label="Pause"]'))`),
    );
    await other.tap("Got it");
    await other.sees("Understood");
    other.close();
  });

  test("a private note stays with the coach", async () => {
    const before = await received();
    const phone = await Phone.open(stand.url, stand.dir, coach);
    await phone.hears(balance);
    await phone.go(`/record?person=${person.id}`);
    await phone.flip("Private note");
    await phone.hold("Hold to talk", spoken);
    await heard();
    await phone.go("/notes/review");
    await phone.tap("Keep private");
    await phone.sees("Nothing to review");
    phone.close();
    expect(await received()).toEqual(before);
  });

  test("a note recorded with no signal arrives when the signal is back", async () => {
    const phone = await Phone.open(stand.url, stand.dir, coach);
    await phone.hears(balance);
    await phone.go(`/record?person=${person.id}`);
    await phone.sees(person.name);
    await phone.installed();
    await phone.cutOff(true);
    await phone.hold("Hold to talk", spoken);
    await phone.sees(`Note for ${person.name} saved`);
    expect(await waiting()).toHaveLength(0);
    await phone.cutOff(false);
    await phone.go("/notes/review");
    const note = await heard();
    expect(note.transcript).toContain("work on the balance");
    await coach.send("DELETE", `/academies/${academy}/notes/${note.id}`);
    phone.close();
  });

  test("silence is never turned into words", async () => {
    const phone = await Phone.open(stand.url, stand.dir, coach);
    await phone.hears(silence);
    await talk(phone);
    const note = await heard();
    expect(note).toMatchObject({ status: "transcription_failed", transcript: "", skill: "" });
    phone.close();
  });
});
