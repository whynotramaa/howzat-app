const renamed: Record<string, string> = {
  Calcutta: "Kolkata",
  Katmandu: "Kathmandu",
  Rangoon: "Yangon",
  Saigon: "Ho Chi Minh City",
  Kiev: "Kyiv",
};

function labelOf(zone: string): string {
  const parts = zone.split("/").map((part) => part.replaceAll("_", " "));
  const place = parts.pop() ?? zone;
  const city = renamed[place] ?? place;
  return parts.length > 0 ? `${city}, ${parts.join(", ")}` : city;
}

export const zoneHere = () => Intl.DateTimeFormat().resolvedOptions().timeZone || "UTC";

export function zoneChoices(current: string) {
  const zones = new Set([current, zoneHere(), ...Intl.supportedValuesOf("timeZone"), "UTC"]);
  return [...zones]
    .filter(Boolean)
    .map((value) => ({ value, label: labelOf(value) }))
    .sort((a, b) => a.label.localeCompare(b.label));
}

const currencies = {
  IN: "INR",
  US: "USD",
  GB: "GBP",
  AE: "AED",
  AU: "AUD",
  ZA: "ZAR",
  LK: "LKR",
  BD: "BDT",
  PK: "PKR",
  NP: "NPR",
  IE: "EUR",
} as Record<string, string>;

export const currencyHere = () =>
  currencies[new Intl.Locale(navigator.language).region ?? ""] ?? "INR";

export function currencyChoices() {
  const names = new Intl.DisplayNames("en", { type: "currency" });
  return Object.values(currencies).map((value) => ({
    value,
    label: `${names.of(value)} (${value})`,
  }));
}
