import { type CSSProperties, useEffect, useRef } from "react";
import { newId } from "../lib/id";
import { createStore, useStore } from "../lib/store";
import { Icon } from "./icon";

type Tone = "good" | "warn" | "live";
type Toast = {
  id: string;
  title: string;
  tone: Tone;
  action?: { label: string; run: () => void };
};

const shownFor = 4200;
const icons = { good: "CircleCheck", warn: "CloudUpload", live: "CircleAlert" } as const;
const list = createStore<Toast[]>([]);

const drop = (id: string) => list.set(list.get().filter((x) => x.id !== id));

export function toast(input: { title: string; tone?: Tone; action?: Toast["action"] }) {
  const next = { id: newId(), tone: "good" as Tone, ...input };
  list.set([next, ...list.get().filter((x) => x.title !== next.title)].slice(0, 3));
  setTimeout(() => drop(next.id), shownFor);
}

export function Toaster() {
  const toasts = useStore(list);
  const host = useRef<HTMLDivElement>(null);
  useEffect(() => {
    const node = host.current;
    if (!node) return;
    if (node.matches(":popover-open")) node.hidePopover();
    if (toasts.length > 0) node.showPopover();
  }, [toasts]);
  return (
    <div ref={host} popover="manual" className="hz-toaster" role="status" aria-live="polite">
      <div className="hz-toasts">
        {toasts.map((item, i) => (
          <div
            key={item.id}
            className="hz-toast"
            style={{ "--n": i, zIndex: 9 - i } as CSSProperties}
          >
            <span
              className={{ good: "text-good", warn: "text-warn", live: "text-live" }[item.tone]}
            >
              <Icon name={icons[item.tone]} />
            </span>
            <span className="hz-grow">{item.title}</span>
            {item.action && (
              <button
                type="button"
                className="hz-btn sm"
                onClick={() => {
                  item.action?.run();
                  drop(item.id);
                }}
              >
                {item.action.label}
              </button>
            )}
          </div>
        ))}
      </div>
    </div>
  );
}
