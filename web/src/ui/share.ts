import { phone } from "../lib/phone";
import { t } from "../strings.en";
import { toast } from "./toast";

export async function shareLink(url: string, title: string) {
  if (phone) return phone.share(url, title);
  if (navigator.share && matchMedia("(pointer: coarse)").matches) {
    await navigator.share({ url, title }).catch(() => undefined);
    return;
  }
  await navigator.clipboard.writeText(url);
  toast({ title: t.common.copied });
}
