export const calm = () => matchMedia("(prefers-reduced-motion: reduce)").matches;

export const clamp = (value: number, low: number, high: number) =>
  Math.min(high, Math.max(low, value));

export function buzz(pattern: number | number[]) {
  if (!calm()) navigator.vibrate?.(pattern);
}

export const rubber = (distance: number, max = 120) =>
  Math.sign(distance) * max * (1 - 1 / ((Math.abs(distance) * 0.55) / max + 1));

type Spring = { velocity?: number; stiffness?: number; damping?: number; done?: () => void };

export function spring(from: number, to: number, paint: (x: number) => void, options: Spring = {}) {
  const { stiffness = 420, damping = 36, done } = options;
  if (calm()) {
    paint(to);
    done?.();
    return () => undefined;
  }
  let x = from;
  let velocity = options.velocity ?? 0;
  let last = performance.now();
  let frame = requestAnimationFrame(function step(now) {
    const slice = Math.min(0.032, (now - last) / 1000) / 4;
    last = now;
    for (let i = 0; i < 4; i++) {
      velocity += (-stiffness * (x - to) - damping * velocity) * slice;
      x += velocity * slice;
    }
    if (Math.abs(x - to) < 0.3 && Math.abs(velocity) < 8) {
      paint(to);
      done?.();
      return;
    }
    paint(x);
    frame = requestAnimationFrame(step);
  });
  return () => cancelAnimationFrame(frame);
}

export type Drag = { dx: number; dy: number; vx: number; vy: number; x: number; y: number };

type DragHandlers = {
  start?: (drag: Drag, event: PointerEvent) => boolean | undefined;
  move: (drag: Drag) => void;
  end: (drag: Drag) => void;
};

export function onDrag(node: HTMLElement, { start, move, end }: DragHandlers) {
  const down = (event: PointerEvent) => {
    if (event.button) return;
    const drag: Drag = { dx: 0, dy: 0, vx: 0, vy: 0, x: event.clientX, y: event.clientY };
    if (start?.(drag, event) === false) return;
    node.setPointerCapture(event.pointerId);
    const origin = { x: event.clientX, y: event.clientY };
    let time = event.timeStamp;
    const moved = (next: PointerEvent) => {
      const gap = Math.max(1, next.timeStamp - time);
      drag.vx = 0.6 * drag.vx + ((0.4 * (next.clientX - drag.x)) / gap) * 1000;
      drag.vy = 0.6 * drag.vy + ((0.4 * (next.clientY - drag.y)) / gap) * 1000;
      drag.x = next.clientX;
      drag.y = next.clientY;
      drag.dx = drag.x - origin.x;
      drag.dy = drag.y - origin.y;
      time = next.timeStamp;
      move(drag);
    };
    const over = new AbortController();
    const finish = (last: PointerEvent) => {
      if (last.timeStamp - time > 90) drag.vx = drag.vy = 0;
      over.abort();
      end(drag);
    };
    node.addEventListener("pointermove", moved, { signal: over.signal });
    node.addEventListener("pointerup", finish, { signal: over.signal });
    node.addEventListener("pointercancel", finish, { signal: over.signal });
  };
  node.addEventListener("pointerdown", down);
  return () => node.removeEventListener("pointerdown", down);
}

export function confetti(over: Element) {
  if (calm()) return;
  const box = over.getBoundingClientRect();
  const sheet = document.createElement("div");
  sheet.className = "hz-confetti";
  sheet.ariaHidden = "true";
  const colors = ["--good", "--gold-2", "--accent", "--live-fill", "--ink"];
  const lift = clamp(box.top / 250, 0.4, 1);
  (over.closest("dialog") ?? document.body).append(sheet);
  for (let i = 0; i < 44; i++) {
    const piece = document.createElement("i");
    const angle = ((-90 + (Math.random() - 0.5) * 110) * Math.PI) / 180;
    const force = 110 + Math.random() * 150;
    const x = Math.cos(angle) * force;
    const y = Math.sin(angle) * force * lift;
    const turn = (Math.random() - 0.5) * 720;
    piece.style.left = `${box.left + box.width * (0.15 + 0.7 * Math.random()) - 5}px`;
    piece.style.top = `${box.top + 4}px`;
    piece.style.background = `var(${colors[i % 5]})`;
    piece.style.borderRadius = i % 3 ? "50%" : "3px";
    sheet.append(piece);
    piece.animate(
      [
        { transform: "translate(0,0) scale(.4)", opacity: 1 },
        {
          transform: `translate(${x * 0.8}px,${y}px) rotate(${turn / 2}deg)`,
          opacity: 1,
          offset: 0.38,
        },
        { transform: `translate(${x}px,${y + 190}px) rotate(${turn}deg)`, opacity: 0 },
      ],
      { duration: 1100 + Math.random() * 500, delay: Math.random() * 60, fill: "both" },
    );
  }
  setTimeout(() => sheet.remove(), 1800);
}
