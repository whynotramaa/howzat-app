# Foundations

## Space

Nothing else exists: `--spacing` is switched off, so `p-7` produces no CSS.

| Name | px | Put it between |
|---|---|---|
| `hair` | 2 | a title and its subtitle |
| `snug` | 4 | a number and its unit |
| `tight` | 8 | an icon and its label, buttons in a row |
| `row` | 12 | a picture and its text |
| `group` | 16 | parts of one card |
| `block` | 24 | cards in a set |
| `section` | 32 | separate ideas |

20 is the gutter: page edge and card inset. 48 and 64 are for whole regions.

```
 page edge
 │←20→┌──────────────────────┐
 │    │←20→ title            │   hair 2
 │    │     subtitle         │
 │    │        ↕ 16 group    │
 │    │     [ control ]      │
 │    └──────────────────────┘
 │             ↕ 24 block
 │    ┌──────────────────────┐
```

- Write `<Col gap="group">`, `<Line gap="tight">`, `<Section title>`, `<Screen>`. Reach for a class only when none of those fit.
- The gap inside a group is always smaller than the gap around it. If two gaps look equal, the grouping is lost.
- Everything on a screen shares the left gutter: titles, bars, list text. Scrolling rails use `.bleed` so they start on the gutter and run off the edge.
- Rows carry their own vertical padding. Do not pad the box around them as well.
- Inner radius = outer radius minus the gap. 32 sheet, 24 card, 16 control, pill for buttons.

## Alignment

- `IconText` locks the icon to the middle of the **first** line, however many lines follow. Icon beside a two-line title and subtitle block: centre on the block.
- Icon size follows the text: 16 with label, 20 with body, 24 alone, 32 as a small picture, 12 only inside a badge.
- Figures in a column are right-aligned and tabular. A loud number and its unit share a baseline.
- Labels under a chart live in cells the same width as the bars. Text wider than its cell overflows evenly on both sides.

## Type

| Token | px | Family | Use |
|---|---|---|---|
| `display` | 56 | Stack Sans Headline 600 | one figure per screen |
| `title` | 28 | Stack Sans Headline 600 | screen title, second figures |
| `heading` | 18 | Stack Sans Headline 600 | section and card titles, long reading |
| `body` | 15 | DM Sans 400/500 | everything you read |
| `label` | 12 | DM Sans 500 | things you look up |

Headings track at -0.015em. **Numbers track at 0**: the slab 1 in this face runs into a comma under any negative tracking. No italics. Headlines use `text-wrap: balance`, paragraphs `pretty`. Long reading is 18 on 1.6 and stops at 66 characters.

## Colour

The ground is fixed. Accents live in `src/ui/theme.ts`.

| Token | For |
|---|---|
| `--canvas --s1 --s2 --s3` | page, card, control, raised |
| `--ink --ink2 --ink3` | what matters, what supports it, what you look up |
| `--line --edge` | hairline, a border that has to be found (3 to 1) |
| `--accent --on-accent` | a filled button and the text on it |
| `--accent-text` | accent used as text or a line icon (4.5 to 1) |
| `--mark` | bars, lines, dots, selected outlines (3 to 1) |
| `--good --warn --live` | status, always with a word |

Amber is a fine button on white and useless as text on white. That is why there are three accent tokens and not one. Using `--accent` for a chart line or for text is the most common mistake in this system.

- `<Host accent="lime">` or `<Host accent="#7a3cff">`. Named accents may have a deeper partner for the light side.
- An orange or red accent moves errors to pink and warnings to yellow, so nothing you can press looks like a failure.
- `light-dark()` carries both sides, so a nested dark screen on a light page works by setting `theme` alone.
- Charts with several series use `TEAM_COLORS` in order, never cycled, with a legend.

## Icons

Rune first. When Rune has no such shape, add the Phosphor duotone to `glyphs.tsx` (MIT); `make()` thickens it to match Rune's weight and gives you a `.Line` version for the resting state. A tab bar is line at rest and duotone when you are there.
