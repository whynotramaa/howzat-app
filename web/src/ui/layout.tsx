import type { InfiniteData, UseInfiniteQueryResult, UseQueryResult } from "@tanstack/react-query";
import { Link, useRouter } from "@tanstack/react-router";
import { type ReactNode, useEffect } from "react";
import { denied, explain, missing } from "../data/problems";
import { ago } from "../lib/format";
import { useOnline } from "../lib/online";
import { t } from "../strings.en";
import { Button, IconButton } from "./controls";
import { Icon, type IconName } from "./icon";

export type Sky = "ember" | "ocean" | "pitch" | "plum" | "gold" | "none";

export function Page({
  title,
  help,
  heading,
  back,
  actions,
  sky = "none",
  wide = false,
  children,
}: {
  title: string;
  help?: ReactNode;
  heading?: ReactNode;
  back?: boolean | string;
  actions?: ReactNode;
  sky?: Sky;
  wide?: boolean;
  children: ReactNode;
}) {
  const router = useRouter();
  useEffect(() => {
    document.title = `${title} · Howzat`;
  }, [title]);
  const leave = () => {
    if (typeof back === "string" || !router.history.canGoBack())
      void router.navigate({ to: typeof back === "string" ? back : "/" });
    else router.history.back();
  };
  return (
    <main className={`hz-sky ${sky}${wide ? " wide" : ""}`}>
      {(back || actions || heading === undefined) && (
        <div className="hz-top">
          <div className="hz-head">
            {back && <IconButton icon="ChevronLeft" label={t.common.back} onClick={leave} />}
            {heading === undefined ? (
              <h1 className={`hz-h ${back ? "type-title-lg" : "type-title-xl"}`}>{title}</h1>
            ) : (
              <span className="hz-grow" />
            )}
            {actions && <div className="acts">{actions}</div>}
          </div>
          {heading === undefined && help && <p className="hz-lead">{help}</p>}
        </div>
      )}
      {heading}
      <div className="hz-col gap-4">{children}</div>
    </main>
  );
}

export function Section({
  title,
  help,
  action,
  children,
}: {
  title: string;
  help?: ReactNode;
  action?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className="hz-col mt-4">
      <div>
        <div className="hz-row hz-between">
          <h2 className="hz-h type-title">{title}</h2>
          {action}
        </div>
        {help && <p className="type-callout text-muted m-0 mt-1">{help}</p>}
      </div>
      {children}
    </section>
  );
}

export function More({ to, children }: { to: string; children: ReactNode }) {
  return (
    <Link to={to} className="hz-link min-h-12 inline-flex items-center">
      {children}
    </Link>
  );
}

type Row = {
  lead?: ReactNode;
  title: ReactNode;
  sub?: ReactNode;
  end?: ReactNode;
  to?: string;
  onPick?: () => void;
  pressed?: boolean;
};

export function Row({ lead, title, sub, end, to, onPick, pressed }: Row) {
  const inside = (
    <>
      {lead}
      <span className="hz-grow">
        <span className="t wrap-anywhere block">{title}</span>
        {sub && <span className="s wrap-anywhere block">{sub}</span>}
      </span>
      {end}
      {to && (
        <span className="hz-faint">
          <Icon name="ChevronRight" />
        </span>
      )}
    </>
  );
  if (to)
    return (
      <Link to={to} className="hz-li">
        {inside}
      </Link>
    );
  if (onPick)
    return (
      <button type="button" className="hz-li" onClick={onPick} aria-pressed={pressed}>
        {inside}
      </button>
    );
  return <div className="hz-li">{inside}</div>;
}

export const DownloadRow = ({
  title,
  sub,
  busy,
  onPick,
}: {
  title: string;
  sub: string;
  busy: boolean;
  onPick: () => void;
}) => (
  <Row
    title={title}
    sub={sub}
    onPick={busy ? undefined : onPick}
    end={busy ? <span className="hz-spin" /> : <Icon name="FileDown" />}
  />
);

export const Tile = ({ name }: { name: IconName }) => (
  <span className="hz-tile">
    <Icon name={name} />
  </span>
);

export const List = ({ children }: { children: ReactNode }) => (
  <div className="hz-list">{children}</div>
);

export const Card = ({ children, raised }: { children: ReactNode; raised?: boolean }) => (
  <div className={`hz-card${raised ? " raised" : ""}`}>{children}</div>
);

