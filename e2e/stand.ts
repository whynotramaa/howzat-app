import { Database } from "bun:sqlite";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import type { Subprocess } from "bun";
import { Member } from "./member";

const root = join(import.meta.dir, "..");

export function freePort(): number {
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

const posted = {
  RESEND_API_KEY: "none",
  EMAIL_FROM: "Howzat <codes@example.com>",
  HTTPS_PROXY: "http://127.0.0.1:9",
};

const voiceOn = (model: string, port: number) => ({
  VOICE_NOTES: "true",
  SPEECH_MODEL_DIR: model,
  COMMENTARY_VOICE_DIR: process.env.COMMENTARY_VOICE_DIR ?? "",
  SPEECH_ADDR: `127.0.0.1:${port}`,
  SPEECH_URL: `http://127.0.0.1:${port}`,
});

export class Stand {
  readonly url: string;
  private api?: Subprocess;
  private auth?: Subprocess;
  private speech?: Subprocess;

  private constructor(
    readonly dir: string,
    private readonly port: number,
    private readonly authPort: number,
    private readonly settings: Record<string, string>,
  ) {
    this.url = `http://localhost:${port}`;
  }

  static async open({ mail = false, model = "", front = "" } = {}): Promise<Stand> {
    const stand = new Stand(await mkdtemp(join(tmpdir(), "howzat-")), freePort(), freePort(), {
      ...(mail && posted),
      ...(model && voiceOn(model, freePort())),
    });
    if (front) Object.assign(stand.settings, stand.behind(front));
    if (model) {
      stand.speech = stand.run(["bin/speech"]);
      await answers(`${stand.settings.SPEECH_URL}/healthz`);
    }
    stand.auth = stand.run(["bun", "auth/src/index.ts"]);
    await answers(`http://127.0.0.1:${stand.authPort}/healthz`);
    await stand.wake();
    return stand;
  }

  private behind(front: string) {
    return {
      APP_URL: front,
      OTHER_APP_URLS: this.url,
      TRUST_PROXY: "true",
      FRONT_SECRET: "a-front-secret",
    };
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
        ...this.settings,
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
    this.speech?.kill();
    await this.speech?.exited;
    await rm(this.dir, { recursive: true, force: true });
  }

  code(to: string): string {
    const file = new Database(join(this.dir, "app.db"), { readonly: true });
    const row = file
      .query("SELECT code FROM email_queue WHERE recipient = ? ORDER BY created_at DESC, id DESC")
      .get(to) as { code: string } | null;
    file.close();
    if (!row?.code) throw new Error(`no code was sent to ${to}`);
    return row.code;
  }

  member = (email: string, name: string) => Member.join(this.url, email, name);
}
