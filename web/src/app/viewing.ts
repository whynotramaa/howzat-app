import { setViewAs } from "../data/client";
import type { ViewTicket } from "../data/gen/admin";
import { pauseCache, queryClient, send } from "../data/queries";
import { createStore } from "../lib/store";

export const viewing = createStore<ViewTicket | undefined>(undefined);

export function startViewing(ticket: ViewTicket) {
  pauseCache();
  setViewAs(ticket.id);
  viewing.set(ticket);
  void queryClient.resetQueries();
}

export async function stopViewing() {
  setViewAs("");
  await send("DELETE", "/admin/views").catch(() => undefined);
  window.location.assign("/admin");
}
