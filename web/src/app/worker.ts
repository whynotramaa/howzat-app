import { phone } from "../lib/phone";
import { t } from "../strings.en";
import { toast } from "../ui/toast";

function offer(waiting: ServiceWorker) {
  toast({
    title: t.nav.newVersion,
    tone: "warn",
    action: { label: t.nav.reload, run: () => waiting.postMessage("activate") },
  });
}

export function startWorker() {
  if (!import.meta.env.PROD || phone || !("serviceWorker" in navigator)) return;
  const updating = Boolean(navigator.serviceWorker.controller);
  navigator.serviceWorker.addEventListener("controllerchange", () => {
    if (updating) window.location.reload();
  });
  void navigator.serviceWorker.register("/sw.js").then((registration) => {
    if (registration.waiting) offer(registration.waiting);
    registration.addEventListener("updatefound", () => {
      const next = registration.installing;
      next?.addEventListener("statechange", () => {
        if (next.state === "installed" && navigator.serviceWorker.controller) offer(next);
      });
    });
  });
}
