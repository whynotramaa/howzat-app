import type { Event, HistoryItem, PlayerLine, Setup, Snapshot } from "./gen/engine";

type Bridge = {
  open: (body: string) => string;
  append: (id: number, body: string) => string;
  check: (id: number, body: string) => string;
  history: (id: number) => string;
  close: (id: number) => string;
};

export type Checked = { problem: string; text: string };

type Reply = {
  id: number;
  snapshot?: Snapshot;
  history?: HistoryItem[];
  stats?: PlayerLine[];
  checks?: Checked[];
  error?: { code: string; message: string; event_id?: string };
};

type Runtime = { importObject: WebAssembly.Imports; run: (instance: WebAssembly.Instance) => void };

declare global {
  var howzatEngine: Bridge | undefined;
  var Go: new () => Runtime;
}

export class RuleBroken extends Error {
  constructor(
    readonly code: string,
    message: string,
    readonly event = "",
  ) {
    super(message);
  }
}

let loading: Promise<Bridge> | undefined;

async function start(): Promise<Bridge> {
  const [{ default: url }] = await Promise.all([
    import("../engine/engine.wasm?url"),
    import("../engine/wasm_exec.js"),
  ]);
  const go = new Go();
  const { instance } = await WebAssembly.instantiateStreaming(fetch(url), go.importObject);
  go.run(instance);
  if (!globalThis.howzatEngine) throw new Error("engine did not start");
  return globalThis.howzatEngine;
}

export function loadEngine(): Promise<Bridge> {
  loading ??= start().catch((error) => {
    loading = undefined;
    throw error;
  });
  return loading;
}

function answer(text: string): Reply {
  const reply = JSON.parse(text) as Reply;
  if (reply.error)
    throw new RuleBroken(reply.error.code, reply.error.message, reply.error.event_id);
  return reply;
}

export class LocalMatch {
  private constructor(
    private readonly bridge: Bridge,
    private readonly id: number,
    public snapshot: Snapshot,
  ) {}

  static async open(setup: Setup, events: Event[]): Promise<LocalMatch> {
    const bridge = await loadEngine();
    const { id, snapshot } = answer(bridge.open(JSON.stringify({ setup, events })));
    return new LocalMatch(bridge, id, snapshot as Snapshot);
  }

  append(event: Event) {
    this.snapshot = answer(this.bridge.append(this.id, JSON.stringify(event))).snapshot as Snapshot;
  }

  check(events: Event[]): Checked[] {
    return answer(this.bridge.check(this.id, JSON.stringify(events))).checks ?? [];
  }

  history(): HistoryItem[] {
    return answer(this.bridge.history(this.id)).history ?? [];
  }

  close() {
    this.bridge.close(this.id);
  }
}
