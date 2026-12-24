<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# System of the motion foundations, 2026-12-24

- Skill: /sistema-progetta
- Commit: `e825a01` in the worktree `.claude/worktrees/motion-landscape`, which holds the default branch at `d2426cb`.
- Answers: `.ai-docs/reports/crits/2026-12-24-design-systems-motion-foundations.md`, findings 1 to 12, 15 and 17 to 19, "ready with fixes": these are its fixes, made with no new crit. `.ai-docs/reports/systems/2026-12-24-motion-foundations.md` stays as the photo of the first round.

## Summary

- The gesture is the same, three lines that close on what changed. Now a removal shuts a gap as wide as the list, the lines rest at 1, 4 and 10 px, and with less motion a change is a cut whose words say where it is, with a link to the place.
- One token is new, `motion.line.clearance`, 4 px: the space a line keeps from letters, icons and rings. The user signed the corrected foundations on 2026-12-24. Nothing is built yet, and the signature still waits for a calmer picture.
- Every check of this report was seen to fail: 15 faults seeded, 15 found. Level: full, as the crit it answers, with no new crit (ADR 0016).

## Goals

A *token* is a named value kept as data. The *dose* is how much motion a context gets: *still* for Evidence and for who asks for less motion, *moving* for Product and Brand. The *seam* is the line where two rows meet once the one between them is gone.

| Finding | Fix | Seen in |
| --- | --- | --- |
| 1, the removal read as a menu icon | three lines as wide as the list, in the empty space under the seam, that close on it; the same for a Brand note that closes | `removal.png`, `note-brand-close.png`; a blind look, below |
| 2, nobody saw it on a phone | out of the window no lines; the words name the place, and the place is a link to it | `removal-phone.png`; `place.mjs`, at 390 and 320 px and with text at 200% |
| 3, no mark with less motion | `motion.arrive` is 0 ms in *still*: a cut, and the words say where | third rows of `removal.png` and `landing.png`; `table.mjs` |
| 4, the setting not followed | a setting that changes takes what runs to its last frame, the signature too | `follow.mjs`: three acts and the signature, asked by the system and by the page |
| 5, a check blind to the lines | the boxes of the lines are compared frame by frame | `still.mjs`, 11 acts |
| 6, tokens compared with themselves | a table written by hand; the relation "start = rest"; themes and contexts inside a page | `table.mjs`: 666 cases, 20,646 values |
| 7, "the data alone" | said as it is: the data stop the movement, one rule gives the fade; the rule has its check | `still.mjs`, without the rule |
| 8, a division by zero | a signature of 0 ms is its last frame, and its code no longer asks for the setting | `follow.mjs` |
| 9, no common measure | one: from the edge of what changed to the **far side** of the line; the words corrected | `measure.mjs`: 14 cases, at scale 1, 2 and 3 |
| 10, increment 5 not whole | every file of the signature is listed | "Plan", increment 6 |
| 11, the rest read as a frame | 1, 4 and 10 px | `rest.png`, beside 1, 5 and 10, at scale 1 and 2 |
| 12, the lines landed on the icon and the ring | `motion.line.clearance`, 4 px from both | `landing.png`; `air.mjs`, on the pixels |
| 15, two steps in one increment | the colour role goes alone, and first | "Plan", increment 1, tried on a copy |
| 17, distances by hand, a rule only in words | all read from the tokens; under 11 px no line is drawn | `room.png`, from 16 to 4 px |
| 18, texts and tests left behind | the resolver names colour and motion; the tests to widen are listed again, and are more | "Tests" |
| 19, "one line of the text away" | "at the reading size. It does not grow with the text" | `source/tokens/motion/moving.tokens.json` |

Asked in this run, each with a recommendation, on a trial page at real speed:

| Question | Answer |
| --- | --- |
| The space from the focus ring: 4 px, as from letters, or 2 as the crit wrote | 4 px everywhere (recommended) |
| The way to the place: a link always, or only when the place is out of the window | a link, always (recommended) |
| The sign-off of the corrected foundations | "Yes, I sign them" |

## Non-goals

- Finding 13, the dialog that opens at its buttons with text at 200%: it is for who designs the dialog. The check of the trial still shows it, 764 px seen of 1212.
- Finding 14, the last frame of the signature: it waits for the calmer picture, which is the owner's.
- Findings 16 and 20: corrected by the crit, and a preference.
- As in the first round: a thing that goes from one place to another, charts, springs, a switch of our own, components.

## Foundations

### A gap that shuts

`removal.png`, `note-brand-close.png`.

