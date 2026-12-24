<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the motion foundations, 2026-12-24

- Skill: /sistema-progetta
- Commit: `a16d4c4` in the worktree `.claude/worktrees/motion-landscape`, which holds the default branch at `9813993`.
- Answers: the route of `.ai-docs/reports/directions/2026-12-23-motion-language.md` (ADR 0039), deliverable 3 of the brief `.ai-docs/reports/briefs/2026-12-23-motion-language.md`.

## Summary

- The motion of Armorer is three lines that close on what changed, written as data: three times (240, 160 and 100 ms), one curve and one more for the signature, three distances that start and three that rest. The data alone carries the dose: Evidence, and whoever asks for less motion, get lines that do not travel.
- Signed by the user on 2026-12-24, with four choices: the values, the names, less motion as a choice of the tokens, and one new colour role (ADRs 0040 to 0042). Nothing is built yet.
- **The signature is blocked.** The owner says that the still field of lines on the opening page seems to move, so by ADR 0038 a calmer picture takes its place first. Level: full, since it adds published tokens and a colour role.

## Goals

A *token* is a named value kept as data. A *transition* is a token that holds a time, a wait and a curve together. The *dose* is how much of the one motion a context gets.

| Goal | How it is told | Met |
| --- | --- | --- |
| Every time, curve and distance of the route is a token | the trial script reads each value from the generated CSS and stops on one that is missing | yes: 12 acts, 0 faults (`source/out/check.txt`) |
| The data alone carries the dose | one script with no test of the context or the preference gives travel in Product and Brand, and none in Evidence or with less motion | yes: 12 acts with less motion, 0 faults (`source/out/check-reduced.txt`) |
| A new screen needs no new rule | a form with a menu, a wrong field, a note and a new row, which the route never drew | yes (`new-screen.png`, `new-screen-phone.png`) |
| What the browser computes is the token | each value compared in every combination of system, theme, context, preference and nested section | yes: 156 combinations, 9,672 values, 0 faults (`source/out/combinations.txt`) |
| Each line is seen on its ground | contrast at least Lc 45, by the Go of the repository | yes: 36 pairs, the lowest 50.71 (`source/out/contrast.txt`) |
| It holds in the worst case | 320 px, text at twice its size, forced colours, three answers open | yes for the lines; what it found in the components is in "Patterns and guidelines" |
| The owner sees what changed, at real speed (criterion 11) | the owner's look on a trial page | on a computer; not on a phone |
| The still field rests (criterion 10) | the owner is asked | **no**: it seems to move |

Asked in this run, each with a recommendation, on a trial page at real speed:

| Question | Answer |
| --- | --- |
| How long the lines take to close: 160, 200, 240 or 300 ms | 240 ms (recommended) |
| Names by what happens, or separate scales of times and curves | by what happens (recommended) |
| Less motion in the tokens, or in the CSS alone | in the tokens (recommended) |
| One colour role added and one widened, two added, or none | one added, one widened (recommended) |
| On a phone: the starts shorten together, or the lines come from outside the window | shorten together (recommended) |
| Does the still field of the opening page seem to move? | "Yes, it seems to move" |
| The motions at real speed, on this computer | "I understand what changed" |
| The sign-off of the foundations | "Yes, I sign them" |

## Non-goals

- **A thing that goes from one place to another**, such as a row dragged or a list put in order. The brief allows it, no screen needs it today, and it would be a transition of its own. Until then the change is a cut, said in words.
- The motion of charts (ADR 0036), springs, and a switch of our own for less motion: it follows the system.
- Components: this gives the gesture its rules and values. The component that first needs it designs its states.
- The calmer picture: the artwork is the owner's, and it is a work of its own.
- What the signed ADRs fixed: the idea, the route, the colours, the type.

## Foundations

Drivers, in order: what moves is what changed; stop it anywhere, it still reads; the reader's hand comes first; few values that make new screens.

### The time

`durations-and-curves.png`: what a screen at 60 Hz shows of the three lines, for four times and three curves. *Route* is `cubic-bezier(.2, .7, .2, 1)`, *sharp* `(.16, 1, .3, 1)`, *soft* `(.2, 0, 0, 1)`.

| Time, curve of the route | The far line is seen to travel for | The two nearest lines stand 2 px apart or more for |
| --- | --- | --- |
| 160 ms | 98 ms | 46 ms |
| 200 ms | 123 ms | 57 ms |
| **240 ms** | 147 ms | 69 ms |
| 300 ms | 184 ms | 86 ms |

