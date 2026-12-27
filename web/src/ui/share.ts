import { phone } from "../lib/phone";
import { t } from "../strings.en";
import { toast } from "./toast";

async function hand(what: string, title: string, data: ShareData) {
  if (phone) return phone.share(what, title);
  if (navigator.share && matchMedia("(pointer: coarse)").matches) {
    await navigator.share(data).catch(() => undefined);
    return;
  }
  await navigator.clipboard.writeText(what);
  toast({ title: t.common.copied });
}

export const shareLink = (url: string, title: string) => hand(url, title, { url, title });
export const shareText = (text: string, title: string) => hand(text, title, { text, title });
