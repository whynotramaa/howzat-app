# Motion

Motion says what changed and where it went. If it says neither, delete it.

## Should it move at all

| How often | Do |
|---|---|
| Hundreds of times a day | nothing: typing, scoring, command menu, anything from the keyboard |
| Tens of times | a press and a colour, under 160 ms |
| Now and then | a sheet or a menu, 200 to 300 ms |
| Once in a while | enjoy it: a win, a first visit |

## Tokens (`T` in `src/ui/motion.ts`, on the Motion library)

| Token | For |
|---|---|
| `press` | under a finger |
| `pop` | something small arriving |
| `glide` | a pill sliding between tabs |
| `panel` | a sheet, a card turning over |
| `morph` | one shape becoming another |
| `loose` | drift and decoration, never information |
| `enter` / `exit` | fades. Leaving is faster than arriving |

## Rules

- Animate `transform`, `opacity` and `clip-path`. Nothing that causes layout.
- Never from `scale(0)`; start at 0.9 or above. Nothing in the world appears from a point.
- A menu grows from the thing that opened it. Opened by keyboard, it is simply there.
- No `ease-in`. No `transition: all`.
- Press is `scale(0.97)`. Bigger things shrink less.
- A group arrives as a wave with `wave(i)`, and nobody waits past 200 ms.
- Springs for anything you can grab, because they keep the speed of your hand. `startDrag` reports velocity: a flick counts even when the distance does not. Limits push back with `rubber`.
- Hover effects only where there is a real pointer.
- Reduced motion removes movement and keeps fades. Check it.
- Two labels swapping in place: cross-fade through a little blur so the eye reads one change, not two.

## From the animator's desk

| Principle | Where it lives here |
|---|---|
| Squash and stretch | ball drop, coin, switch thumb under the finger |
| Anticipation | the heart crouches before it jumps; the coin dips before the toss |
| Follow through | podium blocks settle, then the avatars land |
| Slow in, slow out | every token above |
| Arcs | tossed coin, spinning ball |
| Secondary action | a haptic tick on each wheel stop |
| Timing | heavy things take `panel`, light things take `pop` |
| Staging | one thing performs at a time; the rest hold still |

## 3D reels

`<Reel name="trophy" play="once" />` plays a rendered sprite sheet and only runs while it is visible. `SpinBall` keeps the speed of your flick and slows on its own. Looping is for loading and celebration. Source: `web/assets3d/render.py` (Blender) and `pack.py`.