- Travel is counted until less than 1 px is left. It is computed from the curve, so it holds at any frame rate.
- **240 ms wins** (the user decided): the lines can be told apart in the frames up to 67 ms, and it stays under the 300 ms of the brief. Its strongest rival is 200 ms: at 60 Hz it shows as many steps of 1 px or more, six, and ends sooner. It would win if a list used all day made 240 ms feel slow.
- **The curve of the route wins** over the sharp one, which has gone 43 to 51% of the way by the first frame at 200 ms or less, and over the soft one, which has gone 6% by then at 240 ms, so the answer looks late.
- Leaving takes 160 ms: never slower than coming, as the brief asks.

### The distance

`reach.png`, the far line at 14, 20, 28 and 42 px.

- In 240 ms the lines stand 2 px apart or more for 44, 52, 69 and 85 ms. At 14 px they are one mark almost at once. At 42 px they stand so far that they belong to the margin, not to the row, and pass the brief's limit.
- **28 px wins**: one line of the text, the most the brief allows.
- The starts are 8, 17 and 28 px: gaps of 8, 9 and 11, each a little wider than the last. At rest they are 1, 5 and 10 px: gaps of 1, 4 and 5. So the outer line goes to about a third of its distance, and the gaps close as those of the artwork do at a ridge, from about 16 to 25 px down to about 2 to 9 (measured on its lines in the scratch copy).

### The fade

`fade-evidence.png`, the lines of an answer in Evidence at 60, 100 and 160 ms.

- **100 ms wins**: the lines are at 56, 83 and 93% of their strength in the first three frames. At 60 ms they are at 77% in the first, almost a cut. At 160 ms they take five frames to pass 90%, and say nothing more.
- The words never fade: they are whole in the first frame.

### The narrow view

`phone.png`, a window of 390 px. The margin is 16 px and the lines start up to 28 px away.

- **The three starts shrink together** to fit the empty space, rounded to whole pixels of the screen (the user decided): 4, 9 and 14 px at 390 px. All three are seen from the first frame.
- The rival keeps the distances whole and brings the lines in from outside the window: one line is seen in the first frame, two in the second. It would win if the lines looked too tight on a real phone.
- The free space is what is empty at the left of the thing, up to its neighbour or the window. **Under 11 px there is no room for lines**, 10 px and the width of one: the change is a cut, and its words say it. This rule was not drawn: no page of the trial has so little space.

### The lines at rest

`at-rest.png`, `at-rest-narrow.png`, `forced-colours.png`.

- Three answers open at once, the worst case, stay three quiet groups in light, in dark and at 320 px.
- Round a dialog the lines keep 1, 5 and 10 px. The focus ring is ink and 2 px wide, the lines are Flux Blue and 1 px: they are not taken for each other.
- **The lines are borders, never grounds.** With forced colours a browser puts its own colour in every ground, and keeps the borders in sight. The route drew two of its lines as grounds, which would vanish: corrected here.

## Colour

One role added, one widened (the user decided, ADR 0042). Measured with `internal/contrast`, Armorer's own Go, on the bytes a screen of sRGB shows. Lc is lightness contrast: 45 is the least for a mark.

| Role | View | On the page | On raised | On pressed |
| --- | --- | --- | --- | --- |
| `color.mark.change`, new: `neutral.20` in light, `neutral.95` in dark | light | 96.83 | 102.77 | 91.02 |
| | dark | -96.04 | -94.68 | -96.44 |
| | Brand | -96.71 | -94.68 | -96.44 |
| `color.border.structure`, its values unchanged | light | 56.53 | 62.47 | 50.71 |
| | dark | -52.30 | -50.95 | -52.70 |
| | Brand | -52.97 | -50.95 | -52.70 |

- No pair misses the target: 36 measured, in three contexts and two themes. Evidence and Product share their values.
- The report of the routes measured with `apca-w3` 0.1.9, before ADR 0034 reached this branch. That library is not used any more, and these numbers replace those of the lines.

## Icons and motion

