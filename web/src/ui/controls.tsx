import { Link } from "@tanstack/react-router";
import {
  type ButtonHTMLAttributes,
  type InputHTMLAttributes,
  type KeyboardEvent,
  type ReactNode,
  type SelectHTMLAttributes,
  type TextareaHTMLAttributes,
  useEffect,
  useEffectEvent,
  useId,
  useRef,
  useState,
} from "react";
import { t } from "../strings.en";
import { Odometer } from "./brand";
import { Glide } from "./glide";
import { Icon, type IconName } from "./icon";
import { buzz, clamp, onDrag, rubber, spring } from "./motion";

type Kind = "plain" | "primary" | "accent" | "quiet" | "danger" | "live";
type Size = "sm" | "md" | "lg";

type Look = { kind?: Kind; size?: Size; full?: boolean; icon?: IconName };

const look = ({ kind = "plain", size = "md", full }: Look) =>
  `hz-btn ${kind} ${size}${full ? " full" : ""}`;

type ButtonProps = Look & { busy?: boolean } & ButtonHTMLAttributes<HTMLButtonElement>;

export function Button({ kind, size, full, icon, busy, children, ...rest }: ButtonProps) {
  return (
    <button
      type="button"
      {...rest}
      className={look({ kind, size, full })}
      disabled={rest.disabled || busy}
      aria-busy={busy}
    >
      {busy ? <span className="hz-spin" aria-hidden="true" /> : icon && <Icon name={icon} />}
      {children}
    </button>
  );
}

export function LinkButton({
  to,
  search,
  kind,
  size,
  full,
  icon,
  children,
}: Look & { to: string; search?: Record<string, string>; children: ReactNode }) {
  return (
    <Link to={to} search={search ?? {}} className={look({ kind, size, full })}>
      {icon && <Icon name={icon} />}
      {children}
    </Link>
  );
}

type IconButtonProps = {
  icon: IconName;
  label: string;
  kind?: "raised" | "plain" | "ink";
  dot?: boolean;
} & ButtonHTMLAttributes<HTMLButtonElement>;

export function IconButton({ icon, label, kind = "raised", dot, ...rest }: IconButtonProps) {
  return (
    <button
      type="button"
      {...rest}
      className={`hz-iconbtn ${kind}`}
      aria-label={label}
      title={label}
    >
      <Icon name={icon} />
      {dot && <span className="hz-dot" />}
    </button>
  );
}

export function IconLink({
  icon,
  label,
  to,
  dot,
}: {
  icon: IconName;
  label: string;
  to: string;
  dot?: boolean;
}) {
  return (
    <Link to={to} className="hz-iconbtn" aria-label={label} title={label}>
      <Icon name={icon} />
      {dot && <span className="hz-dot" />}
    </Link>
  );
}

const holdFor = 1200;

export function HoldButton({
  icon,
  children,
  busy,
  onHold,
  disabled,
}: {
  icon?: IconName;
  children: ReactNode;
  busy?: boolean;
  disabled?: boolean;
  onHold: () => void;
}) {
  const [down, setDown] = useState(false);
  const finish = useEffectEvent(() => {
    setDown(false);
    buzz([10, 40, 20]);
    onHold();
  });
  useEffect(() => {
    if (!down) return;
    const timer = setTimeout(finish, holdFor);
    return () => clearTimeout(timer);
  }, [down]);
  const press = (event: KeyboardEvent) => {
    if (event.key !== " " && event.key !== "Enter") return;
    event.preventDefault();
    if (!event.repeat) setDown(true);
  };
  const face = (
    <>
      {busy ? <span className="hz-spin" aria-hidden="true" /> : icon && <Icon name={icon} />}
      {children}
    </>
  );
  return (
    <button
      type="button"
      className={`hz-btn lg full danger hz-hold${down ? " down" : ""}`}
      disabled={disabled || busy}
      onPointerDown={() => setDown(true)}
      onPointerUp={() => setDown(false)}
      onPointerLeave={() => setDown(false)}
      onPointerCancel={() => setDown(false)}
      onKeyDown={press}
      onKeyUp={() => setDown(false)}
      onBlur={() => setDown(false)}
      onContextMenu={(event) => event.preventDefault()}
    >
      {face}
      <span className="fill" aria-hidden="true">
        {face}
      </span>
    </button>
  );
}

const roomIn = (track: HTMLElement) => track.clientWidth - 64;

