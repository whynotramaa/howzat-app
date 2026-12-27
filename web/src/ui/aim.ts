import { type PointerEvent, useEffect, useRef, useState } from "react";
import { buzz } from "./motion";

export type Aimed = { x: number; y: number };

const settle = 120;

function pointOn(svg: SVGSVGElement, event: PointerEvent): Aimed | undefined {
  const matrix = svg.getScreenCTM();
  if (!matrix) return undefined;
  const { x, y } = new DOMPoint(event.clientX, event.clientY).matrixTransform(matrix.inverse());
  return { x, y };
}

export function useAim(onLand: (at: Aimed) => void) {
  const [at, setAt] = useState<Aimed>();
  const held = useRef(false);
  const landing = useRef<ReturnType<typeof setTimeout>>(undefined);
  useEffect(() => () => clearTimeout(landing.current), []);
  const busy = () => held.current || landing.current !== undefined;
  const clear = () => {
    held.current = false;
    setAt(undefined);
  };
  return {
    at,
    busy,
    handlers: {
      onPointerDown: (event: PointerEvent<SVGSVGElement>) => {
        const onTarget = (event.target as Element).closest("[role=button]");
        if (event.button || busy() || !onTarget) return;
        held.current = true;
        event.currentTarget.setPointerCapture(event.pointerId);
        setAt(pointOn(event.currentTarget, event));
      },
      onPointerMove: (event: PointerEvent<SVGSVGElement>) => {
        if (held.current) setAt(pointOn(event.currentTarget, event));
      },
      onPointerUp: (event: PointerEvent<SVGSVGElement>) => {
        if (!held.current) return;
        held.current = false;
        const last = pointOn(event.currentTarget, event);
        if (!last) return clear();
        buzz(6);
        setAt(last);
        landing.current = setTimeout(() => {
          landing.current = undefined;
          setAt(undefined);
          onLand(last);
        }, settle);
      },
      onPointerCancel: clear,
    },
  };
}