| Token | Still: Evidence, and less motion | Moving: Product and Brand | For |
| --- | --- | --- | --- |
| `motion.arrive` | 100 ms, a fade | 240 ms | something new is here |
| `motion.leave` | 0 ms, a cut | 160 ms | something is gone |
| `motion.fade` | 100 ms | 100 ms | what may fade and holds no words: a veil, an edge, a mark |
| `motion.line.start.1`, `.2`, `.3` | 1, 5, 10 px | 8, 17, 28 px | where the lines start |
| `motion.line.rest.1`, `.2`, `.3` | 1, 5, 10 px | 1, 5, 10 px | where the lines end, when they stay |
| `motion.line.width` | 1 px | 1 px | each line |
| `motion.signature.gather`, `.light`, `.settle` | 0 ms | 1820 ms; 1560 after 260; 780 after 1820, in Brand alone | the signature, 2600 ms in all |

- One rule for the code: **where the start is the rest, a line that stays fades in where it is, and a line that passes is not drawn; anywhere else both travel, at full strength.** No code asks which context it is in, nor whether the reader wants less motion.
- The three parts of the signature give the route's own values at 261 moments, with a largest difference under 1e-15 (`source/out/signature.txt`).
- Counted against criterion 8 of the brief: three times beside the signature, of four allowed; two curves, of three.
- Icons do not move.

## Tokens

- **Tiers.** Primitives: `primitive.curve.arrive` and `primitive.curve.gather`, which no product reads. Semantic: `motion.*`. No component token: no component exists.
- **Grammar**: `motion.<what happens>`, then the part of the signature; `motion.line.<property>.<n>`, 1 being the nearest. A name never holds a time, a distance, a context, a product or a component. *Close* is not used: it would also mean closing a dialog.
- **Format**: DTCG 2025.10, types `transition`, `cubicBezier` and `dimension`. The two official schemas take all ten files of the trial. Armorer's own reader refuses the four new ones by name, as it should today: increment 1.
- **Modes.** A third choice, `motion`, beside `theme` and `context`: `full` by default, or `reduced`. It comes last, so it wins over the context (ADR 0041).

| File | Holds | Read by |
| --- | --- | --- |
| `motion/constant.tokens.json` | the fade, the width, the rest | every view, as a set |
| `motion/still.tokens.json` | the still dose | every context first; `reduced` last |
| `motion/moving.tokens.json` | the moving dose | Product, Brand |
| `motion/signature.tokens.json` | the signature | Brand |

- **Generation.** The CSS in `source/` is made from the tokens by `source/proto/css.mjs`, a trial. Each transition gives its parts and the whole, such as `--motion-arrive-duration` and `--motion-arrive`; less motion is a last layer, under `prefers-reduced-motion`. How the code writes it is the work of `/progetta`, on the CSS writer of another work not merged yet. The trial also has an attribute that asks for less motion, for its own page alone: it does not ship.

```json
"arrive": {
  "$type": "transition",
  "$description": "Something new is here: how its lines come. They close from where they start to where they end.",
  "$value": {
    "delay": { "unit": "ms", "value": 0 },
    "duration": { "unit": "ms", "value": 240 },
    "timingFunction": "{primitive.curve.arrive}"
  }
}
```

### The three choices, argued

| Choice | Won | Its strongest rival, and why it lost |
| --- | --- | --- |
| Names (ADR 0040) | whole transitions named by what happens: a time cannot be paired with the wrong curve, and a rule reads as a sentence | separate `motion.duration.*` and `motion.curve.*`, as most systems do: free for a need nobody foresaw. But each screen makes the pair again, and `short` says nothing of when to use it |
| Less motion (ADR 0041) | a choice in the data: every platform gets it, and a test holds it | a rule in the CSS alone: one choice less to publish. But the next platform writes the rule again, and no test of the tokens sees it |
| Colour (ADR 0042) | a role for the line that passes; the line that stays is structure | two roles: the lines at rest could change alone. But today the second would be a copy with no need behind it |

## Patterns and guidelines

`new-screen.png` and `new-screen-phone.png`: a form to add a run, stopped at 33 ms in each of its acts. The route never drew it, and it needed no new value or rule.

