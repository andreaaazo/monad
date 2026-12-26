<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the type faces, 2026-12-25

- Skill: `/implementa`
- Commit: `026c9d90`, merged in `48b6b642` with the branch of the pinned browser at `d7dfcd4a` (pull request 368, not on the default branch yet). The change is `6e103c4c` and the commit that brings this report.
- Answers: `.ai-docs/reports/reviews/2026-12-25-type-faces.md`, "ready with fixes", findings 1 to 10.

Words used here. *A face*: one `@font-face` rule, which gives a page a font under a name. *A substitute*: a font of the machine that holds the place of a face until it arrives. *A fault*: a small change made on purpose, to see whether a test fails; one that no test sees *survives*.

## Agreed

- All ten findings, decided by the session `manager-sessioni-claude` on the user's delegation. None is blocking, so no new review follows, as long as the change stays on them.
- Two conditions came with them. The code that tells a page it lost a face is tried as a reader copies it, with Inter installed too. The browser test is red when a file is missing, when its address is wrong and when the file is of another font.
- Level: full, the level of the review it answers.

## Points

| # | Point | Files | Proof |
| --- | --- | --- | --- |
| 1 | Done. `%5B` and `%5D` in the two addresses | `fonts/fonts.css` | `TestTheFacesTakeTheFilesOfTheList`, red on the bare brackets. The server of the JDK answers 200 to the four, 400 to the bare form |
| 2 | Done. The code for a page, in its own section, with the case of the installed Inter | `README.md`, "Fonts in a web page" | `TestAPageDrawsWithEachFile`, `TestThePageCheckStopsWithoutAFace`, `TestThePageCheckAsksForEachFaceOfAStyle`; 16 cases tried, below |
| 3 | Done. Each substitute is as tall as its face | `fonts/fonts.css` | `TestTheFacesAreTheseAlone`. The heights were read again in the font files; eight styles move by 0 px when the faces arrive |
| 4 | Done. Another origin, a content policy, a pasted sheet | `README.md` | words; each case tried |
| 5 | Done. A page loads the four faces in the pinned browser | `fonts/faces_test.go` | red in 12 cases of 12, below |
| 6 | Done. In a page Inter is `Inter` | `README.md` | words. The half that belongs to the views stays with their work |
| 7 | Done. A family shown whole | `README.md` | `TestReadersOfAPageAreToldAFamilyOfTheTokens` |
| 8 | Done. The names of the files may change, said to a page and to a program | `README.md`, `CHANGELOG.md` | words; `TestReadmeLinksToThePathsThatItShows` for the links |
| 9 | Done. "Never beside this style sheet" | `README.md` | words |
| 10 | Done. The width on a plain screen of Linux | `.ai-docs/code/fonts.md` | measured in the review |

Every door is two-way. No promised name changes: the address of the sheet and the names of its fonts are those of the review.

What differs from the words of the findings:

- **1.** The test writes each file of the list as an address and looks the address up, where the finding asked to decode the address. So it refuses the bare brackets too.
- **2.** `README.md` also shows the line of the link. The test builds its page from that line, and runs the code as a module, as `README.md` says.
- **5.** Loading is not enough to know a file, since the file of another font loads too. The test draws an `&` with each face, at 1000 px. Its width and its right edge differ in all 24 files, and are the same under two settings of the machine. The four pairs of numbers are literals.

### The code of `README.md`, as a reader copies it

`source/reader.py`, in the folder beside this report, takes the code out of `README.md`, puts it in a `<script type="module">` and opens the page. **16 cases of 16 do what `README.md` says, on this machine, where Inter is installed, and again with the Liberation fonts alone.**

| It goes on | It fails |
| --- | --- |
| every file, over HTTP, from the disk, and a second late; another origin with its header; a policy whose `font-src` has the fonts | each file missing in turn, and all of them; a wrong address of the sheet; the sheet apart from its folders, or pasted in the page; another origin with no header; a policy that leaves the fonts out |

- With the file of Inter missing, this machine draws its own Inter, so the page looks right, and the code fails all the same.
- It goes on when a file holds another font, as `README.md` promises nothing there. That is for the test of the repository.

### The three conditions on the browser test

| The fault, on each of the four faces | `TestAPageDrawsWithEachFile` |
| --- | --- |
| its file is missing | red, 4 of 4 |
| its address is wrong, in the sheet and in the literal of the other test | red, 4 of 4 |
| its file holds another font: another weight of Barlow, or the italic | red, 4 of 4; red again when it is the address that names that file |

## Mutation trial

A subagent, in its own copy of `6e103c4c`, with the faults of the author unread. **Six faults, six survived.** Its brief and its reply are in `critique.md`, in the folder beside this report. Each was seeded again here, on the change as it is now.

| # | Fault | Now |
| --- | --- | --- |
| M1 | the code of `README.md` goes on when a file does not arrive | caught by `TestThePageCheckStopsWithoutAFace`, which now has files that hold no font |
| M2 | the code sets a name it never declares, which a module refuses | caught by both browser tests, which now run it as a module; so is a `return` outside a function |
| M3 | the substitute of Inter turns bold at 500 and not at 600, in the sheet and in the literal | left, and named in `.ai-docs/code/tokens/unheld.md` |
| M4 | a `unicode-range` more, in both places, which leaves letters out | left, and named there |
| M5 | the test of the weights reads no style, and passes | caught by `TestThePageCheckAsksForEachFaceOfAStyle`: both tests now read the styles with one function |
| M6 | `README.md` sends a page to another style sheet | caught by both browser tests, which take the link from `README.md` |

