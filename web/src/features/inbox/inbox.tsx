import { useInfiniteQuery, useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useEffect } from "react";
import { useMe, usePlace } from "../../app/session";
import { request } from "../../data/client";
import type { ListAnnouncementsRow, Notification } from "../../data/gen/db";
import type { Page as InboxPage } from "../../data/gen/inbox";
import { read, send, useSave } from "../../data/queries";
import { ago } from "../../lib/format";
import { t } from "../../strings.en";
import { Button, LinkButton } from "../../ui/controls";
import { Icon, type IconName } from "../../ui/icon";
import { Card, Empty, List, Loaded, Page } from "../../ui/layout";

const icons: Record<string, IconName> = {
  reminder: "AlarmClock",
  change: "Clock",
  note: "MessageSquare",
  join: "UserPlus",
  report: "FileText",
  fee: "Receipt",
  result: "Trophy",
  announcement: "Send",
};

function Item({ note }: { note: Notification }) {
  return (
    <Link to={note.link || "/inbox"} className="hz-li">
      <span className="hz-av grid place-items-center">
        <Icon name={icons[note.kind] ?? "Inbox"} />
      </span>
      <span className="hz-grow">
        <span className={`block wrap-anywhere ${note.read_at ? "" : "font-semibold"}`}>
          {note.title}
        </span>
        <span className="s block">
          {[note.body, ago(note.created_at)].filter(Boolean).join(". ")}
        </span>
      </span>
      {!note.read_at && (
        <span className="hz-badge info" role="img" aria-label={t.inbox.unread}>
          {t.inbox.new}
        </span>
      )}
    </Link>
  );
}

export function Inbox() {
  const me = useMe();
  const inbox = useInfiniteQuery({
    queryKey: ["me", "notifications"],
    queryFn: ({ pageParam, signal }) =>
      request<InboxPage>(`/me/notifications?limit=30&before=${pageParam}`, { signal }),
    initialPageParam: "",
    getNextPageParam: (last) => last.next || undefined,
  });
  const { mutate: markRead } = useSave(
    (upto: string) => send("POST", "/me/notifications/read", { upto }),
    {
      refresh: ["/me"],
      quiet: true,
    },
  );
  const newest = inbox.data?.pages[0]?.items[0];
  const unread = me.unread > 0 && !me.read_only;
  useEffect(() => {
    if (!newest || !unread) return;
    const timer = setTimeout(() => markRead(newest.created_at), 1500);
    return () => clearTimeout(timer);
  }, [newest, unread, markRead]);
  const items = inbox.data?.pages.flatMap((page) => page.items) ?? [];
  return (
    <Page title={t.nav.inbox}>
      <Loaded from={inbox}>
        {() =>
          items.length === 0 ? (
            <Empty title={t.inbox.empty}>{t.inbox.emptyHelp}</Empty>
          ) : (
            <List>
              {items.map((note) => (
                <Item key={note.id} note={note} />
              ))}
            </List>
          )
        }
      </Loaded>
      {inbox.hasNextPage && (
        <Button full busy={inbox.isFetchingNextPage} onClick={() => void inbox.fetchNextPage()}>
          {t.inbox.older}
        </Button>
      )}
    </Page>
  );
}

export function Announcements() {
  const { academy, side } = usePlace();
  const path = `/academies/${academy?.id}/announcements`;
  const list = useQuery({ ...read<ListAnnouncementsRow[]>(path), enabled: Boolean(academy) });
  const { mutate: see } = useSave(() => send("POST", `${path}/seen`), { quiet: true });
  const loaded = Boolean(list.data);
  useEffect(() => {
    if (loaded) see();
  }, [loaded, see]);
  const staff = side !== "player";
  return (
    <Page
      title={t.news.title}
      back
      actions={
        staff && (
          <LinkButton to="/announcements/new" kind="primary" size="sm" icon="Plus">
            {t.news.add}
          </LinkButton>
        )
      }
    >
      <Loaded from={list}>
        {(rows) =>
          rows.length === 0 ? (
            <Empty icon="Send" title={t.news.empty}>
              {staff ? t.news.emptyStaff : t.news.emptyPlayer}
            </Empty>
          ) : (
            rows.map((item) => (
              <Card key={item.id}>
                <h2 className="hz-h type-title wrap-anywhere">{item.title}</h2>
                {item.body && <p className="my-2 whitespace-pre-line wrap-anywhere">{item.body}</p>}
                <p className="type-callout text-muted m-0">
                  {t.notes.from(item.author, ago(item.created_at))}
                  {staff && `. ${t.news.seen(item.seen, item.sent)}`}
                </p>
              </Card>
            ))
          )
        }
      </Loaded>
    </Page>
  );
}
