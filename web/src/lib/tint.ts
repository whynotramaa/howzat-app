import type { CSSProperties } from "react";
import type { Crest } from "../data/gen/api";

export const wash = (home?: Crest | null, away?: Crest | null) =>
  ({ "--ta": home?.a, "--tb": away?.a }) as CSSProperties;
