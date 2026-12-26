import { useLayoutEffect, useRef } from "react";

const chosen = "[aria-selected=true],[aria-checked=true],[aria-current]:not(.rec)";

export function Glide({ at, line = false }: { at: unknown; line?: boolean }) {
  const mark = useRef<HTMLSpanElement>(null);
  const settled = useRef(false);
  useLayoutEffect(() => {
    const bar = mark.current;
    const box = bar?.parentElement;
    if (!bar || !box) return;
    bar.dataset.at = String(at);
    const place = () => {
      const target = box.querySelector<HTMLElement>(`:scope > :is(${chosen})`);
      bar.hidden = !target;
      if (!target) return;
      const inset = line ? 10 : 0;
      if (!settled.current) bar.style.transition = "none";
      bar.style.width = `${target.offsetWidth - inset * 2}px`;
      bar.style.height = `${line ? 3 : target.offsetHeight}px`;
      const top = line ? target.offsetTop + target.offsetHeight - 3 : target.offsetTop;
      bar.style.transform = `translate(${target.offsetLeft + inset}px,${top}px)`;
      if (box.scrollWidth > box.clientWidth)
        box.scrollTo({ left: target.offsetLeft - box.clientWidth / 2 + target.offsetWidth / 2 });
      if (!settled.current) {
        void bar.offsetWidth;
        bar.style.transition = "";
        settled.current = target.offsetWidth > 0;
      }
    };
    place();
    const watch = new ResizeObserver(place);
    watch.observe(box);
    return () => watch.disconnect();
  }, [at, line]);
  return <span ref={mark} className="hz-glide" aria-hidden="true" />;
}
