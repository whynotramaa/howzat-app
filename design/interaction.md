# Interaction

## The one question

Before adding motion, ask how often someone will see it.

| How often | Motion | Example |
|---|---|---|
| Hundreds of times a session | Press only | Scoring keys, search results, command menu |
| Many times a day | Under 200ms | Menus, chips, attendance |
| Now and then | 280 to 480ms | Sheets, drawers, page dots |
| Rare and earned | Up to 700ms, confetti up to 1.7 seconds | A badge, a winner, the ticket stub |

## Rules

1. **Answer the finger at once.** Press goes down in 120ms, to 0.97. Small round buttons go to 0.92.
2. **Never start from nothing.** Things appear from 0.95 and a fade, not from zero.
3. **Grow from the source.** A menu opens from its button's corner. Dialogs open from the centre because they belong to the whole screen.
4. **Leave faster than you came.** In at 200ms, out at 140ms.
5. **Let people interrupt.** Every drag uses a spring that starts from the live position and speed.
6. **Speed is intent.** A quick flick closes a sheet even if it hardly moved.
7. **Edges resist, they don't stop.** The further past the end, the harder it pulls back.
8. **Blur the swap.** When two contents trade places, 4px of blur makes it read as one change.
9. **Slow to decide, quick to respond.** Hold-to-confirm fills over 1.2 seconds and lets go in 140ms.
10. **Move only transform and opacity** where you can, so cheap phones keep up. The live pill, sliding selection and page dots are the exceptions, and they are small.

## What each thing does

| Thing | On touch | When it settles | Buzz |
|---|---|---|---|
| Scoring key | Turns ink, 0.96 | New mark inks in over 150ms, score rolls | 8ms |
| Wicket key | Same | Sky flushes ember, then returns | Two longer pulses |
| Undo | 0.97 | Mark goes at once, score rolls back | 8ms |
| Wheel and dial | Follows the finger | Clicks onto the nearest value | 3ms a step |
| Slider | Track thickens, value floats up | Track thins | 8ms at the ends |
| Swipe to start | A dithered trail and sparks follow the knob | The box fills and confetti falls inside it, or the knob springs home | Two pulses |
| Hold to confirm | Fills over 1.2 seconds | Saving, then a tick. Confetti for a finish, once the server has it | Two pulses |
| Toss coin | Rolls, trailing gold dust | Flips to the winner's crest, their colour spreads, confetti falls inside the box | Two pulses |
| Sheet | Follows the handle | Closes or returns by speed | None |
| Standings | None | Rows slide past each other | None |
| Badge | 0.95 | Turns over once | Two pulses |

Buzz works on most Android phones and not in Safari on iPhone. Nothing depends on it.

## Focus and keyboard

- A solid 2px `accent` ring, 2px clear of the control.
- Sheets and dialogs take focus, keep it, and give it back.
- Every gesture has a key: arrows for sliders, wheels, dials and the toss, Space or Enter for hold and swipe, Escape to close.

## Reduced motion

When the phone asks for less motion, springs jump to their end, glows change at once, shine and pulse stop, and lists scroll without gliding. Nothing is lost, because motion never carries the only message.

## Loading and offline

- Show the last synced data first. A skeleton is only for a first visit, and only after 200ms.
- Buttons report their own progress in place. No full-screen spinners.
- Offline is a normal state. It is amber and calm, and it says where the work is.
