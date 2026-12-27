import { useInfiniteQuery } from "@tanstack/react-query";
import { t } from "../../strings.en";
import { Empty, Page, Paged } from "../../ui/layout";
import { NoteCard, sharedNotes } from "./note-card";

export function Notes() {
  const notes = useInfiniteQuery(sharedNotes("/me/notes"));
  return (
    <Page title={t.notes.title} help={t.help.notes} back="/progress">
      <Paged from={notes}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="MessageSquare" title={t.notes.empty}>
              {t.notes.emptyHelp}
            </Empty>
          ) : (
            rows.map((note) => <NoteCard key={note.id} note={note} />)
          )
        }
      </Paged>
    </Page>
  );
}
