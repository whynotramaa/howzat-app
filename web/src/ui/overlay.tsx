import {
  createContext,
  type ReactNode,
  useContext,
  useEffect,
  useEffectEvent,
  useRef,
  useState,
} from "react";
import { t } from "../strings.en";
import { Button, IconButton } from "./controls";
import { Icon, type IconName } from "./icon";
import { onDrag, rubber, spring } from "./motion";

const leaving = 400;

const Closer = createContext<() => void>(() => undefined);
export const useCloser = () => useContext(Closer);

type OverlayProps = {
  open: boolean;
  onClose: () => void;
  title: string;
  children: ReactNode;
};

function Overlay({
  open,
  onClose,
  title,
  shape,
  children,
}: OverlayProps & { shape: "hz-sheet" | "hz-dialog" | "hz-dialog wide" }) {
  const host = useRef<HTMLDialogElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const scrim = useRef<HTMLButtonElement>(null);
  const [there, setThere] = useState(open);
  const [shown, setShown] = useState(false);
  const close = useEffectEvent(onClose);

  useEffect(() => {
    if (open) {
      setThere(true);
      return;
    }
    setShown(false);
    const timer = setTimeout(() => setThere(false), leaving);
    return () => clearTimeout(timer);
  }, [open]);

  useEffect(() => {
    if (!there || !open) return;
    const dialog = host.current;
    if (!dialog?.open) dialog?.showModal();
    const frame = requestAnimationFrame(() => setShown(true));
    return () => cancelAnimationFrame(frame);
  }, [there, open]);

  useEffect(() => {
    const grab = panel.current?.querySelector<HTMLElement>(".hz-grab");
    const sheet = panel.current;
    if (!there || !grab || !sheet) return;
    const lift = (y: number) => {
      sheet.style.transform = `translateY(${y}px)`;
    };
    let y = 0;
    return onDrag(grab, {
      start: () => {
        sheet.classList.add("drag");
        return true;
      },
      move: ({ dy }) => {
        y = dy < 0 ? rubber(dy, 40) : dy;
        lift(y);
      },
      end: ({ vy }) => {
        if (vy > 500 || (y > sheet.offsetHeight * 0.4 && vy > -200)) {
          sheet.classList.remove("drag");
          sheet.style.transform = "";
          close();
          return;
        }
        spring(y, 0, lift, {
          velocity: vy,
          done: () => {
            sheet.style.transform = "";
            sheet.classList.remove("drag");
          },
        });
      },
    });
  }, [there]);

  if (!there) return null;
  return (
    <dialog
      ref={host}
      className="hz-host"
      aria-label={title}
      onCancel={(event) => {
        event.preventDefault();
        onClose();
      }}
    >
      <button
        ref={scrim}
        type="button"
        tabIndex={-1}
        aria-label={t.common.close}
        className={`hz-scrim${shown ? " open" : ""}`}
        onClick={onClose}
      />
      <div ref={panel} className={`${shape}${shown ? " open" : ""}`}>
        <Closer value={onClose}>{children}</Closer>
      </div>
    </dialog>
  );
}

export function Sheet({ title, children, foot, ...rest }: OverlayProps & { foot?: ReactNode }) {
  return (
    <Overlay {...rest} title={title} shape="hz-sheet">
      <div className="hz-grab" />
      <div className="hz-row hz-between mb-3">
        <h2 className="hz-h type-title">{title}</h2>
        <IconButton kind="plain" icon="X" label={t.common.close} onClick={rest.onClose} />
      </div>
      <div className="body">{children}</div>
      {foot && <div className="pt-4">{foot}</div>}
    </Overlay>
  );
}

export function Confirm({
  title,
  children,
  yes,
  no = t.common.cancel,
  danger = false,
  busy = false,
  onYes,
  ...rest
}: Omit<OverlayProps, "children"> & {
  children?: ReactNode;
  yes: string;
  no?: string;
  danger?: boolean;
  busy?: boolean;
  onYes: () => void;
}) {
  return (
    <Overlay {...rest} title={title} shape="hz-dialog">
      <h2 className="hz-h type-title mb-2">{title}</h2>
      {children && <div className="text-muted mb-5">{children}</div>}
      <div className="hz-col gap-2">
        <Button kind={danger ? "live" : "primary"} full busy={busy} onClick={onYes}>
          {yes}
        </Button>
        <Button kind="quiet" full onClick={rest.onClose}>
          {no}
        </Button>
      </div>
    </Overlay>
  );
}

export type Action = {
  label: string;
  icon: IconName;
  danger?: boolean;
  onPick: () => void;
};

export function MenuButton({
  label,
  actions,
  icon = "Menu",
}: {
  label: string;
  actions: Action[];
  icon?: IconName;
}) {
  const [open, setOpen] = useState(false);
  return (
    <>
      <IconButton icon={icon} label={label} onClick={() => setOpen(true)} />
      <Sheet title={label} open={open} onClose={() => setOpen(false)}>
        {actions.map((action) => (
          <button
            key={action.label}
            type="button"
            className={`hz-item${action.danger ? " bad" : ""}`}
            onClick={() => {
              setOpen(false);
              action.onPick();
            }}
          >
            <Icon name={action.icon} />
            {action.label}
          </button>
        ))}
      </Sheet>
    </>
  );
}
