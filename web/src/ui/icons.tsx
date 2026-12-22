import type { ComponentType } from "react";

export type Glyph = ComponentType<{ size?: number }>;
/** 16 beside labels, 20 beside body text, 24 on its own, 32 and up only as a picture. */
export type IconSize = 12 | 16 | 20 | 24 | 32 | 40;
/** Every icon goes through here so Rune's duotone greys pick up the current text colour. */
export function Icon({ of: Of, size = 20, label, tone, className }: { of: Glyph; size?: IconSize; label?: string; tone?: Tone; className?: string }) {
  return (
    <span className={`ico ${className ?? ""}`} style={{ width: size, height: size, ...(tone && { color: `var(--${tone === "accent" ? "accent-text" : tone === "neutral" ? "ink2" : tone})` }) }} role={label ? "img" : undefined} aria-label={label} aria-hidden={label ? undefined : true}>
      <Of size={size} />
    </span>
  );
}
export type Tone = "accent" | "good" | "warn" | "live" | "neutral";
