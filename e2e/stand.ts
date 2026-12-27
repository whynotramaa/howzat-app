import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import type { Subprocess } from "bun";
import { Member } from "./member";

const root = join(import.meta.dir, "..");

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

  member = (email: string, name: string) => Member.join(this.url, email, name);
}
