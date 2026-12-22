import { createContext, useContext, useState, type CSSProperties, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { LazyMotion, MotionConfig, domMax } from "motion/react";
import { cx } from "./motion";
import { accentVars } from "./theme";
import { Wash } from "./glow";

const Layer = createContext<HTMLElement | null>(null);
export const useLayer = () => useContext(Layer);

/** `accent` is one of the named ones or any hex. `theme` is only needed to differ from the page.
 * Overlays render inside the nearest Host, so a sheet opens inside its own screen and not across the page. */
export function Host({ scope = "page", className, style, children, theme, accent }: { scope?: "page" | "frame"; className?: string; style?: CSSProperties; children: ReactNode; theme?: "lights" | "day"; accent?: string }) {
  const [layer, setLayer] = useState<HTMLElement | null>(null);
  return (
    <LazyMotion features={domMax} strict>
      <MotionConfig reducedMotion="user">
        <Layer.Provider value={layer}>
          <div className={cx("host", className)} data-scope={scope} data-theme={theme} data-accent={accent?.startsWith("#") ? undefined : accent} style={{ ...(accent?.startsWith("#") && (accentVars({ hex: accent }) as CSSProperties)), ...style }}>
            <Wash height={scope === "page" ? 480 : 380} />
            {children}
            <div className="layer" ref={setLayer} />
          </div>
        </Layer.Provider>
      </MotionConfig>
    </LazyMotion>
  );
}

export function Portal({ children }: { children: ReactNode }) {
  const layer = useLayer();
  return layer ? createPortal(children, layer) : null;
}