function slideTo(track: HTMLElement, x: number) {
  const knob = track.querySelector<HTMLElement>(".knob");
  const fill = track.querySelector<HTMLElement>(".fill");
  if (knob) knob.style.transform = `translateX(${x}px)`;
  if (fill) fill.style.width = `${x + 64}px`;
}

export function Swipe({ children, onDone }: { children: ReactNode; onDone: () => void }) {
  const track = useRef<HTMLDivElement>(null);
  const finish = useEffectEvent(() => {
    buzz([12, 30, 24]);
    onDone();
  });
  useEffect(() => {
    const box = track.current;
    const knob = box?.querySelector<HTMLElement>(".knob");
    if (!box || !knob) return;
    let x = 0;
    const set = (next: number) => {
      x = next;
      slideTo(box, next);
    };
    const complete = () => finish();
    const letGo = onDrag(knob, {
      move: ({ dx }) => set(dx < 0 ? rubber(dx, 20) : Math.min(dx, roomIn(box))),
      end: ({ vx }) => {
        const done = x + vx * 0.12 > roomIn(box) * 0.86;
        spring(x, done ? roomIn(box) : 0, set, {
          velocity: vx,
          done: done ? complete : undefined,
        });
      },
    });
    const press = (event: globalThis.KeyboardEvent) => {
      if (event.key === "Enter" || event.key === " ")
        spring(0, roomIn(box), set, { done: complete });
    };
    knob.addEventListener("keydown", press);
    return () => {
      letGo();
      knob.removeEventListener("keydown", press);
    };
  }, []);
  return (
    <div className="hz-swipe" ref={track}>
      <span className="fill" />
      <span className="lab" aria-hidden="true">
        {children}
      </span>
      <button type="button" className="knob">
        <Icon name="ArrowRight" />
        <span className="sr-only">{children}</span>
      </button>
    </div>
  );
}

export type Choice<T extends string> = { value: T; label: string; icon?: IconName };

function steer(event: KeyboardEvent<HTMLElement>) {
  const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[event.key];
  if (!step) return;
  const items = [...event.currentTarget.querySelectorAll<HTMLButtonElement>(":scope > button")];
  const at = items.indexOf(document.activeElement as HTMLButtonElement);
  if (at < 0) return;
  event.preventDefault();
  const next = items[(at + step + items.length) % items.length];
  next?.focus();
  next?.click();
}

type PickProps<T extends string> = {
  label: string;
  options: Choice<T>[];
  value: T | undefined;
  onChange: (value: T) => void;
};

export function Segmented<T extends string>({ label, options, value, onChange }: PickProps<T>) {
  return (
    <div className="hz-seg" role="radiogroup" aria-label={label} onKeyDown={steer}>
      <Glide at={value} />
      {options.map((option, i) => (
        <button
          key={option.value}
          type="button"
          role="radio"
          aria-checked={option.value === value}
          tabIndex={option.value === value || (!value && i === 0) ? 0 : -1}
          onClick={() => onChange(option.value)}
        >
          {option.label}
        </button>
      ))}
    </div>
  );
}

export function Tabs<T extends string>({ label, options, value, onChange }: PickProps<T>) {
  return (
    <div className="hz-tabs" role="tablist" aria-label={label} onKeyDown={steer}>
      <Glide at={value} line />
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          role="tab"
          aria-selected={option.value === value}
          tabIndex={option.value === value ? 0 : -1}
          onClick={() => onChange(option.value)}
        >
          {option.label}
        </button>
      ))}
    </div>
  );
}

export function Chips<T extends string>({
  label,
  options,
  value,
  onChange,
  even,
}: PickProps<T> & { even?: boolean }) {
  return (
    <div
      className={`hz-chips${even ? " even" : ""}`}
      role="radiogroup"
      aria-label={label}
      onKeyDown={steer}
    >
      {options.map((option, i) => (
        <button
          key={option.value}
          type="button"
          role="radio"
          className="hz-chip"
          aria-checked={option.value === value}
          tabIndex={option.value === value || (!value && i === 0) ? 0 : -1}
          onClick={() => onChange(option.value)}
        >
          {option.icon && <Icon name={option.icon} size={18} />}
          {option.label}
        </button>
      ))}
    </div>
  );
}

export function ManyChips<T extends string>({
  label,
  options,
  value,
  onChange,
}: {
  label: string;
  options: Choice<T>[];
  value: T[];
  onChange: (value: T[]) => void;
}) {
  const flip = (item: T) =>
    onChange(value.includes(item) ? value.filter((x) => x !== item) : [...value, item]);
  return (
    <fieldset className="hz-chips" aria-label={label}>
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          className="hz-chip"
          aria-pressed={value.includes(option.value)}
          onClick={() => flip(option.value)}
        >
          {option.label}
        </button>
      ))}
    </fieldset>
  );
}