- What leaves is gone in the first frame, and its neighbours have already met. Three level lines, as wide as the list, start in the empty space under the seam and close on it in 160 ms.
- They take the space there is: on the list of the trial 4, 8 and 13 px under the seam, since the circle of the next row is 17 px away. Under a question, where nothing is near, the whole 8, 17 and 28.
- **A blind look**, asked by finding 1: a visual critic saw the two strips alone, with no word of ours. Its first reading was a row removed between Audio and Disks, "its gap closed there", likely; and a section "just collapsed", close to sure. A menu icon is no longer the first reading; for the note it is still among the others, with a loading placeholder. For the list the others are a drop position and a fault of drawing. It added that in the first frame the lines crowd "Disks": they keep their 4 px, and the alternative is to draw nothing.
- The strongest case for the rival, a short mark in the margin: it never comes near a word. It lost because two readers saw a menu.

### The place, in words

`removal-phone.png`, `new-screen.png`.

- "Boot, between Audio and Disks, is no longer in this list." The place is always a link: it brings the row after the gap to the middle of the window, and gives it the focus. One sentence, whether the place is in sight or not (the user decided).
- The words are near the button just pressed, and come into the window by themselves. What is out of the window draws no line.
- With less motion these words are the only sign, so no list may leave them out.

### One measure

- Every distance goes from the edge of what changed to the far side of the line. So the nearest line at rest, 1 px, touches the edge, and round a dialog it is the dialog's own line.
- **The space kept free**, `motion.line.clearance`, is 4 px from the nearest letter, icon, focus ring or edge that is not the line's own. A message whose icon stands on its edge gets its lines 4 px before the icon. The crit asked 2 px from the ring: drawn, the lines and the ring looked like one double line, and it was a second number (the user decided).
- At the window the lines keep one more width free. So with less than 11 px, `rest.3` and `width`, there are none (`room.png`): the change is a cut, and its words say it.
- On a phone, where the margin is 16 px, the starts are 4.5, 9 and 15 px at scale 2, and 4.33, 9 and 15 at scale 3. A dialog there keeps 21 px, set by the browser, and starts at 13 and 21.

### At rest

`rest.png`. At 1, 4 and 10 px the gaps are 2 and 5 px, so they narrow towards the edge as they do while they move. At scale 1 the difference from 1, 5 and 10 is small but seen: before, two gaps almost equal, a frame.

### Less motion

- *Still* cuts: `arrive`, `leave` and the signature last 0 ms. A line that stays fades in where it is, by `motion.fade`, 100 ms.
- What the rule does, measured again: with a time of 0 ms the data stop the movement alone. Without the rule the three lines are made and gone before a frame is painted, but the lines that stay lose their fade. The rule stays, with its check.
- The gesture and the signature listen to the setting in one case only, to end what runs when it changes. They never ask which value it has.

## Colour

No value changed. `color.mark.change` was tried in a copy of `tokens/` with the check of the repository, which came to the default branch after the first round (`source/increment-1.patch`). Lc is lightness contrast; 45 is the least for a mark.

| `color.mark.change` | On the page | On raised | On pressed |
| --- | --- | --- | --- |
| light | 96.8 | 102.8 | 91.0 |
| dark | -96.0 | -94.7 | -96.4 |
| Brand | -96.7 | -94.7 | -96.4 |

No pair misses the target. The lowest of the lines is still `color.border.structure` on pressed in light, 50.71.

## Icons and motion

| Token | Still | Moving | For |
| --- | --- | --- | --- |
| `motion.arrive` | **0 ms**, a cut | 240 ms | something new is here |
| `motion.leave` | 0 ms, a cut | 160 ms | something is gone |
| `motion.fade` | 100 ms | 100 ms | a veil, an edge, a mark: what may fade and holds no words |
| `motion.line.start.1`, `.2`, `.3` | 1, **4**, 10 px | 8, 17, 28 px | where the lines start |
| `motion.line.rest.1`, `.2`, `.3` | 1, **4**, 10 px | 1, **4**, 10 px | where they end, when they stay |
| `motion.line.clearance`, **new** | 4 px | 4 px | the space kept from letters, icons and rings |
| `motion.line.width` | 1 px | 1 px | each line |
| `motion.signature.gather`, `.light`, `.settle` | 0 ms, the last frame | 1820; 1560 after 260; 780 after 1820 | the signature, in Brand alone |

In bold what changed. The signature gives the values of the route at 261 moments, as before.

## Tokens

- `source/tokens/` holds the corrected files: `motion/constant`, `still`, `moving` and `signature`, and the resolver, whose name and words now say colour and motion. The primitives and the themes are those of the first round. The two official schemas take all ten files.
- `clearance` is in `constant`, since no choice changes it. A name says a use, never a number, as the rest of the grammar (ADR 0040).

