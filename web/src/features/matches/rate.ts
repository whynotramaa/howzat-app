import { t } from "../../strings.en";

export const rate = (runs: number, balls: number, per: number) =>
  balls === 0 ? t.common.unknownDash : ((runs * per) / balls).toFixed(per === 100 ? 0 : 1);
