<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of canvas tokens, fixes, 2026-12-24: the brief and the reply of the trial

A part of `.ai-docs/reports/reviews/2026-12-24-implementation-canvas-tokens-2.md`. It holds, word for word, what the subagent was given and what it returned, but for the paths of the machine: `<scratch>` is a scratch folder. The verdicts are in the report.

## Brief

You run a mutation trial on a small change of the project Armorer: a design system kept as data, with Go code. Your aim is to find what its tests do not hold.

- The change: <scratch>/round2.diff. It rewrites the check that reads the choices (`theme`, `context`, `medium` and their values) in `CHANGELOG.md`, narrows the grammar of the names of the measures, and corrects the words of `README.md` and of three docs.
- The project after it, a copy that is yours: <scratch>/mut . Make your faults there, and nowhere else.
- Read first, in your copy: `CLAUDE.md`; `.ai-docs/code/tokens.md` and `.ai-docs/code/tokens/tests.md`, which say what each test holds and what no test holds; then `tokens/tokens_test.go`, `CHANGELOG.md`, `tokens/armorer.resolver.json`.

Make six small faults, each alone, that you choose yourself: a value changed, a condition inverted or made a little narrower or wider, an element left out, moved or put twice. At least three in what the tests read (the changelog, the resolver document, the token files), as a person who edits them by hand would make them, and at least two in the changed Go code of `tokens/tokens_test.go`, the helpers included. Prefer the fault that you expect to pass. A fault that does not compile, or that the docs already list among what no test holds, does not count: choose another.

After each fault run, from any folder:
`<scratch>/in-scratch <scratch>/mut go test ./cmd/... ./internal/... ./tokens`
(`./fonts` needs the whole repository and fails in a copy.) Then restore the file, and at the end run once more with no fault, to show that the copy is whole. For Python use `/usr/bin/python3 -I`.

Rules: write nothing in a working tree of the repository; no git command that changes state; no `WebFetch`; no test longer than a minute; no raised privileges; never open `../assets/`. Do not open, in the repository, the reports whose name holds `canvas-tokens`: they hold conclusions, and were taken out of your copy. Write no path of a home folder and no personal detail in your reply: it goes word for word into a public repository.

Return, under 600 words: a table with a row for each fault, numbered M1 to M6: the exact edit (file, text before, text after), the tests that failed or "survived", and, for a survivor, what a reader or a product would meet because of it, its gravity (blocking, important or minor, by "Scale of gravity" of `.claude/skills/revisiona/checklist.md`), and the smallest test or line of doc that would hold it. Then one line on anything the docs say that you saw to be false.

## Reply

Six faults, each alone: all six survived. The last run with no fault passed in all seven packages, and the copy equals the one I kept at the start.

| | Exact edit | Tests | What it lets through | Gravity | Smallest hold |
| --- | --- | --- | --- | --- | --- |
| M1 | `CHANGELOG.md`, before `### Changed`: nothing → ``### Removed``, blank line, ``- The choice `context`.`` | survived | A product reads that `context` is gone, while it stands. Only values are read, never the choice itself: the same line with `brand` as a value fails `TestChangelogNamesTheChoices`. | important | A line in "The changelog" of `.ai-docs/code/tokens.md`: an entry with no value in backticks says nothing to the tests, and stays for the review |
| M2 | `CHANGELOG.md`: ``- The choice `theme`: `light` or `dark`. With none made, light.`` → ``- The choice `theme`: `light`, `dark``` , new line with no indent, ``or `auto`. With none made, light.`` | survived | Markdown keeps the second line in the entry, the test ends the entry there. A product sets `auto`, which selects nothing. With the line indented, `TestChangelogNamesTheChoices` fails. I found no Markdown check in the repository's configuration. | important, though unlikely | A line in the same place: a line with no indent ends the entry, and what follows is not read |
| M3 | `tokens/armorer.resolver.json`, `theme`, `dark`: `[theme/dark.tokens.json]` → `[theme/light.tokens.json, theme/dark.tokens.json]` (each a `$ref`) | survived | No colour changes today, but a role missing from the dark file takes its light value. With `color.mark.node` also deleted from the dark file, every test passes; without M3 that deletion fails several. The signed table still catches a role whose two values differ. | minor | In `TestEachMediumIsOneFile`: each theme names exactly `theme/<theme>.tokens.json` |
| M4 | `tokens/medium/slide.tokens.json`, before `layout`: nothing → a group `color`, typed `color`, with `mark.node`, value `{primitive.brand.primary}`, words "The bullet of a list on a slide." | survived | On a slide alone the violet node has another meaning, against "one meaning per view". The colour is the same, so `TestCanvasesKeepTheColorsOfTheScreen` passes. | minor | In `TestEachFileHoldsItsOwnKind`: only the sheet may hold `color`; the other media hold `layout` and `mark` |
| M5 | `tokens/tokens_test.go`, `TestChangelogSpeaksOfNamesThatStand`: `namesThatDoNotStand(choicesByName(changelog(t)))` → `namesThatDoNotStand(changelog(t))` | survived | The check of choices outside "Added" and "Removed" can be lost with nothing red. With M5, ``- The choice `medium`: `narrow` is wider.`` under "Changed" passes; without it, that test fails. | important | Call `choicesByName` inside `namesThatDoNotStand`, as `choicesThatStand` does, and add ``- The choice `h`: `i`.`` under "Fixed" of the literal, wanting `choice.h.i` |
| M6 | `tokens/tokens_test.go`, `isRoleName`: before `slices.ContainsFunc(views(), …`, nothing → `!strings.HasPrefix(name, "color.") && ` | survived | A colour role may be named after a view, as `color.surface.dark`. All the refused examples of a theme, a context or a medium are measures. A new role still needs its signed row, which a person reads. | minor | `"color.surface.dark"` in the list of refused names of `TestRoleNamesFollowTheGrammar` |

**Tried in the copy:** the tests for M3, M4 and M6 pass with no fault and fail with theirs. The one for M5 passes, and fails when the call is taken out of the helper. For M1 and M2 I propose words only, and wrote no test.

**What the docs say that is false:** `.ai-docs/code/tokens.md`, "The changelog", says that the tests read the choices "as they read the names, both ways and by release", and that in an entry "all that is in backticks with no dot is a value". M1 shows that the name of the choice is not read on its own, and M2 that a line with no indent is left out. I saw nothing else false.
