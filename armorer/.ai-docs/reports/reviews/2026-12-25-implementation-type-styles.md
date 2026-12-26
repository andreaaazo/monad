<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the type styles, 2026-12-25

- Skill: `/implementa`
- Commit: the default branch at `debb0a9b`, merged in the worktree `type-style-sheet`; the change is `04af09ac` and the commit that brings this report.
- Answers: increment 1, the faces, of `.ai-docs/reports/designs/2026-12-25-type-styles.md`, and findings 8 and 11 of its review, `.ai-docs/reports/reviews/2026-12-25-design-type-styles.md`, "ready with fixes".

Words used here. *A face*: one `@font-face` rule, which gives a page a font under a name. *A substitute*: a font of the machine, drawn wider or narrower, that holds the place of a face until it arrives. *A fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Agreed

- Increment 1 of the design, "give a page the faces of the text", from its draft `1-faces.diff`, with fixes 8 and 11 of the review.
- Level: full. The address `fonts/fonts.css` and the names of its fonts are a one-way door from 1.0.0, and the run makes the fixes of a review at the full level.
- Started by the session `manager-sessioni-claude`, on the user's delegation. It also gave two decisions to write for the next increments, below.

## Points

| # | Point | Files | Door | Proof |
| --- | --- | --- | --- | --- |
| 1 | Done. Four faces and a substitute for each family | `fonts/fonts.css` | one-way from 1.0.0: its address and its names | `TestTheFacesAreTheseAlone`, the whole file; `TestTheFacesTakeTheFilesOfTheList` |
| 2 | Done. Each family of the primitives names its substitute | `tokens/primitive.tokens.json` | two-way | `TestTokensAreTheSignedOnes`; `TestEachFamilyHasItsFaceAndItsSubstitute`, both ways |
| 3 | Done. Each style has a face of its weight, in each view | `tokens/faces_test.go` | two-way | `TestEachStyleHasAFaceOfItsWeight`, and its limit alone in `TestAFaceDrawsTheWeightsItDeclares` |
| 4 | Done. What a reader is told | `README.md`, `CHANGELOG.md` | two-way | `TestReadersOfTheFacesAreToldTheirNames`, `TestReadersWithNoPageAreToldWhichNamesToLeaveOut` |
| 5 | Done, finding 8. The two one-way things are in the doc of their path | `.ai-docs/code/fonts.md` | none | read |
| 6 | Done, finding 11. The three lines of `fonts/` name the style sheet | `CLAUDE.md`, `AGENTS.md`, `.ai-docs/overview.md` | none | `cmp` of the first two |
| 7 | Done. The decisions for increments 2 and 3 | ADR 0134, `.ai-docs/topics/design/type.md`, the design | two-way | read |

No generated file changes, and the first link of a page, `armorer.css`, stays as it was. The drafts of increments 2 and 3 still apply over this one, with no conflict (tried in a copy).

What differs from the draft:

- The test compares the whole file, its header too: the draft let two faults pass that take a face away ("Mutation trial").
- Six tests more: the file of each address, the families both ways, the weight of each style and its limit, the names told to a reader, and those that a program leaves out.
- `README.md` says at which sizes a substitute is as wide as its face. The design said it of every size, and it is false for Inter on a slide.
- `README.md` tells a program that reads the tokens with no page to leave the substitutes out: only `fonts.css` defines them.

### The decisions written for the next increments

Both decided by the session `manager-sessioni-claude` on the user's delegation. Neither is signed by the user.

- **The classes keep the words of the styles, which the user decided,** `.type-claim-2`, `-3`, `-4` and `.type-name`, until the user says otherwise.
- **The limit without `text-fit` is 7.4, for 7.1.** With the spacing of the reader "+1,234 MiB/s" is 7.29 em wide in the substitute of Barlow, so at 7.1 it broke on two lines, over the text around it. The sizes come down to 71, 43 and 38 px, for 74, 45 and 40. The session `armorer-stili-testo` measured it, and it was not measured again here. Increment 3 brings the number; the design says in which three places its draft has the old one.

