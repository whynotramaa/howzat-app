import type { CSSProperties, ElementType, ReactNode } from "react";
import { Icon, type Glyph, type IconSize, type Tone } from "./icons";
import { cx } from "./motion";

/** Distance says how related two things are. Pick the relation, not the number. */
export const GAP = { hair: 2, snug: 4, tight: 8, row: 12, group: 16, block: 24, section: 32 } as const;
export type Gap = keyof typeof GAP;
type Box = { children: ReactNode; gap?: Gap; className?: string; style?: CSSProperties; as?: ElementType };
/** Things under each other. */
export const Col = ({ children, gap = "group", className, style, as: As = "div" }: Box) => <As className={cx("col", className)} style={{ gap: GAP[gap], ...style }}>{children}</As>;
/** Things beside each other, centred on one line. */
export const Line = ({ children, gap = "tight", className, style, as: As = "div", between, wrap, top }: Box & { between?: boolean; wrap?: boolean; top?: boolean }) => <As className={cx("line", className)} style={{ gap: GAP[gap], ...(between && { justifyContent: "space-between" }), ...(wrap && { flexWrap: "wrap" }), ...(top && { alignItems: "flex-start" }), ...style }}>{children}</As>;
/** An icon that belongs to text. It centres on the first line however long the text runs. */
export const IconText = ({ icon, size = 20, tone, children, className, gap = "tight" }: { icon: Glyph; size?: IconSize; tone?: Tone; children: ReactNode; className?: string; gap?: Gap }) => <span className={cx("icon-text", className)} style={{ gap: GAP[gap] }}><Icon of={icon} size={size} tone={tone} /><span>{children}</span></span>;
/** The page margin, in one place. Use `bleed` on a child that should touch the edges. */
export const Screen = ({ children, gap = "section", className }: { children: ReactNode; gap?: Gap; className?: string }) => <div className={cx("screen", className)} style={{ gap: GAP[gap] }}>{children}</div>;
/** A heading and what it introduces. The heading sits closer to its content than to whatever came before. */
export const Section = ({ title, end, children, gap = "row" }: { title: string; end?: ReactNode; children: ReactNode; gap?: Gap }) => <section className="col" style={{ gap: GAP[gap] }}><Line between><h3 className="text-heading">{title}</h3>{end}</Line>{children}</section>;
/** One setting per line. The whole line is the target. */
export const Setting = ({ title, sub, icon, children }: { title: string; sub?: string; icon?: Glyph; children: ReactNode }) => <div className="setting" onClick={(e) => { if (!(e.target as Element).closest("button")) e.currentTarget.querySelector<HTMLElement>("button")?.click(); }}>{icon && <Icon of={icon} size={20} tone="neutral" />}<span className="t"><b className="font-medium">{title}</b>{sub && <span>{sub}</span>}</span>{children}</div>;
/** A quiet text button for the end of a section heading. */
export const More = ({ children, onClick }: { children: ReactNode; onClick?: () => void }) => <button type="button" className="more-link" onClick={onClick}>{children}</button>;
