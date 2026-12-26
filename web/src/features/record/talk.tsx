import { type CSSProperties, type PointerEvent, useRef, useState } from "react";
import { t } from "../../strings.en";
import { Button } from "../../ui/controls";
import { Icon } from "../../ui/icon";
import { Banner } from "../../ui/layout";
import { buzz } from "../../ui/motion";
import { seconds } from "../notes/clip";
import { longest, type Recording, useRecorder, warnAt } from "./recorder";

const lockAfter = 72;

export function Talk({
  onClip,
  disabled,
}: {
  onClip: (clip: Recording) => void;
  disabled?: boolean;
}) {
  const { on, elapsed, levels, trouble, start, stop, drop } = useRecorder(onClip);
  const [locked, setLocked] = useState(false);
  const from = useRef(0);
  const press = useRef<"" | "hold" | "tap">("");
  const finish = () => {
    setLocked(false);
    stop();
  };
  const down = (event: PointerEvent<HTMLButtonElement>) => {
    press.current = locked ? "tap" : "hold";
    if (locked) return;
    from.current = event.clientY;
    event.currentTarget.setPointerCapture(event.pointerId);
    buzz(12);
    void start();
  };
  const slide = (event: PointerEvent<HTMLButtonElement>) => {
    if (!on || press.current !== "hold" || from.current - event.clientY < lockAfter) return;
    buzz([10, 20, 10]);
    press.current = "";
    setLocked(true);
  };
  const letGo = () => {
    if (press.current === "tap") finish();
    if (press.current === "hold") stop();
    press.current = "";
  };
  const toggle = () => {
    if (on) finish();
    else {
      setLocked(true);
      void start();
    }
  };
  const late = elapsed >= warnAt;
  return (
    <div className="hz-col items-center gap-4">
      {trouble && (
        <Banner tone="warn" icon="Mic">
          {t.record.trouble[trouble]}
        </Banner>
      )}
      <div className="hz-meter" aria-hidden="true">
        {levels.map((level, i) => (
          <i key={`bar-${i + 1}`} style={{ "--l": level } as CSSProperties} />
        ))}
      </div>
      <p className={`m-0 type-figure-lg ${late ? "text-live" : ""}`} role="timer">
        {on
          ? late
            ? t.record.left(Math.ceil((longest - elapsed) / 1000))
            : seconds(elapsed)
          : " "}
      </p>
      <button
        type="button"
        className={`hz-talk${on ? " on" : ""}`}
        disabled={disabled}
        aria-label={on ? t.record.stop : t.record.hold}
        aria-pressed={on}
        onPointerDown={down}
        onPointerMove={slide}
        onPointerUp={letGo}
        onPointerCancel={() => !locked && drop()}
        onContextMenu={(event) => event.preventDefault()}
        onKeyDown={(event) => {
          if (event.repeat || (event.key !== "Enter" && event.key !== " ")) return;
          event.preventDefault();
          toggle();
        }}
      >
        <Icon name={locked ? "CircleStop" : "Mic"} />
      </button>
      <p className="m-0 text-muted text-center">
        {locked ? t.record.locked : on ? t.record.slide : t.record.hold}
      </p>
      {locked && (
        <Button
          kind="quiet"
          icon="Trash2"
          onClick={() => {
            setLocked(false);
            drop();
          }}
        >
          {t.record.drop}
        </Button>
      )}
    </div>
  );
}
