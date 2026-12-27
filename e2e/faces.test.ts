import { afterAll, beforeAll, expect, setDefaultTimeout, test } from "bun:test";
import type { Member } from "./member";
import { Phone } from "./phone";
import { Stand } from "./stand";

setDefaultTimeout(60_000);

type Student = { id: string; name: string; role: string };

const drawn = {
  cricket: ["batter", "bowler", "all_rounder", "keeper"],
  football: ["goalkeeper", "defender", "midfielder", "forward"],
};

let stand: Stand;
let phone: Phone | undefined;

beforeAll(async () => {
  stand = await Stand.open();
});
afterAll(async () => {
  phone?.close();
  await stand.close();
});

async function freshPhone(member: Member): Promise<Phone> {
  await phone?.forget();
  await phone?.view.cdp("Network.clearBrowserCookies");
  phone?.close();
  phone = await Phone.open(stand.url, stand.dir, member);
  await phone.forget();
  return phone;
}

async function squadOn(phone: Phone): Promise<Record<string, string>> {
  await phone.go("/squad");
  await phone.settled();
  return phone.until("every face loaded", () =>
    phone.view.evaluate<Record<string, string> | null>(`(() => {
      const rows = [...document.querySelectorAll("a[href^='/people/']")].filter((row) => row.querySelector(".hz-av img"));
      const faces = rows.map((row) => [row.getAttribute("href").split("/").pop(), row.querySelector(".hz-av img")]);
      if (!faces.length || faces.some(([, image]) => !image.complete || !image.naturalWidth)) return null;
      return Object.fromEntries(faces.map(([id, image]) => [id, image.src.startsWith("data:") ? "inkfolk" : image.src.split("/").pop()]));
    })()`),
  );
}

const student = (name: string, role: string) => ({
  name,
  birth_date: "2000-02-01",
  role,
  batches: [],
  guardian_name: "",
  guardian_email: "",
});

for (const [sport, roles] of Object.entries(drawn)) {
  test(`${sport} players get a face from their own role, the same on every phone`, async () => {
    const head = await stand.member(`${sport}@example.com`, "Meera Pillai");
    const { id } = await head.send<{ id: string }>("POST", "/demo", {
      sport,
      timezone: "Asia/Kolkata",
    });
    const squad = await head.send<Student[]>("GET", `/academies/${id}/people?role=player`);
    const first = await freshPhone(head);
    const faces = await squadOn(first);
    expect(Object.keys(faces)).toHaveLength(squad.length);
    for (const { id: person, role } of squad) {
      expect(roles).toContain(role);
      expect(faces[person]).toStartWith(`${role}-`);
    }
    expect(new Set(Object.values(faces)).size).toBeGreaterThan(squad.length / 3);
    expect(await squadOn(first)).toEqual(faces);
    const second = await freshPhone(head);
    expect(await squadOn(second)).toEqual(faces);

    const newcomer = await head.send<{ id: string }>(
      "POST",
      `/academies/${id}/people`,
      student("Zoya Newcomer", roles[1] ?? ""),
    );
    const after = await squadOn(second);
    expect(after[newcomer.id]).toStartWith(`${roles[1]}-`);
    delete after[newcomer.id];
    expect(after).toEqual(faces);
  });
}
