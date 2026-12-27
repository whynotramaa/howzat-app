import { useEffect } from "react";
import { phone } from "./phone";

export function useAwake() {
  useEffect(() => {
    if (phone) {
      phone.awake(true);
      return () => phone?.awake(false);
    }
    let lock: WakeLockSentinel | undefined;
    let done = false;
    const hold = async () => {
      if (done || document.visibilityState !== "visible" || !("wakeLock" in navigator)) return;
      const next = await navigator.wakeLock.request("screen").catch(() => undefined);
      if (done) void next?.release();
      else lock = next;
    };
    void hold();
    document.addEventListener("visibilitychange", hold);
    return () => {
      done = true;
      document.removeEventListener("visibilitychange", hold);
      void lock?.release();
    };
  }, []);
}
