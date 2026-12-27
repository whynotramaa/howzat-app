import { useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { useVoice } from "../../app/info";
import { usePlace } from "../../app/session";
import type { StudentRow } from "../../data/gen/academy";
import { OpensBefore, StaysAfter } from "../../data/gen/notes";
import { read } from "../../data/queries";
import { isoDay } from "../../lib/format";
import { useSessions } from "../schedule/use-sessions";

const minute = 60_000;

function useMinute() {
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), minute / 2);
    return () => clearInterval(timer);
  }, []);
  return now;
}

export function useCoaching() {
  const { academy } = usePlace();
  const voice = useVoice();
  const now = useMinute();
  const coach = voice && Boolean(academy?.roles.includes("coach"));
  const zone = academy?.timezone ?? "";
  const sessions = useSessions(
    coach ? academy?.id : undefined,
    zone,
    isoDay(new Date(now), zone),
    14,
  );
  const batches = coach
    ? (sessions.data ?? [])
        .filter(
          (s) =>
            s.status === "scheduled" &&
            now >= Date.parse(s.starts_at) - OpensBefore * minute &&
            now <= Date.parse(s.ends_at) + StaysAfter * minute,
        )
        .map((s) => s.batch_id)
    : [];
  return { coach, batches, live: batches.length > 0 };
}

export function useCanTalkTo(person: string) {
  const { academy } = usePlace();
  const { batches, live } = useCoaching();
  const people = useQuery({
    ...read<StudentRow[]>(`/academies/${academy?.id}/people`),
    enabled: live && Boolean(person),
  });
  return Boolean(
    people.data?.find((p) => p.id === person)?.batches.some((batch) => batches.includes(batch)),
  );
}