type Wrap = { label: string; help?: string; error?: string; icon?: IconName };

function Field({
  id,
  label,
  help,
  error,
  icon,
  end,
  children,
}: Wrap & { id: string; end?: ReactNode; children: ReactNode }) {
  return (
    <div className={`hz-field${error ? " err shake" : ""}`}>
      <label htmlFor={id}>{label}</label>
      <div className="hz-input">
        {icon && <Icon name={icon} />}
        {children}
        {end}
      </div>
      {(error || help) && (
        <span className="help" id={`${id}-help`} role={error ? "alert" : undefined}>
          {error && <Icon name="CircleAlert" size={16} />}
          {error || help}
        </span>
      )}
    </div>
  );
}

type Typed<E> = Omit<E, "onChange" | "value"> & {
  value: string;
  onChange: (value: string) => void;
};

export function TextField({
  label,
  help,
  error,
  icon,
  onChange,
  ...rest
}: Wrap & Typed<InputHTMLAttributes<HTMLInputElement>>) {
  const id = useId();
  const [shown, setShown] = useState(false);
  const secret = rest.type === "password";
  return (
    <Field
      {...{ id, label, help, error, icon }}
      end={
        secret && (
          <IconButton
            kind="plain"
            icon={shown ? "EyeOff" : "Eye"}
            label={shown ? t.common.hidePassword : t.common.showPassword}
            onClick={() => setShown(!shown)}
          />
        )
      }
    >
      <input
        {...rest}
        id={id}
        type={secret && shown ? "text" : rest.type}
        aria-invalid={Boolean(error)}
        aria-describedby={error || help ? `${id}-help` : undefined}
        onChange={(event) => onChange(event.target.value)}
      />
    </Field>
  );
}

export function TextArea({
  label,
  help,
  error,
  onChange,
  ...rest
}: Wrap & Typed<TextareaHTMLAttributes<HTMLTextAreaElement>>) {
  const id = useId();
  const left = rest.maxLength ? t.common.left(rest.maxLength - rest.value.length) : undefined;
  return (
    <Field {...{ id, label, help: help ?? left, error }}>
      <textarea
        rows={3}
        {...rest}
        id={id}
        aria-invalid={Boolean(error)}
        aria-describedby={error || help || left ? `${id}-help` : undefined}
        onChange={(event) => onChange(event.target.value)}
      />
    </Field>
  );
}

export function SelectField<T extends string>({
  label,
  help,
  error,
  icon,
  options,
  onChange,
  ...rest
}: Wrap & {
  options: { value: T; label: string }[];
  value: T;
  onChange: (value: T) => void;
} & Omit<SelectHTMLAttributes<HTMLSelectElement>, "onChange" | "value">) {
  const id = useId();
  return (
    <Field {...{ id, label, help, error, icon }} end={<Icon name="ChevronDown" />}>
      <select
        {...rest}
        id={id}
        aria-invalid={Boolean(error)}
        onChange={(event) => onChange(event.target.value as T)}
      >
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>
    </Field>
  );
}

type FlagProps = {
  label: ReactNode;
  help?: string;
  checked: boolean;
  onChange: (on: boolean) => void;
  disabled?: boolean;
};

const toggle =
  (kind: "hz-check" | "hz-switch hz-row", lead: boolean) =>
  ({ label, help, checked, onChange, disabled }: FlagProps) => {
    const box = (
      <input
        type="checkbox"
        role={lead ? undefined : "switch"}
        checked={checked}
        disabled={disabled}
        onChange={(event) => onChange(event.target.checked)}
      />
    );
    return (
      <label className={kind}>
        {lead && box}
        <span className="hz-grow">
          <span className="block font-semibold">{label}</span>
          {help && <span className="block type-callout text-muted">{help}</span>}
        </span>
        {!lead && box}
      </label>
    );
  };

export const Check = toggle("hz-check", true);
export const Switch = toggle("hz-switch hz-row", false);

