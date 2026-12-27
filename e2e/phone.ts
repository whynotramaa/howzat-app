import type { Member } from "./member";

const patience = 25_000;

const find = (name: string) => `(async () => {
  const wanted = ${JSON.stringify(name)};
  const nameOf = (node) => (node.getAttribute("aria-label") || node.innerText || "").replace(/\\s+/g, " ").trim();
  const all = [...document.querySelectorAll("button, a, [role=button], summary")];
  const modal = [...document.querySelectorAll("dialog:modal")].at(-1);
  const open = all.filter((node) => node.checkVisibility() && !node.disabled && (!modal || modal.contains(node)));
  const node = open.find((n) => nameOf(n) === wanted) ?? open.find((n) => nameOf(n).startsWith(wanted));
  if (!node) return null;
  node.scrollIntoView({ block: "center" });
  const middle = () => {
    const box = node.getBoundingClientRect();
    return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
  };
  const before = middle();
  await new Promise(requestAnimationFrame);
  await new Promise(requestAnimationFrame);
  const after = middle();
  return node.isConnected && before.x === after.x && before.y === after.y ? after : null;
})()`;

const microphone = (sound: string) => `
  navigator.mediaDevices.getUserMedia = async () => {
    const room = new AudioContext();
    const out = room.createMediaStreamDestination();
    const player = room.createBufferSource();
    const bytes = Uint8Array.from(atob("${sound}"), (letter) => letter.charCodeAt(0));
    player.buffer = bytes.length
      ? await room.decodeAudioData(bytes.buffer)
      : room.createBuffer(1, room.sampleRate, room.sampleRate);
    player.connect(out);
    player.start();
    return out.stream;
  };
`;

type Spot = { x: number; y: number };

export class Phone {
  private constructor(
    readonly view: Bun.WebView,
    private readonly url: string,
  ) {}

  static async open(url: string, dir: string, member?: Member): Promise<Phone> {
    const view = new Bun.WebView({
      width: 390,
      height: 844,
      dataStore: { directory: `${dir}/phone` },
      backend: { type: "chrome", url: false, argv: ["--no-sandbox"] },
    });
    await view.navigate(`${url}/icons/192.png`);
    for (const cookie of member?.cookies ?? []) {
      const [pair = ""] = cookie.split(";");
      const at = pair.indexOf("=");
      await view.cdp("Network.setCookie", {
        url,
        name: pair.slice(0, at),
        value: decodeURIComponent(pair.slice(at + 1)),
        httpOnly: true,
        expires: Date.now() / 1000 + 86_400,
      });
    }
    return new Phone(view, url);
  }

  go = (path: string) => this.view.navigate(this.url + path);

  async until<T>(what: string, check: () => Promise<T | null | undefined | false>): Promise<T> {
    const end = Date.now() + patience;
    for (;;) {
      const found = await check();
      if (found) return found;
      if (Date.now() > end) {
        const text = await this.view.evaluate<string>("document.body?.innerText");
        throw new Error(`Never saw ${what}. The screen says:\n${text}`);
      }
      await Bun.sleep(50);
    }
  }

  private resting(name: string) {
    let before: Spot | null = null;
    return this.until(`a control called "${name}"`, async () => {
      const now = await this.view.evaluate<Spot | null>(find(name));
      const still = now?.x === before?.x && now?.y === before?.y;
      before = now;
      return still && now;
    });
  }

  async tap(name: string) {
    const at = await this.resting(name);
    await this.view.click(at.x, at.y);
  }

  forget = () =>
    this.view.cdp("Storage.clearDataForOrigin", {
      origin: this.url,
      storageTypes: "indexeddb,local_storage,service_workers,cache_storage",
    });

  async hears(sound: string) {
    await this.view.cdp("Page.enable", {});
    await this.view.cdp("Page.addScriptToEvaluateOnNewDocument", { source: microphone(sound) });
  }

