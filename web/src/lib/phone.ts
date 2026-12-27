type Phone = {
  share(url: string, title: string): void;
  keep(name: string, type: string, base64: string, share: boolean): void;
  awake(on: boolean): void;
  paper(color: string): void;
  canMove(): boolean;
  move(): void;
  speak?(text: string): void;
  hush?(): void;
};

declare global {
  interface Window {
    howzatPhone?: Phone;
    howzatBack?: () => boolean;
  }
}

export const phone = window.howzatPhone;

export function paintBars(color: string) {
  document.querySelector('meta[name="theme-color"]')?.setAttribute("content", color);
  phone?.paper(color);
}

window.howzatBack = () => {
  const top = [...document.querySelectorAll("dialog[open]")].at(-1);
  top?.dispatchEvent(new Event("cancel", { cancelable: true }));
  return Boolean(top);
};

const base64 = (file: Blob) =>
  new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result).split(",")[1] ?? "");
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(file);
  });

export async function saveFile(file: File) {
  if (phone) return phone.keep(file.name, file.type, await base64(file), false);
  const link = document.createElement("a");
  link.href = URL.createObjectURL(file);
  link.download = file.name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 60_000);
}

export async function shareFile(file: File) {
  if (phone) return phone.keep(file.name, file.type, await base64(file), true);
  if (navigator.canShare?.({ files: [file] })) return navigator.share({ files: [file] });
  return saveFile(file);
}