```json
"clearance": {
  "$description": "The space kept free between a line and the nearest letter, icon, focus ring or edge that is not its own.",
  "$value": { "unit": "px", "value": 4 }
}
```

## Patterns and guidelines

Changed or added; the rest of the first round holds.

| When | What happens | Not this |
| --- | --- | --- |
| A row is removed, in sight | it is gone; three lines as wide as the list shut its gap; the words say where | short lines in the margin |
| A row is added, removed or put back, out of sight | no lines; "Boot, between Audio and Disks, is in the list", with the place as a link | a scroll that starts alone, or lines nobody sees |
| The first or the last row | "before Disks", "after Memory" | "between" with one name |
| The focus goes to what changed | first the page settles, focus and scroll, then the lines are measured | lines measured before, that fall on another row |
| Less than 11 px beside the change | a cut, and its words | two lines, or thinner ones |
| The reader asks for less motion while something moves | the last frame, at once | the act that ends its time |

The fourth row is a fault of this run: on a phone the words moved the page, and the lines closed across the text of another row. The check on the pixels found it.

With forced colours the plus and minus of a question and the filled mark of the chosen run still vanish, as the first round said: they are of the components, and wait for them.

## Governance and doors

| One-way door | How it stays open | Closes |
| --- | --- | --- |
| The name `motion.line.clearance`, with those of the first round | no version is out; then a `$deprecated` alias for one major version, with a test that it resolves | at 1.0.0 |

- `motion.arrive` in *still*, from 100 to 0 ms, and the middle rest, from 5 to 4 px, are changes of a value not published yet: no consumer, no migration.
- The rest of the first round holds: a need with no token comes to `/sistema-progetta`.

## Pre-mortem

A year later the products fight this part. The three likeliest reasons:

1. **The measure of the free space is a small program.** It looks for letters, icons and rings near the line, and each platform would write its own. It holds: increment 5 has one helper for the web and the checks of this report go with it, on pixels, so another platform knows when it is right. If a second platform finds it too dear, the margin can be promised by the layout.
2. **The words are left out,** because on a wide screen the lines seem enough. Then with less motion nothing tells. Changed for it: the words are asked in every list, and the test of the gesture reads them.
3. **A list in a dense table has no space under the seam.** Then the lines vanish and the removal is a cut. Accepted: with `density` not designed yet, it is a question for it.

## Tests

The faults each check was seen to find are in `source/faults.py`, and what it said in `source/out/checks.txt`. The expected values are written by hand in each check, or read from the pixels.

| Check of the trial | What it holds | Seeded faults it found |
| --- | --- | --- |
| `table.mjs` | every value in every page and section, in the two themes and by the two ways to ask for less motion | the still dose travels; still without the signature; a theme only on the page; the old rest; no space to the letters |
| `still.mjs` | in *still* nothing moves, nothing passes, and what stays fades in; in *moving* it does move | the still dose travels; no rule |
| `measure.mjs` | each distance, at rest and at the start; none under 11 px | the old rest; another point of measure; no least room |
| `air.mjs` | six boxes of lines in each of 33 cases, none in two more where the place is out of the window, and no ink within 3 px | no space to the letters; the place kept before the scroll; the face read as one word |
| `follow.mjs` | the setting ends what runs; 0 ms is the last frame | the acts, then the signature, do not follow; a total of 0 is divided |
| `place.mjs` | no line out of the window; the words, and the way to the place | lines out of the window; words that lead nowhere |

- `air.mjs` allows 3 px, not 4, for the soft edge of a letter.
- With forced colours the removal drew nothing at first, and `air.mjs` passed, since it had no line to look at. Now it counts them.

In the code:

| Test | Level | Where | The choice it confirms |
| --- | --- | --- | --- |
| The new role has its pairs, each at least Lc 45 | unit | `tokens/contrast_test.go`, on `tokens/contrast.json` | ADR 0042 |
| The reader takes `duration`, `cubicBezier`, `transition` and `dimension`, and refuses each invalid fixture of DTCG | unit | `internal/dtcg` | the format |
| The signed table in the 12 combinations; with `reduced` each start is its rest, and each value is that of Evidence | unit | `tokens/tokens_test.go` | ADRs 0040 and 0041 |
| Leaving is never slower than coming; nothing but the signature is over 300 ms | unit | the same | ADR 0038 |
| Computed values are the table, in each page and section | browser | the CSS writer | the generation |
| The six checks above | browser | with the first component, on its real states | the gesture |
| With `reduced` and Brand together, the signature lasts 0 ms; a total of 0 is the last frame; the setting ends it | unit, then browser | increment 6 | ADR 0041 |
| The feel on a phone, and at 120 Hz | by the owner | a trial page | criterion 11 of the brief |