  async hold(name: string, ms: number) {
    const at = await this.resting(name);
    const mouse = (type: string) =>
      this.view.cdp("Input.dispatchMouseEvent", { type, ...at, button: "left", clickCount: 1 });
    await mouse("mousePressed");
    await Bun.sleep(ms);
    await mouse("mouseReleased");
  }

  flip = (label: string) =>
    this.until(`a switch called "${label}"`, () =>
      this.view.evaluate<boolean>(`(() => {
        const field = [...document.querySelectorAll("input[type=checkbox]")].find((node) =>
          node.closest("label, div")?.innerText.includes(${JSON.stringify(label)}) || node.labels?.[0]?.innerText.includes(${JSON.stringify(label)}));
        field?.click();
        return Boolean(field);
      })()`),
    );

  async type(label: string, text: string) {
    const at = await this.until(`a field called "${label}"`, () =>
      this.view.evaluate<{ x: number; y: number } | null>(`(() => {
        const field = [...document.querySelectorAll("input, select, textarea")].find((node) =>
          (node.getAttribute("aria-label") ?? node.labels?.[0]?.innerText) === ${JSON.stringify(label)});
        if (!field || document.getAnimations().some((a) => a.playState === "running" && a.effect?.getComputedTiming().iterations !== Infinity)) return null;
        field.scrollIntoView({ block: "center" });
        const box = field.getBoundingClientRect();
        return { x: box.x + 24, y: box.y + box.height / 2 };
      })()`),
    );
    await this.view.click(at.x, at.y);
    await this.view.type(text);
  }

  sees = (text: string) =>
    this.until(`"${text}"`, () =>
      this.view.evaluate<boolean>(`document.body?.innerText.includes(${JSON.stringify(text)})`),
    );

  installed = () =>
    this.until("the offline copy", () =>
      this.view.evaluate<boolean>("Boolean(navigator.serviceWorker.controller)"),
    );

  kept = (key: string) =>
    this.until(`${key} kept on the phone`, () =>
      this.view.evaluate<boolean>(`new Promise((done) => {
        const opening = indexedDB.open("howzat");
        opening.onsuccess = () => {
          const reading = opening.result.transaction("pairs").objectStore("pairs").get("cache");
          reading.onsuccess = () => {
            opening.result.close();
            const queries = reading.result?.value.queries ?? [];
            done(queries.some((query) => query.queryHash === ${JSON.stringify(key)}));
          };
        };
      })`),
    );

  cutOff = (offline: boolean) =>
    this.view.cdp("Network.emulateNetworkConditions", {
      offline,
      latency: 0,
      downloadThroughput: -1,
      uploadThroughput: -1,
    });

  async settled() {
    await this.until("a finished screen", () =>
      this.view.evaluate<boolean>(
        '!document.querySelector(".hz-skel, [aria-busy=true]") && Boolean(document.querySelector("h1"))',
      ),
    );
    await this.view.evaluate(
      "Promise.all(document.getAnimations().map((a) => a.effect?.getComputedTiming().iterations === Infinity ? 0 : a.finished.catch(() => 0)))",
    );
  }

  async enlarge() {
    await this.view.cdp("Emulation.setDeviceMetricsOverride", {
      width: 390,
      height: 844,
      deviceScaleFactor: 1,
      mobile: true,
    });
    await this.view.evaluate(`(() => {
      const sizes = [...document.querySelectorAll("body *")].map((node) => {
        const { fontSize, lineHeight } = getComputedStyle(node);
        return [node, Number.parseFloat(fontSize), Number.parseFloat(lineHeight)];
      });
      for (const [node, font, line] of sizes) {
        node.style.fontSize = font * 2 + "px";
        if (line) node.style.lineHeight = line * 2 + "px";
      }
    })()`);
  }

  async reach(name: string): Promise<boolean> {
    for (let i = 0; i < 80; i++) {
      const found = await this.view.evaluate<boolean>(
        `(document.activeElement?.textContent ?? "").trim() === ${JSON.stringify(name)}`,
      );
      if (found) return true;
      await this.view.press("Tab");
    }
    return false;
  }

  close = () => this.view.close();
}
