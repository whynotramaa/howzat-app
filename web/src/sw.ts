export {};

declare const self: ServiceWorkerGlobalScope & {
  __WB_MANIFEST: { url: string; revision: string | null }[];
};

type Message = { id: string; title: string; body: string; link: string };

const shell = "/";
const files = self.__WB_MANIFEST.map((file) => ({
  ...file,
  url: file.url === "index.html" ? shell : file.url,
}));
const stamp = files.map((file) => file.url + (file.revision ?? "")).join("|");

async function nameOf(text: string): Promise<string> {
  const hash = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(text));
  return `howzat-${Array.from(new Uint8Array(hash).slice(0, 8), (b) => b.toString(16)).join("")}`;
}

const cacheName = nameOf(stamp);
const known = new Set(files.map((file) => new URL(file.url, self.location.origin).pathname));

async function install() {
  const cache = await caches.open(await cacheName);
  await cache.addAll(
    files.map((file) => new Request(file.url, { cache: file.revision ? "reload" : "default" })),
  );
}

async function clean() {
  const current = await cacheName;
  const names = await caches.keys();
  await Promise.all(names.filter((name) => name !== current).map((name) => caches.delete(name)));
  await self.clients.claim();
}

const portrait = /^\/assets\/[^/]+\.webp$/;

async function remember(request: Request, path: string): Promise<Response> {
  const cache = await caches.open(await cacheName);
  const saved = await cache.match(path);
  if (saved) return saved;
  const fresh = await fetch(request);
  if (fresh.ok) await cache.put(path, fresh.clone());
  return fresh;
}

async function answer(request: Request, path: string): Promise<Response> {
  const cache = await caches.open(await cacheName);
  return (await cache.match(path)) ?? fetch(request);
}

self.addEventListener("install", (event) => event.waitUntil(install()));
self.addEventListener("activate", (event) => event.waitUntil(clean()));
self.addEventListener("message", (event) => {
  if (event.data === "activate") void self.skipWaiting();
});

self.addEventListener("fetch", (event) => {
  const { request } = event;
  const url = new URL(request.url);
  if (request.method !== "GET" || url.origin !== self.location.origin) return;
  if (url.pathname.startsWith("/api/")) return;
  if (request.mode === "navigate") event.respondWith(answer(request, shell));
  else if (known.has(url.pathname)) event.respondWith(answer(request, url.pathname));
  else if (portrait.test(url.pathname)) event.respondWith(remember(request, url.pathname));
});

self.addEventListener("push", (event) => {
  const message = event.data?.json() as Message | undefined;
  if (!message) return;
  event.waitUntil(
    self.registration.showNotification(message.title, {
      body: message.body,
      tag: message.id,
      icon: "/icons/192.png",
      badge: "/icons/badge.png",
      data: message.link,
    }),
  );
});

async function show(link: string) {
  const target = new URL(link || "/", self.location.origin).href;
  const windows = await self.clients.matchAll({ type: "window" });
  const existing = windows[0];
  if (!existing) return self.clients.openWindow(target);
  await existing.focus();
  return existing.navigate(target);
}

self.addEventListener("notificationclick", (event) => {
  event.notification.close();
  event.waitUntil(show(event.notification.data as string));
});