| When | What happens | Not this |
| --- | --- | --- |
| A row is added: "Boot is in the list" | it is there, whole, in its place by date; the lines close on it; the words say it | the other rows slide to make room |
| A field is wrong: "A commit has only digits and the letters a to f" | the message is there, whole; the lines close on **the message**, not on the field | the field shakes, or both get lines |
| An answer opens | the words are there; the lines come and stay | the panel grows, the words fade in |
| Something is removed | it is gone; the lines close its gap | it fades out while the rest waits |
| A dialog opens, and closes | it is there, whole; the lines close round it, the veil fades. It closes with a cut | it grows from the button |
| A menu, a tooltip, a tab | a cut | a menu that slides |
| Hover, pressed, focus, a key | a cut | a ground that fades in |
| A list put in another order, a filter, a new page, a theme | a cut; the words say what order | rows that travel |
| A wait, and text that arrives a bit at a time | words with a measure; no line until it has ended | a spinner, or lines at each word |
| Several things change at once | none gets lines; the words say how many | lines on each |
| The change is out of view | words where the reader is, with a way to go there | a scroll that starts alone |

- **One mark at a time in a view.** A new act ends the one before.
- What a motion says is in the words too, and they reach a screen reader as a status message. No wrong field, new row or removal is told by lines alone.
- What the trial found in the components, for whoever designs them:
  - lines outside a dialog need its content to scroll in a box of its own: with text at twice its size, on a phone, the words ran out of the first version. Corrected in the trial, and seen again (`at-rest-narrow.png`);
  - there, the dialog opens at the button with the focus, and its question is out of sight above. Not solved here;
  - a button has to let its words wrap: at twice its size one was cut. Corrected in the trial;
  - with forced colours the pages of the trial lose the filled mark of the chosen run and the plus and minus of a question, both drawn as grounds. The colour foundations already ask an edge for the first (ADR 0018).

## Governance and doors

- Version: none is out, so all of this is 0.x (ADR 0011). A new token is a minor version, a changed time with the same meaning a patch, a changed name or meaning a major one.
- Who needs a motion that is not here brings the screen to `/sistema-progetta`, never a time of its own.
- Health, counted at each release: the times and curves written in code that are not tokens, which has to be 0; the needs asked and refused.

| One-way door | How it stays open | Closes |
| --- | --- | --- |
| The names `motion.*`, and the CSS names made from them | no version is out; then a `$deprecated` alias for one major version, with a test that it resolves | at 1.0.0 |
| The choice `motion`, its two values and its default | the same; a third value can be added | at 1.0.0 |
| `color.mark.change`, and the wider meaning of `color.border.structure` | the same; the lines at rest can still take a role of their own, as an addition | at 1.0.0 |

## Pre-mortem

A year later the products fight this part. The three likeliest reasons:

1. **The lines are everywhere.** Someone puts them on hover, on load, on ten rows at once, and they become a decoration. Changed for it: "one mark at a time" and "several at once: none" are rules, and increment 4 puts them in the one helper that draws the lines, so a screen cannot do otherwise.
2. **There is no margin.** In a table inside a card inside a split view, the lines cross other words. Changed for it: the free space is measured to the neighbour, and under 11 px there are no lines. The trial measured it to the window alone.
3. **Someone needs a thing to go from here to there**, finds no token, and writes 200 ms by hand. It holds in part: it is the first non-goal, named, with the door to ask for it. The count of times that are not tokens would show it.

## Tests

| Test | Level | Where | The choice it confirms |
| --- | --- | --- | --- |
| The reader takes `duration`, `cubicBezier`, `transition` and `dimension`, and refuses each invalid fixture of DTCG | unit | `internal/dtcg` | the format |
| The signed table: each value in the 12 combinations of context, theme and motion | unit | `tokens/tokens_test.go` | the values, ADR 0040 |
| With `reduced`, each start is its rest, nothing lasts more than 200 ms, and each value is that of Evidence | unit | the same | ADR 0041 |
| Leaving is never slower than coming; all but the signature is at most 300 ms, the farthest start at most 28 px, the signature at most 5 s | unit | the same | ADRs 0037 and 0038 |
| Names follow the grammar, and each has its line in the changelog | unit | the same | ADR 0040 |
| Each line has at least Lc 45 on each surface | unit | the contrast check of the colour engine, its increment 4 | ADR 0042 |
| The official schemas take each file | unit | `tokens/schemas_test.go` | the format |
| The CSS is the same on each run, and computed values are the tokens in each combination | unit, then browser | the CSS writer | the generation |
| The acts stopped at named times: words whole, no travel with less motion, one mark at a time | browser | with the first component | the gesture |
| The feel on a phone, and at 120 Hz | by the owner | a trial page | criterion 11 |