A line was added to the design, under "To decide", since the manager session asked for it there; what it said before is as it was. The review is not touched.

## Mutation trial

A subagent, in its own copy, with the faults of the author unread. **Six faults, six survived.** The words of its reply are below, in short; each was seeded again here.

| # | Fault | Now |
| --- | --- | --- |
| M1 | a space that cannot be broken after `src:`, in the rule of Inter: the browser drops the file, and nothing shows in the diff | caught by `TestTheFacesAreTheseAlone`, which now compares each line as it is written |
| M2 | a line of the header that holds `*/`: it ends the comment, and the rest takes the rule of Barlow with it | caught by the same test, which now compares the header |
| M3 | `README.md` tells a program to ask for the substitutes, where it said to leave them out | left: words. `.ai-docs/code/tokens/unheld.md` names them. Which names they are is held now |
| M4 | `README.md` no longer tells who writes their own `@font-face` to use the same names | left: words, named there |
| M5 | `CHANGELOG.md` puts the substitute before the face | left: words, named there. The data are held by `TestTokensAreTheSignedOnes` |
| M6 | the condition on the heaviest weight taken out of the test of the styles | caught by `TestAFaceDrawsTheWeightsItDeclares`, on literals at both sides of both ends |

It also saw that Inter is narrower on a slide than its substitute. Measured again here on three texts, and true: "Verified".

### The faults of the author

`source/faults.py`, in the folder beside this report, lists them from the files of the change, near values and hard spaces included, and seeds each alone in a copy; `source/faults.txt` holds the result of each. A copy with no fault passes every test but the one in the browser, which reads none of these files.

| Where | Faults | Caught |
| --- | --- | --- |
| `fonts/fonts.css`, each rule, declaration, number and name, and the header | 164 | 164 |
| `tokens/primitive.tokens.json`, each substitute taken out, renamed, doubled, moved before its face | 16 | 16 |
| `CHANGELOG.md`, the item of the faces | 6 | 6 |
| `README.md`, the two items | 15 | 11 |

- **The four left are words,** and `.ai-docs/code/tokens/unheld.md` names them: `@font-face`, "alone" twice, and `Inter Variable`.
- **A first round left six.** The other two were the ending of the names that a program leaves out, `fallback`, and the whole item that says it. That ending comes from the data, so it has a test now, `TestReadersWithNoPageAreToldWhichNamesToLeaveOut`.
- **The 164 of the style sheet again, with the literal of its test left out:** the other tests catch 58. They see a family, a weight that a style takes and a file that are missing. The rest, as a `size-adjust`, a `local()` or `swap`, is held by the literal alone, so whoever changes both is stopped by nothing but the review.
- **Each new test seen to fail without its change:** with no `fonts.css`, five of the seven; with the primitives, the `README.md` and the `CHANGELOG.md` of the default branch, those that name them; with an address that the list lacks, written in the literal too, `TestTheFacesTakeTheFilesOfTheList` alone.
- **The condition in** `TestAFaceDrawsTheWeightsItDeclares`: each part taken out, each end made narrower and wider by one, 7 caught of 7.
- **A first count of those 7 was false, and is not used:** all survived, because the program that writes the fault had not started in the copy. It now stops when the file does not change.
- Each command ran under a cap of 4 GB and a time limit, two at once at the most; none reached the cap.

To run it again, from `armorer/`: `mise exec -- python3 <the script> . <an empty folder>`.

## Surface

None: a static file that a page links. The faces come from the folder beside it, never from the network of others.

## Rollout

- It takes effect when a page links `fonts/fonts.css`. No page of Armorer does yet; the classes that use the faces come with increment 2.
- After the merge, from `armorer/`: `task test:unit`, and `task generate:check`, which finds nothing to write.
- The signal to go back: CI red on the default branch, or a text that stays in Arial in a page that links the file.

## Checks

- The fast checks of the whole repository, `cmp`, `git diff --check` and `task check`: green. One run before the last was red, since `source/faults.py` was not formatted as the repository asks.
- `task test:unit` of the whole repository, the browser test of the style sheet among them: green.
- `task lint` and `task fmt:check` in `armorer/`: no finding.
- `task generate` writes nothing new.
- Only CI can show: nothing of this change. It has no long test.

