---
name: floodlight-design
description: Design and build interface with the Floodlight system in web/src (core UI plus sport, social, news, money and school packs). Use for any screen, component, chart, form, animation, icon or colour choice in this repository, when reviewing how something looks or feels, and when starting a new kind of app on top of the system.
---

# Floodlight

One neutral ground, one accent, five text sizes, nine distances. Everything else is made from those.

```
  ┌───────────────────────────────┐
  │  packs   sport social news    │  knows a subject
  │          money school         │
  ├───────────────────────────────┤
  │  ui      buttons, sheets,     │  knows a gesture or a shape
  │          pickers, charts...   │
  ├───────────────────────────────┤
  │  tokens  ground, ink, accent, │  knows nothing
  │          space, type, motion  │
  └───────────────────────────────┘
      a layer may only use the ones below it
```

## Before you write anything

1. Say what the person came to this screen to do, in one line. That thing gets the biggest type or the accent. Nothing else does.
2. Look in `references/components.md`. If a part exists, use it. If it nearly fits, extend it in `src/ui` or the pack, never copy it into a screen.
3. Read the reference for what you are touching:

| Touching | Read |
|---|---|
| Spacing, type, colour, icons, alignment | `references/foundations.md` |
| Anything that moves or is dragged | `references/motion.md` |
| Which component to use | `references/components.md` |
| Composition, atmosphere, 3D art, what "good" looks like here | `references/taste.md` |
| Finishing or reviewing | `references/review.md` |

## Rules that are never bent

- **Ground.** Near-black at night, near-white by day, always neutral. A theme choice changes the accent and nothing else. `Host` already draws the faint light at the top of every screen; do not add another wash.
- **Accent.** Only on what you act on, what is selected and what is measured. One accent-filled button per screen.
- **No shadows.** Depth is a lighter surface plus one hairline. That includes `ring` utilities, which are shadows underneath.
- **Five sizes:** 56, 28, 18, 15, 12. Four at most on one screen.
- **Distances come from the relation** (`hair snug tight row group block section`), not from a number.
- **Icons are 12, 16, 20, 24, 32 or 40.** Use `IconText` for an icon beside words. Never line one up by hand.
- **One glyph, one meaning.** Back is an arrow, delete is a backspace. No sparkles. No emoji standing in for icons.
- **Numbers are tabular with no tracking.** The number is loud, its unit is quiet.
- **Colour never speaks alone.** Status has a word or an icon.
- **Copy** is short, plain and in sentence case, with no em dashes. An error says what happened, then what to do.

## Every screen has seven states

Loading, empty, offline, error, no permission, very long names, and full. `Skeleton`, `Empty`, `Alert` and `SyncPill` cover the first five.

## Check it, do not guess

```bash
cd web
npm run lint:design     # rules that can be read from source
npm run build           # types and bundle
npm run dev             # then, in another shell:
npm run audit           # icon alignment, contrast, cut text, tap size, overflow, in a real browser
```

`npm run themes` rewrites `src/ui/themes.css` after a change to accents and refuses if any text falls under 4.5 to 1.

Then take a screenshot and go through `references/review.md`. The scripts cannot see whether it is any good.