export const Fold = ({ title, children }: { title: ReactNode; children: ReactNode }) => (
  <details className="hz-card hz-fold">
    <summary>
      <span className="hz-grow min-w-0">{title}</span>
      <Icon name="ChevronDown" />
    </summary>
    {children}
  </details>
);

type Tone = "good" | "warn" | "bad" | "info" | "live" | "draft" | "plain";

export const Badge = ({
  tone = "plain",
  icon,
  children,
}: {
  tone?: Tone;
  icon?: IconName;
  children: ReactNode;
}) => (
  <span className={`hz-badge ${tone}`}>
    {icon && <Icon name={icon} />}
    {children}
  </span>
);

export const Banner = ({
  tone = "plain",
  icon,
  action,
  children,
}: {
  tone?: "good" | "warn" | "bad" | "info" | "plain";
  icon?: IconName;
  action?: ReactNode;
  children: ReactNode;
}) => (
  <div className={`hz-banner ${tone}`} role="status">
    {icon && <Icon name={icon} />}
    <span className="hz-grow">{children}</span>
    {action}
  </div>
);

export const Empty = ({
  icon = "Inbox",
  title,
  children,
  action,
}: {
  icon?: IconName;
  title: string;
  children?: ReactNode;
  action?: ReactNode;
}) => (
  <div className="hz-empty">
    <span className="hz-muted">
      <Icon name={icon} size={32} />
    </span>
    <h2 className="hz-h type-title">{title}</h2>
    {children && <p>{children}</p>}
    {action}
  </div>
);

export const Skeleton = ({ rows = 4 }: { rows?: number }) => (
  <div className="hz-col" role="status" aria-label={t.common.loading}>
    {Array.from({ length: rows }, (_, i) => i).map((i) => (
      <div key={i} className="hz-skel h-16" />
    ))}
  </div>
);

export const Stat = ({
  label,
  value,
  unit,
  note,
}: {
  label: string;
  value: ReactNode;
  unit?: string;
  note?: ReactNode;
}) => (
  <div className="hz-stat">
    <span className="k">{label}</span>
    <span className="v">
      {value}
      {unit && <small>{unit}</small>}
    </span>
    {note && <span className="c">{note}</span>}
  </div>
);

function Trouble({ error, retry }: { error: unknown; retry: () => void }) {
  if (denied(error))
    return (
      <Empty icon="Lock" title={t.states.denied}>
        {t.states.deniedHelp}
      </Empty>
    );
  if (missing(error))
    return (
      <Empty icon="Search" title={t.states.missing}>
        {t.states.missingHelp}
      </Empty>
    );
  return (
    <Empty
      icon={navigator.onLine ? "CircleAlert" : "WifiOff"}
      title={navigator.onLine ? t.states.failed : t.states.offline}
      action={
        <Button icon="RefreshCw" onClick={retry}>
          {t.common.tryAgain}
        </Button>
      }
    >
      {explain(error)}
    </Empty>
  );
}

const stale = 60_000;

export function Loaded<T>({
  from,
  rows,
  children,
}: {
  from: UseQueryResult<T>;
  rows?: number;
  children: (data: T) => ReactNode;
}) {
  const online = useOnline();
  if (from.data === undefined || (from.isError && (denied(from.error) || missing(from.error)))) {
    if (from.isError) return <Trouble error={from.error} retry={() => void from.refetch()} />;
    return <Skeleton rows={rows} />;
  }
  const behind = (!online || from.isError) && Date.now() - from.dataUpdatedAt > stale;
  return (
    <>
      {behind && (
        <Banner icon="WifiOff">{t.states.lastSynced(ago(new Date(from.dataUpdatedAt)))}</Banner>
      )}
      {children(from.data)}
    </>
  );
}

export function Paged<Row>({
  from,
  children,
}: {
  from: UseInfiniteQueryResult<InfiniteData<Row[]>>;
  children: (rows: Row[]) => ReactNode;
}) {
  return (
    <>
      <Loaded from={from}>{(data) => children(data.pages.flat())}</Loaded>
      {from.hasNextPage && (
        <Button full busy={from.isFetchingNextPage} onClick={() => void from.fetchNextPage()}>
          {t.common.older}
        </Button>
      )}
    </>
  );
}