It also found five sentences that said too much or too little. All five were true, and are mended:

- **The command line of a browser does not wait for the code.** `--print-to-pdf` on a page with no Barlow writes the PDF in Liberation Sans and exits 0 (run again). `README.md` says it, and that what saves a page runs the code first.
- "Gives no error" was too strong: the console of the browser does say that a file is missing.
- The error is a `NetworkError` when a file does not arrive, and the message of the code when the sheet is not there.
- A policy with no `font-src` refuses the faces by its `default-src`. One that forbids a script inside the page also stops the code itself, in silence (both run again).
- `fonts/fonts.json` lists the files by their path at the origin, not by their place here.

### The faults of the author

`source/faults.py` seeds each alone in a copy, and `source/faults.txt` holds the result of each: 394 faults, 265 caught.

| Where | Faults | Caught |
| --- | --- | --- |
| the files of the fonts, missing or of another font | 8 | 8 |
| `fonts/fonts.css`, each rule, line, number and name | 152 | 152 |
| the same written in the literal of its test too, with M3 and M4 | 165 | 51 |
| `README.md`, the code, the section and the item for a program, with M1, M2 and M6 | 62 | 48 |
| `CHANGELOG.md`, the item of the faces | 7 | 6 |

- **The 114 written twice** are the widths, the heights and the `local()` of a substitute, a rule of `Inter fallback`, `swap`, and weights that no style takes. Finding 5 leaves them to a review, and `unheld.md` names them.
- **Of the 15 in the words, one is a link,** to `CHANGELOG.md`, that `TestReadmeLinksToWhatIsThere` holds in the repository and not in the copy. The others are words, named there.
- The faults of the sheet ran on `6e103c4c`. What changed after it only makes its tests stricter.
- Two at a time, each command under a cap of memory and a limit of time; none reached the cap.

## Surface

None: a static file that a page links. The fonts come from the folder beside it, never from the network of others.

## Rollout

- It takes effect when a page links `fonts/fonts.css`. No page of Armorer does yet, so nothing that is seen changes, and no render of a page changes with it.
- After the merge, from `armorer/`: `task test:unit`, and `task generate:check`, which finds nothing to write.
- The signal to go back: CI red on the default branch, or a text that stays in Arial in a page that links the file.

## Checks

- On `6e103c4c`, for the whole repository: the fast checks, with `cmp` and `git diff --check`, green; `task test:unit` green, the twelve Go packages of Armorer among them.
- On the tree of this commit, but for two lines of this report: the same two again, green.
- Only CI can show: that the two browser tests pass on its machine, in the job Test. Red there reads "a page draws an & of the width and the right edge …".

## Verified

- The heights in the sheet are those inside the font files, over the `size-adjust` of each rule, with fontTools 4.61.1.
- The base of the letters, before and after the faces arrive, in eight styles: the same to a tenth of a pixel.
- Three packages now open the pinned browser: `fonts/` takes 0.4 to 2.1 s, the longer on a machine under load.

Not verified:

- Firefox, Safari, Windows, macOS and a phone; the real Arial, Times New Roman and Courier New.
- The change on top of the default branch once pull request 368 is there: it is merged again before `/consegna`.

## Way back

`git revert` of its commit, alone, until the classes of the styles stand on it. Nothing is released, and no page links the file.

## Independent critique

- Level: full, since it makes the fixes of a review at the full level.
- No subagent ran as critic: at this level the critics of `/revisiona` judge, and they did on this code. This run makes the fixes of that review, "ready with fixes", so no new one follows.
- Trials: M1 to M6, above. Count M: 6 faults, 6 survived, 4 now caught, 2 left and named; 5 sentences mended. Cost: 146,618 tokens, 14.2 minutes.
- Brief and reply, word for word: `.ai-docs/reports/reviews/2026-12-25-implementation-type-faces/critique.md`.
- To decide: none new. The line for the checklist that the review proposes still waits for the yes of the user in person.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, fixed | seeded again: red | `held:` `.ai-docs/code/internal/browser.md`: a file that is missing is an error of the package by itself, so it could not show that the code stops |
| M2 | Accepted, fixed | seeded again: red | `held:` `.claude/skills/revisiona/checklist.md`: "A rule that a doc gives to copy is tried as its reader copies it" |
| M3, M4 | Accepted, left | seeded again: green. A value written wrong in two places, as finding 5 leaves them | |
| M5 | Accepted, fixed | seeded again in the shared function: red | `work:` two walks over the same styles |
| M6 | Accepted, fixed | seeded again: red | as M2 |
| The five sentences | Accepted, mended | the print and the two policies run again | as M2 |

## Sources

- The review, its folder and its critique, at `026c9d90`; `.ai-docs/code/internal/browser.md` and the package, at `d7dfcd4a`; ADRs 0028, 0033, 0133 and 0140; the principles and the checklist.
- The Figma file was read at the start of this work, the same day, and says nothing on how a face reaches a page. Its pages on type stay closed (ADR 0029).
- Tools: Go 1.27.5, golangci-lint, Ruff and Chrome headless shell 159.0.8154.112 as pinned; fontTools 4.61.1, `jwebserver` of OpenJDK 25, `pdffonts` and Python 3 of the machine.
