const locale = "en-IN";
const minute = 60_000;
const day = 86_400_000;

const format = (options: Intl.DateTimeFormatOptions) => {
  const cache = new Map<string, Intl.DateTimeFormat>();
  return (at: Date | string, zone?: string) => {
    const key = zone ?? "";
    let formatter = cache.get(key);
    if (!formatter) {
      formatter = new Intl.DateTimeFormat(locale, { ...options, timeZone: zone || undefined });
      cache.set(key, formatter);
    }
    return formatter.format(typeof at === "string" ? parse(at) : at);
  };
};

const parse = (text: string) => new Date(text.length === 10 ? `${text}T00:00:00` : text);

export const clock = format({ hour: "2-digit", minute: "2-digit", hour12: false });
export const shortDay = format({ weekday: "short", day: "numeric", month: "short" });
export const dayMonth = format({ day: "numeric", month: "short" });
export const longDay = format({ weekday: "long", day: "numeric", month: "long" });
export const fullDate = format({ day: "numeric", month: "short", year: "numeric" });
export const monthOf = format({ month: "long", year: "numeric" });
export const weekday = format({ weekday: "short" });
export const dateAndTime = format({
  weekday: "short",
  day: "numeric",
  month: "short",
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
});

export function isoDay(at: Date, zone?: string): string {
  return new Intl.DateTimeFormat("en-CA", { timeZone: zone || undefined }).format(at);
}

export function addDays(iso: string, days: number): string {
  const at = new Date(`${iso}T00:00:00Z`);
  at.setUTCDate(at.getUTCDate() + days);
  return at.toISOString().slice(0, 10);
}

export function ageOn(born: string, now = new Date()): number {
  const birth = parse(born);
  const years = now.getFullYear() - birth.getFullYear();
  const had =
    now.getMonth() > birth.getMonth() ||
    (now.getMonth() === birth.getMonth() && now.getDate() >= birth.getDate());
  return had ? years : years - 1;
}

const relative = new Intl.RelativeTimeFormat("en", { numeric: "auto" });

export function ago(at: Date | string): string {
  const gap = (typeof at === "string" ? parse(at) : at).getTime() - Date.now();
  const size = Math.abs(gap);
  if (size < minute) return relative.format(0, "minute");
  if (size < 60 * minute) return relative.format(Math.round(gap / minute), "minute");
  if (size < day) return relative.format(Math.round(gap / (60 * minute)), "hour");
  if (size < 7 * day) return relative.format(Math.round(gap / day), "day");
  return shortDay(at);
}

export function money(minor: number, currency: string): string {
  const formatter = new Intl.NumberFormat(locale, { style: "currency", currency });
  const places = formatter.resolvedOptions().maximumFractionDigits ?? 2;
  const amount = minor / 10 ** places;
  return new Intl.NumberFormat(locale, {
    style: "currency",
    currency,
    minimumFractionDigits: Number.isInteger(amount) ? 0 : places,
  }).format(amount);
}

export function toMinor(text: string, currency: string): number | undefined {
  const places =
    new Intl.NumberFormat(locale, { style: "currency", currency }).resolvedOptions()
      .maximumFractionDigits ?? 2;
  const [, whole, part = ""] = text.replace(/[,\s]/g, "").match(/^(\d+)(?:\.(\d+))?$/) ?? [];
  if (!whole || part.length > places) return undefined;
  return Number(whole + part.padEnd(places, "0"));
}

const grouping = new Intl.NumberFormat(locale);
export const grouped = (value: number) => grouping.format(value);

export const percent = (part: number, whole: number) =>
  whole === 0 ? "0%" : `${Math.round((part / whole) * 100)}%`;

export const firstName = (name: string) => name.split(" ")[0] ?? name;

export function atZone(day: string, time: string, zone: string): string {
  const wanted = Date.parse(`${day}T${time}:00Z`);
  const shown = (at: number) => {
    const parts = new Intl.DateTimeFormat("en-CA", {
      timeZone: zone || undefined,
      dateStyle: "short",
      timeStyle: "medium",
      hourCycle: "h23",
    }).format(at);
    return Date.parse(`${parts.replace(", ", "T")}Z`);
  };
  const first = wanted - (shown(wanted) - wanted);
  return new Date(first - (shown(first) - wanted)).toISOString();
}

const roomyTitle = 24;
const roomyName = 12;

function initials(name: string): string {
  const words = name.split(/[\s-]+/).filter(Boolean);
  if (name.length <= roomyName || words.length < 2) return name;
  return words.map((word) => (/^\d+$/.test(word) ? word : word.slice(0, 1).toUpperCase())).join("");
}

export function shortTitle(title: string, home = "", away = ""): string {
  if (title.length <= roomyTitle || title !== `${home} v ${away}`) return title;
  const [one, two] = [initials(home), initials(away)];
  return one === two ? title : `${one} v ${two}`;
}
