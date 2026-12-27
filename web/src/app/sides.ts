import type { Side } from "./session";

const staff: Side[] = ["coach", "head"];

const rules: [path: RegExp, sides: Side[]][] = [
  [/^\/(progress|notes|reports|fees)$/, ["player"]],
  [/^\/(reports|fees)\//, ["player"]],
  [/^\/(squad|analysis|plans|record|report-cards)(\/|$)/, staff],
  [/^\/(people|compare)\//, staff],
  [/^\/(notes\/review|schedule\/new|announcements\/new)$/, staff],
  [/^\/academy\/(requests)$/, staff],
  [/^\/academy(\/|$)/, ["head"]],
];

export const sidesFor = (path: string) => rules.find(([shape]) => shape.test(path))?.[1];

export const spoken = (path: string) => /^\/(record|notes\/review)$/.test(path);
