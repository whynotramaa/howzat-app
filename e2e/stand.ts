import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import type { Subprocess } from "bun";

const root = join(import.meta.dir, "..");
const password = "correct horse battery";

function freePort(): number {
  const probe = Bun.serve({ port: 0, fetch: () => new Response() });
  const { port } = probe;
  void probe.stop(true);
  if (!port) throw new Error("no free port");
  return port;
}

async function answers(url: string) {
  for (let i = 0; i < 100; i++) {
    const response = await fetch(url).catch(() => undefined);
    if (response?.ok) return;
    await Bun.sleep(100);
  }
  throw new Error(`${url} never answered`);
}

export class Stand {
  readonly url: string;
  private api?: Subprocess;
  private auth?: Subprocess;

  private constructor(
    readonly dir: string,
    private readonly port: number,
    private readonly authPort: number,
  ) {
    this.url = `http://localhost:${port}`;
  }

  static async open(): Promise<Stand> {
    const stand = new Stand(await mkdtemp(join(tmpdir(), "howzat-")), freePort(), freePort());
    stand.auth = stand.run(["bun", "auth/src/index.ts"]);
    await answers(`http://127.0.0.1:${stand.authPort}/healthz`);
    await stand.wake();
    return stand;
  }

  private run(command: string[]): Subprocess {
    return Bun.spawn(command, {
      cwd: root,
      stdout: "ignore",
      stderr: "inherit",
      env: {
        PATH: process.env.PATH,
        HOME: process.env.HOME,
        APP_URL: this.url,
        API_ADDR: `127.0.0.1:${this.port}`,
        API_URL: `http://127.0.0.1:${this.port}`,
        AUTH_URL: `http://127.0.0.1:${this.authPort}`,
        AUTH_PORT: String(this.authPort),
        BETTER_AUTH_SECRET: "a-secret-only-for-tests-0123456789abcdef",
        DATA_DIR: this.dir,
        WEB_DIR: "web/dist",
        ENABLED_SPORTS: "cricket,football",
      },
    });
  }

  async wake() {
    this.api = this.run(["bin/api"]);
    await answers(`${this.url}/healthz`);
  }

  async sleep() {
    this.api?.kill();
    await this.api?.exited;
  }

  async close() {
    await this.sleep();
    this.auth?.kill();
    await this.auth?.exited;
    await rm(this.dir, { recursive: true, force: true });
  }

  async member(email: string, name: string): Promise<Member> {
    const response = await fetch(`${this.url}/api/auth/sign-up/email`, {
      method: "POST",
      headers: { "Content-Type": "application/json", Origin: this.url },
      body: JSON.stringify({ email, password, name }),
    });
    if (!response.ok) throw new Error(await response.text());
    const member = new Member(this.url, response.headers.getSetCookie());
    await member.send("PATCH", "/me", { name, birth_date: "1990-01-01", onboarded: true });
    return member;
  }
}

export class Member {
  constructor(
    private readonly url: string,
    readonly cookies: string[],
  ) {}

  private async token(): Promise<string> {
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

  async match(overs: number): Promise<string> {
    const players = (names: string[]) =>
      names.map((name, i) => ({
        person_id: "",
        name,
        role: "",
        starting: true,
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
        { name: "Falcons", players: players(["Sam Dsouza", "Leo Thomas", "Ayaan Mir"]) },
      ],
    });
    return view.live.id;
  }
}
