import { phone } from "../lib/phone";
import { send } from "./queries";

export type PushState = "on" | "off" | "blocked" | "install" | "unsupported";

const installed = () =>
  matchMedia("(display-mode: standalone)").matches ||
  (navigator as { standalone?: boolean }).standalone === true;

const apple = () => /iPhone|iPad|iPod/.test(navigator.userAgent);

export async function pushState(): Promise<PushState> {
  if (phone || !("PushManager" in window) || !("serviceWorker" in navigator))
    return apple() && !installed() ? "install" : "unsupported";
  if (Notification.permission === "denied") return "blocked";
  const registration = await navigator.serviceWorker.getRegistration();
  return (await registration?.pushManager.getSubscription()) ? "on" : "off";
}

export async function turnOnPush(key: string): Promise<PushState> {
  if ((await Notification.requestPermission()) !== "granted") return pushState();
  const registration = await navigator.serviceWorker.ready;
  const subscription = await registration.pushManager.subscribe({
    userVisibleOnly: true,
    applicationServerKey: key,
  });
  const { endpoint, keys } = subscription.toJSON();
  await send("PUT", "/me/push", { endpoint, p256dh: keys?.p256dh, auth: keys?.auth });
  return "on";
}

export async function turnOffPush(): Promise<PushState> {
  const registration = await navigator.serviceWorker.getRegistration();
  const subscription = await registration?.pushManager.getSubscription();
  if (subscription) {
    await send("DELETE", "/me/push", { endpoint: subscription.endpoint, p256dh: "", auth: "" });
    await subscription.unsubscribe();
  }
  return pushState();
}
