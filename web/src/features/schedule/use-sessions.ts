import { useQuery } from "@tanstack/react-query";
import type { SessionView } from "../../data/gen/schedule";
import { read } from "../../data/queries";
import { addDays, isoDay } from "../../lib/format";

export function useSessions(
  academy: string | undefined,
  zone: string,
  first: string,
  days: number,
) {
  const from = `${addDays(first, -1)}T00:00:00Z`;
  const to = `${addDays(first, days + 1)}T00:00:00Z`;
  return useQuery({
    ...read<SessionView[]>(`/academies/${academy}/sessions?from=${from}&to=${to}`),
    enabled: Boolean(academy),
    select: (rows) =>
      rows.filter((row) => {
        const day = isoDay(new Date(row.starts_at), zone);
        return day >= first && day < addDays(first, days);
      }),
  });
}
