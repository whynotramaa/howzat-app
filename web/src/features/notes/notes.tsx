import { useQuery } from "@tanstack/react-query";
import type { Shared } from "../../data/gen/notes";
import { read } from "../../data/queries";
import { t } from "../../strings.en";
import { Empty, Loaded, Page } from "../../ui/layout";
import { NoteCard } from "./note-card";

export function Notes() {
  const notes = useQuery(read<Shared[]>("/me/notes"));
  return (
    <Page title={t.notes.title} back="/progress">
      <Loaded from={notes}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="MessageSquare" title={t.notes.empty}>
              {t.notes.emptyHelp}
            </Empty>
          ) : (
            rows.map((note) => <NoteCard key={note.id} note={note} />)
          )
        }
      </Loaded>
    </Page>
  );
}