Tests of today that have to widen, in increments 1 and 2: `TestEachFileHoldsItsOwnKind` (a set holds roles for the first time), `TestEachFileTypesItsColors` (a token that is no colour), `TestModifiersAreTheSignedOnes`, `TestTokensAreTheSignedOnes` and `TestRoleNamesFollowTheGrammar`.

## Plan

Each increment is a pull request that is green and reverted alone.

| # | What | Files | Its tests | Waits for |
| --- | --- | --- | --- | --- |
| 1 | The reader takes the four new types. No token changes | `internal/dtcg/`, `.ai-docs/code/internal/dtcg.md` | the fixtures first | the critique; the type work needs the same reader, so the first to start does it |
| 2 | The tokens: the curve, `constant`, `still` and `moving`; the choice `motion`; `color.mark.change` and the new words of `color.border.structure` | `tokens/`, `CHANGELOG.md`, `.ai-docs/code/tokens.md` | the signed table and the relations above | 1 |
| 3 | The CSS of the motion, with `prefers-reduced-motion` | the CSS writer | computed values in each combination | 2, and the CSS writer of the other work |
| 4 | The gesture, one helper, with the first component that needs it | by `/ux-progetta`, then `/progetta` | the acts, stopped | 3, and that component |
| 5 | The signature: its curve, its tokens, its data | `tokens/motion/signature.tokens.json`, the opening page | 261 moments; the owner's look | 2, and a calmer picture that rests for the owner |

`/progetta` starts from `source/tokens/`, the trial of 2 and 5 together: until increment 5, `still` holds no signature.

## To decide and sign-offs

| What | Recommended | Answer |
| --- | --- | --- |
| The time of the lines | 240 ms | 240 ms |
| The names (one-way door) | by what happens | by what happens, ADR 0040 |
| Less motion (one-way door) | in the tokens | in the tokens, ADR 0041 |
| The colour roles (one-way door) | one added, one widened | one added, one widened, ADR 0042 |
| The narrow view | the starts shrink together | the starts shrink together |
| **Sign-off of the foundations** | sign | **signed on 2026-12-24** |

Left open by an answer: which picture takes the place of the field that seems to move. It is the owner's artwork, so it needs the owner. No proposal for the bar: the faults the trial found are already asked by `craft.md` (forced colours) and by the checklist of `/revisiona` (text at its largest size).

## Independent critique

- Level: full, because it adds published tokens, a choice and a colour role. No subagent ran: the critics of `/direzione-critica` read this design, and ADRs 0040 to 0042 stay `PENDING` until then.
- Not independent: the lead chose the values, drew the trial and wrote its checks. The user judged the feel, on a computer.

## Sources

Read for this report, on 2026-12-24 unless said:

- Design Tokens Community Group, Format and Resolver modules 2025.10, stable, from the repository of the group at commit `882ebd6716ab`; the two official schemas, from `tokens/testdata/dtcg-2025.10/`.
- W3C, WCAG 3 Editor's Draft of 9 December 2026, commit `7f9e9c33ed3a`: "No visual motion", developing, 5 seconds; pseudo-motion and visual stimulation, exploratory.
- W3C, Media Queries Level 5, Working Draft of 19 February 2026: `prefers-reduced-motion`. CSS Color Adjustment Level 1, Candidate Recommendation Snapshot of 16 December 2025: what forced colours change.
- The brief, the route and the research of motion, with ADRs 0011, 0018, 0034 and 0036 to 0039. The Figma file Main was read on 2026-12-23 for the brief and the route; its tools were not available in this run, so it was not read again.
- Tools: Chromium 159.0.8154.58 driven by playwright-core 1.66.1; Node 22.22.1; Go 1.27.5; Pillow for the sheets. Chromium made each render, at a scale of 1, or 2 for the narrow views.

To make it all again: `source/make.sh build <folder>`, then `check`, `shots`, `sheets` and `contrast` with the same folder. `FONTS` names the folder of the fonts, `PLAYWRIGHT` that of playwright-core. The nine sheets came out the same, byte for byte, from an empty folder. With `ARTWORK`, the folder of the owner's artwork, which stays outside the repository, `check` also plays the two acts of Brand and `signature` compares its values; without it, ten acts.

Not verified: a real phone; a screen above 60 Hz; browsers other than Chromium 159; forced colours outside its emulation; a screen reader; the margin measured to a neighbour; whether a calmer picture gathers well in 2600 ms.
