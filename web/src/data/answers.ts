import type { InfiniteData } from "@tanstack/react-query";
import { post, replaceable } from "./outbox";
import { keyOf, queryClient } from "./queries";

type Answer = "in" | "out";
type Row = { id: string };

function patch(path: string, id: string, change: Record<string, string>) {
  const mark = (rows: Row[]) => rows.map((row) => (row.id === id ? { ...row, ...change } : row));
  queryClient.setQueriesData<Row[] | InfiniteData<Row[]>>({ queryKey: keyOf(path) }, (data) => {
    if (Array.isArray(data)) return mark(data);
    return data?.pages ? { ...data, pages: data.pages.map(mark) } : data;
  });
}

export async function answerSession(academy: string, session: string, answer: Answer) {
  const path = `/academies/${academy}/sessions`;
  patch(path, session, { answer });
  await replaceable({
    lane: "answers",
    label: "Availability",
    method: "PUT",
    path: `${path}/${session}/availability`,
    body: { answer },
    refresh: [path],
  });
}

export async function answerMatch(match: string, answer: Answer) {
  patch("/matches", match, { answer });
  await replaceable({
    lane: "answers",
    label: "Availability",
    method: "PUT",
    path: `/matches/${match}/availability`,
    body: { answer },
    refresh: ["/matches"],
  });
}

export async function understand(note: string) {
  patch("/me/notes", note, { understood_at: new Date().toISOString() });
  await post({
    lane: "answers",
    label: "Note marked as understood",
    method: "POST",
    path: `/notes/${note}/understood`,
    refresh: ["/me/notes"],
  });
}