Tests of today to widen for the motion tokens, found by putting the files in a copy and by reading each one: `TestTokensAreTheSignedOnes`, `TestTokensAreDescribedAndInsideSRGB`, `TestModifiersAreTheSignedOnes`, `TestRoleNamesFollowTheGrammar`, `TestEachFileHoldsItsOwnKind`, `TestEachFileTypesItsColors`, `TestChangelogNamesTheRoles` with `TestNewestReleaseSaysWhichNamesStand`, `TestDescriptionsNameRolesThatExist`; and two that came with the contrast check: `TestEveryRoleHasPair`, which would ask a contrast of a time, and `TestContrastSchemaNamesTheChoicesOfTheDocument`, since the document gains the choice `motion`.

## Plan

It replaces the plan of the first round. Each increment is a pull request that is green and reverted alone.

| # | What | Files | Its tests | Waits for |
| --- | --- | --- | --- | --- |
| 1 | The colour role: `color.mark.change`, and the wider words of `color.border.structure` | `tokens/theme/light.tokens.json`, `dark.tokens.json`, `tokens/contrast.json`, `tokens_test.go`, `contrast_test.go`, `CHANGELOG.md`, `.ai-docs/code/tokens.md` | the signed table and three signed pairs. Tried on a copy: with `source/increment-1.patch` the tests of `tokens` and `internal` pass | nothing |
| 2 | The reader takes the four new types. No token changes | `internal/dtcg/`, `.ai-docs/code/internal/dtcg.md` | the fixtures first | nothing; the type work needs the same reader, so the first to start does it |
| 3 | The motion tokens: `curve.arrive`, `constant`, `still` and `moving` without the signature; the choice `motion` | `tokens/primitive.tokens.json`, `tokens/motion/`, `armorer.resolver.json`, `contrast.schema.json`, the tests listed above, `CHANGELOG.md`, `.ai-docs/code/tokens.md` | the signed table and its relations | 2 |
| 4 | The CSS of the motion, with `prefers-reduced-motion` | the CSS writer | `table.mjs`, made a test | 3, and the CSS writer of the other work |
| 5 | The gesture, one helper, with the first component that needs it; the setting ends what runs | by `/ux-progetta`, then `/progetta` | the six checks | 1, 4 and that component |
| 6 | The signature | `tokens/motion/signature.tokens.json`; `still.tokens.json`, its signature of 0 ms; `primitive.tokens.json`, `curve.gather`; `armorer.resolver.json`, the list of Brand; the signed table in `tokens_test.go`; `CHANGELOG.md`; `.ai-docs/code/tokens.md`; the opening page | 261 moments; `reduced` with Brand; a total of 0; the setting; the owner's look | 5, and a calmer picture that rests for the owner |

## To decide and sign-offs

| What | Recommended | Answer |
| --- | --- | --- |
| The space from letters, icons and rings (one-way door: a name) | 4 px everywhere | 4 px everywhere, ADR 0040 |
| The way to the place | a link, always | a link, always |
| **Sign-off of the corrected foundations** | sign | **signed on 2026-12-24** |

Already decided on the crit: the wide removal, the cut with words, the rest at 1, 4 and 10 px.

## Independent critique

- Level: full, as the work it fixes. No critic judged it: this run makes the fixes of a crit "ready with fixes", which asks no new crit (ADR 0016).
- One subagent looked at two strips and was told nothing, as finding 1 asked. Its answer is in "A gap that shuts".
- No proposal for the bar. The line the user added on the crit, a check has to be seen to fail, is what found the two faults of this run.

## Sources

- The crit and the first round, with their sources, all in the repository at `e825a01`; `source/make.sh` builds on both and on the kit of `.ai-docs/reports/directions/2026-12-23-motion-language/source/`.
- The Figma file *Personal Brand → Main* was read in this session on 2026-12-23. **Its server did not answer in this run**, so nothing was read again; no colour or mark of it changed here.
- Design Tokens Format and Resolver Modules 2025.10, by the two official schemas kept in `tokens/testdata/`.
- Tools: Chromium 159.0.8154.58 driven by playwright-core 1.66.1, Node 22.22.1, Go 1.27.5, Pillow for the sheets. The faces are those `fonts.sha256` of the kit names, not the files now in `fonts/`.

Not verified: a real phone; a screen above 60 Hz; browsers other than Chromium 159; forced colours outside its emulation; a screen reader, for the words and the link; the feel of the removal on more than one person.
