import { useCallback, useEffect, useState } from "react";
import type { AppInfo } from "./api/types.gen";
import { strings } from "./strings.en";

export function App() {
  const [info, setInfo] = useState<AppInfo>();
  const [failed, setFailed] = useState(false);

  const load = useCallback(async () => {
    setFailed(false);
    try {
      const res = await fetch("/api/v1/app");
      if (!res.ok) throw new Error(String(res.status));
      const next: AppInfo = await res.json();
      document.title = next.name;
      setInfo(next);
    } catch {
      setFailed(true);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  if (failed) {
    return (
      <main className="mx-auto max-w-md p-6">
        <p role="alert">{strings.loadFailed}</p>
        <button
          type="button"
          onClick={load}
          className="mt-4 min-h-12 rounded-control bg-accent px-5 font-medium text-paper"
        >
          {strings.retry}
        </button>
      </main>
    );
  }
  if (!info) {
    return (
      <main className="mx-auto max-w-md p-6 text-muted">
        <p role="status">{strings.loading}</p>
      </main>
    );
  }
  return (
    <main className="mx-auto max-w-md p-6">
      <h1 className="font-semibold text-3xl">{info.name}</h1>
      <h2 className="mt-8 font-medium text-muted">{strings.sports}</h2>
      <ul className="mt-2 divide-y divide-line border-line border-y">
        {info.sports.map((sport) => (
          <li key={sport.id} className="flex min-h-12 items-center justify-between">
            <span>{strings.sportNames[sport.id] ?? sport.id}</span>
            <span className={sport.enabled ? "text-good" : "text-muted"}>
              {sport.enabled ? strings.available : strings.comingSoon}
            </span>
          </li>
        ))}
      </ul>
    </main>
  );
}