export function Stepper({
  label,
  value,
  min = 0,
  max = 99,
  step = 1,
  onChange,
}: {
  label: string;
  value: number;
  min?: number;
  max?: number;
  step?: number;
  onChange: (value: number) => void;
}) {
  const move = (by: number) => {
    buzz(5);
    onChange(clamp(value + by * step, min, max));
  };
  return (
    <div className="hz-row hz-between">
      <span className="hz-label">{label}</span>
      <div className="hz-stepper">
        <IconButton
          kind="plain"
          icon="Minus"
          label={t.common.less(label)}
          disabled={value <= min}
          onClick={() => move(-1)}
        />
        <output>
          <Odometer value={String(value)} />
        </output>
        <IconButton
          kind="plain"
          icon="Plus"
          label={t.common.more(label)}
          disabled={value >= max}
          onClick={() => move(1)}
        />
      </div>
    </div>
  );
}

export function Rating({
  label,
  value,
  onChange,
}: {
  label: string;
  value: number;
  onChange?: (value: number) => void;
}) {
  return (
    <div>
      <div className="hz-row hz-between mb-2">
        <span className="hz-label">{label}</span>
        <span className="type-caption text-muted">{t.ratings[value] ?? t.ratings[0]}</span>
      </div>
      <div className="hz-rate" role="radiogroup" aria-label={label} onKeyDown={steer}>
        {[1, 2, 3, 4, 5].map((step) => (
          <button
            key={step}
            type="button"
            role="radio"
            aria-checked={step === value}
            aria-label={t.ratings[step]}
            className={step <= value ? "on" : ""}
            disabled={!onChange}
            tabIndex={step === Math.max(1, value) ? 0 : -1}
            onClick={() => onChange?.(step)}
          >
            {step}
          </button>
        ))}
      </div>
    </div>
  );
}

export function CodeField({
  label,
  length = 6,
  digits,
  bad,
  value,
  onChange,
}: {
  label: string;
  length?: number;
  digits?: boolean;
  bad?: boolean;
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <div className={`hz-otp${bad ? " bad" : ""}`}>
      <input
        aria-label={label}
        autoCapitalize="characters"
        autoComplete={digits ? "one-time-code" : "off"}
        inputMode={digits ? "numeric" : "text"}
        aria-invalid={bad}
        spellCheck={false}
        value={value}
        onChange={(event) =>
          onChange(
            event.target.value
              .toUpperCase()
              .replace(digits ? /\D/g : /[^A-Z0-9]/g, "")
              .slice(0, length),
          )
        }
      />
      {Array.from({ length }, (_, i) => i).map((i) => (
        <span key={i} className={i === Math.min(value.length, length - 1) ? "cur" : ""}>
          {value[i] && <b>{value[i]}</b>}
        </span>
      ))}
    </div>
  );
}

export function Range({
  label,
  min,
  max,
  step = 1,
  value,
  say = String,
  onChange,
}: {
  label: string;
  min: number;
  max: number;
  step?: number;
  value: number;
  say?: (value: number) => string;
  onChange: (value: number) => void;
}) {
  const track = useRef<HTMLDivElement>(null);
  const [held, setHeld] = useState(false);
  const share = ((value - min) / (max - min)) * 100;
  const set = (next: number) =>
    onChange(clamp(Math.round((next - min) / step) * step + min, min, max));
  const point = useEffectEvent((x: number) => {
    const box = track.current?.getBoundingClientRect();
    if (box) set(min + ((x - box.left) / box.width) * (max - min));
  });
  useEffect(() => {
    if (!track.current) return;
    return onDrag(track.current, {
      start: (_, event) => {
        setHeld(true);
        point(event.clientX);
        return true;
      },
      move: ({ x }) => point(x),
      end: () => setHeld(false),
    });
  }, []);
  const keys = (event: KeyboardEvent) => {
    const by = {
      ArrowRight: 1,
      ArrowUp: 1,
      ArrowLeft: -1,
      ArrowDown: -1,
      PageUp: 10,
      PageDown: -10,
    }[event.key];
    if (!by) return;
    event.preventDefault();
    set(value + by * step);
  };
  return (
    <div className={`hz-slider${held ? " drag" : ""}`} ref={track}>
      <div className="track">
        <div className="fill" style={{ clipPath: `inset(0 ${100 - share}% 0 0)` }} />
      </div>
      <div
        className={`th${held ? " on" : ""}`}
        role="slider"
        tabIndex={0}
        aria-label={label}
        aria-valuemin={min}
        aria-valuemax={max}
        aria-valuenow={value}
        aria-valuetext={say(value)}
        style={{ left: `${share}%` }}
        onKeyDown={keys}
      >
        <span className="bub">{say(value)}</span>
      </div>
    </div>
  );
}
