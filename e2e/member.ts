export const password = "correct horse battery";

export class Member {
  constructor(
    private readonly url: string,
    readonly cookies: string[],
  ) {}

  static async join(url: string, email: string, name: string): Promise<Member> {
    const response = await fetch(`${url}/api/auth/sign-up/email`, {
      method: "POST",
      headers: { "Content-Type": "application/json", Origin: url },
      body: JSON.stringify({ email, password, name }),
    });
    if (!response.ok) throw new Error(await response.text());
    const member = new Member(url, response.headers.getSetCookie());
    await member.send("PATCH", "/me", { name, birth_date: "1990-01-01", onboarded: true });
    return member;
  }

  private pass?: Promise<string>;

  private token(): Promise<string> {
    this.pass ??= this.signed();
    return this.pass;
  }

  private async signed(): Promise<string> {
    const response = await fetch(`${this.url}/api/auth/token`, {
      headers: { Cookie: this.cookies.map((c) => c.split(";")[0]).join("; ") },
    });
    return ((await response.json()) as { token: string }).token;
  }

  async send<T>(method: string, path: string, body?: unknown): Promise<T> {
    const response = await fetch(`${this.url}/api/v1${path}`, {
      method,
      headers: {
        Authorization: `Bearer ${await this.token()}`,
        "Content-Type": "application/json",
        "Idempotency-Key": crypto.randomUUID(),
      },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    if (!response.ok)
      throw new Error(`${method} ${path}: ${response.status} ${await response.text()}`);
    return response.status === 204 ? (undefined as T) : ((await response.json()) as T);
  }

  async match(overs: number, bench: string[] = []): Promise<string> {
    const players = (names: string[], waiting: string[] = []) =>
      [...names, ...waiting].map((name, i) => ({
        person_id: "",
        name,
        role: "",
        starting: i < names.length,
        keeper: i === 0,
        libero: false,
      }));
    const view = await this.send<{ live: { id: string } }>("POST", "/matches", {
      academy_id: "",
      batch_id: "",
      ground_id: "",
      kind: "official",
      title: "",
      sport: "cricket",
      rules: { overs, players: 3 },
      knockout: false,
      starts_at: new Date().toISOString(),
      teams: [
        { name: "Tigers", players: players(["Aarav Shah", "Neel Rao", "Kabir Khan"]) },
        { name: "Falcons", players: players(["Sam Dsouza", "Leo Thomas", "Ayaan Mir"], bench) },
      ],
    });
    return view.live.id;
  }
}