## Verified

- **The four files load,** each under the name of its token, in Chrome headless shell 159.0.8154.112, the browser that `mise.toml` pins; so do the five rules of the substitutes, with the fonts of this machine that have the widths of Arial, Times New Roman and Courier New.
- **The weights in the rules are those of the files,** read with fontTools 4.61.1: Barlow Medium 500, Inter 100 to 900, JetBrains Mono 100 to 800, Literata 200 to 900.
- **The width of each face against its substitute,** in per cent, on three texts in English, German and French, without the fitting of letters to pixels:

  | Face | At the sizes of a window and of a sheet | On a slide and a cover |
  | --- | --- | --- |
  | Barlow 500 | 99.3 at 21 to 98 px, 99.2 at 138 | the same: its file has one drawing for every size |
  | Inter 400, 500, 600 | 100.3, 101.2, 100.3 at 16 px; 99.3, 100.3, 99.5 at 18 | 92.2, 93.9, 94.0 at 36 and at 56 px |
  | JetBrains Mono 400 | 100.0 | 100.0 |
  | Literata 400 | 99.4 at 21 px, 99.3 at 24 | 98.5 at 48 px, 98.1 at 56 |

  The letters of Inter get narrower up to 32 px, by the axis `opsz` of its file, and `size-adjust` has one value for every size. So who saves a slide to a file waits for the faces.
- **Seen:** `faces-and-substitutes.png`, in the folder beside this report, at 1440 px. Each text takes as many lines in the substitute as in the face; with neither, the text in Literata takes one line less. The bolder Barlow and the italic are imitations, as `README.md` says.
- `size-adjust` is in Chrome and Firefox from 92 and in Safari from 17; `font-display` from 60, 58 and 11.1.

Not verified:

- Firefox, Safari, Windows, macOS and a phone: nothing was drawn there. Arial, Times New Roman and Courier New themselves are not on this machine.
- A page seen while its fonts arrive over a slow network.

## Way back

`git revert` of its commit, alone, until increment 2 stands on it. Nothing is released, and no page links the file.

## Independent critique

- Level: full, because it publishes an address and names, a one-way door from 1.0.0.
- No subagent ran as critic: at this level the critics of `/revisiona` judge, and they did on the design. This run makes the fixes of that review, so no new one follows.
- Trials: M1 to M6, above. Count M: 6 faults, 6 survived, 3 now caught, 3 left, words alone. Cost: 119,061 tokens, 6.9 minutes.
- To decide: none.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, fixed | seeded again in each rule: red | `held:` `.claude/skills/implementa/SKILL.md`: "change or delete alone each value". The rung is the test, on the whole file |
| M2 | Accepted, fixed | seeded again: red | as M1 |
| M3, M4, M5 | Accepted, left | words alone | |
| M6 | Accepted, fixed | the condition taken out again: red | `held:` `.ai-docs/code/tokens/tests.md`: "each limit is a function of its own, tried on literals on both sides of its edge" |
| The width of Inter on a slide | Accepted, fixed in `README.md`, `CHANGELOG.md` and `.ai-docs/code/fonts.md` | measured again, above | `held:` `.claude/skills/revisiona/checklist.md`: "The description of a token is true in every medium that draws with it, or names those where it holds" |

## Sources

- The design, its draft and its review, at `ccba80df`; ADRs 0028, 0033, 0097, 0123, 0133, 0134; the principles and the checklist.
- The Figma file, read only, on 2026-12-25: Brand Foundations and Color Specification, but for its old Brand Book frame. It says nothing on how a face reaches a page. Its pages on type stayed closed (ADR 0029).
- MDN browser-compat-data, branch `main`, `css/at-rules/font-face.json`, on 2026-12-25. CSS Fonts 4, editor's draft, branch `main` of `w3c/csswg-drafts`, the same day: `local()` takes the full name of a font or its PostScript name.
- Tools: Go 1.27.5, the browser and golangci-lint as pinned; fontTools 4.61.1, `curl` and Python 3 of the machine.
