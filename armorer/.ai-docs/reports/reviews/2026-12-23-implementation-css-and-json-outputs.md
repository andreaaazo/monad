<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the css and json outputs, increment 1, 2026-12-23

- Skill: /implementa
- Commit: written on `024b06e`, in the worktree `.claude/worktrees/token-outputs`; the default branch read at `ef248d1`, which it holds.
- Implements: `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md`, pull request 1 of its Plan, with findings 1 to 7 and 9 to 13 of its review, `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`, "ready with fixes".

## Agreed

- The CSS: `tokens/generated/armorer.css`, a custom property for each of the 30 roles, in the protected form that the user chose in the review, proved in a pinned browser with the unit tests.
- Not here: the JSON, pull request 2, with finding 8.
- Level: full. A published token interface is added, and a run that makes the fixes of a review has at least the level of that review (`.ai-docs/critique.md`).

## Points

| Point | State | Files | Door |
| --- | --- | --- | --- |
| Every choice of theme and context, resolved in one list | done | `internal/dtcg/permutations.go` | two-way |
| The writer of the sheet | done | `internal/css/` | two-way |
| The command and its script, for two files | done | `cmd/generate/`, `scripts/generate`, `Taskfile.yml` | two-way |
| The style sheet, byte for byte the one approved in the review: 97 lines, 5.0 kB, 1.1 kB with gzip | done | `tokens/generated/armorer.css` | two-way: 0.x, and no product reads it |
| The browser, pinned with its hash | done | `mise.toml`, `mise.lock` | two-way |
| Findings 1 and 2: the choice of the reader and Brand hold against the CSS of a product | done | `internal/css/sheet.css.tmpl`, `tokens/browser_test.go` | two-way |
| Finding 3: which roles a native field takes | done | `README.md`, `.ai-docs/topics/design.md` | two-way |
| Finding 4: the browser has its own pull request of Renovate | done | `../.github/renovate.json` | two-way |
| Finding 5: the time to prepare a job of CI | the numbers before are written; the one after waits for the first run on `main` with a full cache | `.ai-docs/code/scripts.md` | two-way |
| Finding 6: the renders before and after, at two scales, with their command | done | the folder beside this report | two-way |
| Finding 7: the file says that it is generated | done | `internal/css/sheet.css.tmpl` | two-way |
| Findings 9 and 10: a stopped browser ends, and no name resolves | done | `tokens/browser_test.go` | two-way |
| Findings 11 and 12: the libraries of the system, and the exception to the release age | done | `../CONTRIBUTING.md`, `../monados/claude_docs/topics/ci/renovate.md` | two-way |
| Finding 13: the sentences not to follow | done | `.ai-docs/code/internal/css.md`, `.ai-docs/code/scripts.md` | two-way |
| The docs | done | `README.md`, `CHANGELOG.md`, `CLAUDE.md`, `AGENTS.md`, `.ai-docs/overview.md`, `.ai-docs/sources.md`, `.ai-docs/topics/design.md`, `.ai-docs/code/` | two-way |

989 lines of tests added, 529 of code, scripts and configuration, 106 generated, 40 of documents for people. No decision needs a new ADR: 0038 and 0039 hold them.

Where it differs from the design:

- **246 combinations, not 114:** 123 in each preference of the system. Added by findings 1 and 2: a theme inside Brand, 6, and the line of a product beside each theme, with Brand and without, 6. Added by the mutation trial: a section with the context evidence or product, 54.
- **The name of a context is checked like a path.** It becomes a selector: a quote in it would break the sheet.
- **`ErrFollows` is an error of its own,** apart from an uneven set of views: a context whose colours follow the theme is a right document, which the sheet has no form for.
- **Colours are compared as text,** with the six digits that Chromium writes (finding 13).

The proof of the tests:

- **The writer, the command, the list of the choices and the sheet:** 81 faults, each alone in a scratch copy: a value, a condition, a message, a line of the template or of the sheet. 79 are caught by a test, or refused by the generator. The two left change nothing: which theme gives the scheme of a context whose two themes are equal, and the error of a template that cannot fail.
- **The browser test itself,** its page and its script: 26 faults, 21 caught. The five left weaken the instrument, and no fault of the sheet passes for them today:

| Survivor | Why it stays |
| --- | --- |
| a missing role takes the ink, not a red | the set of the names is held by `TestSheetHoldsTheRolesAlone` too |
| an attribute left empty in place of removed | the sheet reads both alike |
| the line of a product left empty | only a reader of the test sees it; with the line, each `!important` left out is caught |
| no `WaitDelay` | seen only with a browser that stops: tried by hand |
| names resolve again | seen only with a page that calls the network: tried by hand |

- **The browser, by hand:** 40 runs of the final test, 40 green, 8.8 s. No browser: "run task bootstrap". A program that never ends, with a limit of 1 s: the test ends after 2.0 s. A missing library: its name, and exit status 127.
- **The script, by hand:** one digit of the sheet changed gives exit 1, the difference and the task to run; a role moved to a step not yet generated brings both files in line in one run; an alias that leads nowhere exits 65 and leaves both files; an argument more gives 64. The check takes 0.4 s.

## Renders

`source/render.sh` makes them, twice with the same bytes. On the left of each image the signed sheet, on the right the new one; a page of 390 px, at scales 1 and 2.

| Image | Rows | What changes |
| --- | --- | --- |
| `automatic-scale-1.png`, `-2` | no attribute, on a light system; on a dark one | the page draws its ground. In dark, the signed one leaves light text on white |
| `chosen-scale-1.png`, `-2` | light on a dark system; dark on a light one | the native field follows the theme |
| `brand-scale-1.png`, `-2` | Brand on a light system; Brand with light on a dark one | the native field is dark |
| `sections-in-light-scale-1.png`, `-2` | a dark section and a Brand one, in a light page | the native fields are dark |
| `sections-in-dark-scale-1.png`, `-2` | a light section and a Brand one, in a dark page | the field of Brand is dark, that of the light section stays light |
| `misuse-scale-1.png`, `-2` | a light section inside Brand; Brand beside `:root { color-scheme: light dark }` | the first stays Brand, where the signed one turned light; the second holds |

- Looked at, all twelve. Every text reads on its ground, and no colour of a role moves.
- **For the crit:** in dark an empty native field is faint, its placeholder at Lc 21 and its edge at 36. The field from the roles, under it, is the answer that `README.md` gives (finding 3, the user's choice).
- The face is the one of the machine: the type of Armorer has no token yet.

## Mutation trial

A subagent, on its own copy: 33 faults, 6 chosen and 27 more. None in the Go code or in the tokens puts a wrong colour on a page with every test green. "Literal" is the whole sheet written in `css_test.go`: an edit of the template rewrites it too, so the trial also ran without it. Each survivor was run again here, before and after the new tests.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | the script derives the sheet before the neutral tokens it reads; or leaves the sheet out | survived | caught, `TestScriptWritesEveryGeneratedFileInOrder` |
| M2 | the check of the script never fails; or its two modes are swapped | survived | the same: a stale file is seen without the script, by `TestGeneratedFilesAreInLine` |
| M3 | the contexts are written in the order of a map | caught by chance: green in 3 runs of 30, and in 5 of 40 here | caught, 40 of 40: `TestWriteDoesNotDependOnTheOrderOfTheViews` writes 32 times |
| M4 | the ink of a section is `!important`, so a product cannot set its own | only the literal | caught, `TestBrowserGivesTheSignedColorsInEveryCombination` |
| M5 | a section with the context evidence or product draws no ground | only the literal | caught, the same test |
| M6 | Brand writes 2 values in place of 29 | caught, by the browser and the literal | the same |

Of the 27, two more are held by the literal alone, as meant: `only` left out, and `background` in place of `background-color`, which draws the same.

Its four remarks:

- **a.** `README.md` did not say what ADR 0038 asks of it. True of the copy, made before the documents were written; it says all four now.
- **b.** Four docs were behind the code. The same.
- **c.** The generated files are listed by hand in three places, and one more in the folder is checked by nothing. The new test of M1 holds the list of the script against the folder.
- **d.** A variable of a product set on `:root` from `color.surface.page` gives, in a Brand section, the dark page and not Void Black. Tried here: true, and for `color.mark.ring` too. `README.md` and `.ai-docs/code/internal/css.md` say where to set it. The text stays readable.

## Surface

- **The browser, on a developer's machine and in CI.** Need: only a browser says which colour a page computes. Threat: a program of 282 MB from outside the repository runs there. Its address and its SHA-256 are pinned; it opens one page of ours, with a new profile, for a minute at most, and no name resolves.
- **`--no-sandbox`.** Need: without it the browser does not start on Ubuntu, which blocks its own sandbox for a program with no profile. Threat: a hostile page would run with the rights of the user. It opens no page but ours.
- **Renovate reads `googlechromelabs.github.io`,** a list that Google publishes. Threat: a wrong version. The update is a pull request with the tests, and the hash enters the lock there.
- **`cmd/generate`** reads the folder of the tokens and prints, as before. No dependency of Go, port, secret or permission is added.

## Rollout

- It takes effect at the merge, in the checks. Nothing is deployed, no product reads the sheet, and nothing old and new coexist.
- On each machine after the merge: `task bootstrap`. Without it mise installs the browser by itself at the first command run in `armorer/`.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success"; then the time to prepare its jobs goes in `.ai-docs/code/scripts.md`.
- At the next stable Chrome: a pull request from `renovate/test-browser`, alone.
- Signal to go back: the gate of CI red on `main` for the browser or for these files.

## Checks

- The fast checks, on the final work: exit 0. Two runs before it failed on form alone: the braces of `source/render.sh`, and a long line of `page.js`. Both are fixed, and the twelve images are still the same bytes.
- The unit tests, `task test:unit`: exit 0, six packages.
- The title `feat(armorer): write the style sheet of the colour roles`: accepted by `task lint:title`.
- The lock: `scripts/lock --check` passes with mise 2026.12.11 and with the 2026.12.10 of CI.
- The rules of Renovate: `renovate-config-validator --strict` 44.257.9 accepts them, and a dry run on a scratch repository gives the branch `renovate/test-browser`, from 158.0.7000.10 to 159.0.8154.112.
- Only CI shows: the browser on the runner, with the libraries of its image; the time to prepare a job with the browser in the cache; the root `task test:unit`, with every module in it; and the relock in `renovate/test-browser`.

## Verified

- The generated sheet against the one approved in the review: the same bytes.
- The switches of the browser, in `chromium/src` at the tag 159.0.8154.112, and its version, still the Stable one today.
- The brand in Figma, read today: the five colour cards are those of `.ai-docs/topics/colour.md`. No colour changes here.
- The work holds the default branch as it is today.

Not verified:

- Any browser but the pinned one. By the design, `light-dark()` is in every engine, widely available since 2026-11-13 (web-features `45d176f`); no other engine was run.
- A real product: none exists.

## Way back

- Revert the commit. Nothing reads the sheet; the browser leaves with `mise.toml`, and `mise prune` frees its 282 MB.

## Independent critique

- Level: full, because a published token interface is added, and it makes the fixes of a review at the full level.
- Critic: none in this run; at the full level the critics are those of `/revisiona`, which read the design. This run makes the fixes of a review "ready with fixes", so no second review follows.
- Trials: one mutation trial, 33 faults. Of its five holes, 4 accepted and now caught, 1 rejected; 4 remarks, 4 accepted. Cost: 167,230 tokens, 12.3 minutes, on a machine busy with other work.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-23-implementation-css-and-json-outputs/critique.md`.

### Verdicts

The reply gives no gravity; the one here is the author's.

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, important, fixed | run again: survived, then caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": which test fails when the change is reverted. The class came back (M3 of the implementation of the token source, increment 2); the next rung, a test, is here |
| M2 | Rejected, minor | the same fault with a stale sheet: `TestGeneratedFilesAreInLine` fails, before and after. The job Test sees what the script would hide | — |
| M3 | Accepted, minor, fixed | 5 green runs of 40, then none | `work:` one pass over a map proves no order |
| M4 | Accepted, minor, fixed | without the literal: survived, then caught | `held:` the same file: a test sees only the conditions its fixture meets |
| M5 | Accepted, minor, fixed | the same | `held:` the same line |
| M6 | Caught | its reply | — |
| a, b | Accepted, already done | `README.md` and the docs, read | `work:` the copy was older than the documents |
| c | Accepted, minor, fixed | a file more in the folder: green, then red | `work:` |
| d | Accepted, minor, written | a page in the pinned browser: `oklch(0.19 0.0118 277.88)` on Void Black | `work:` |

### To decide

- None. Every choice was made in the design and in its review.

### Rebuttal

- None: nothing of gravity blocking or important was rejected.

## Sources

All read on 2026-12-23.

- The design, its review, ADRs 0018, 0024, 0025, 0038 and 0039, at `024b06e`.
- CSS Color 5, Working Draft of 2026-12-18; CSS Color Adjust 1, of 2025-12-16; CSS Cascade 5, of 2022-01-13; SPDX 2.3, Annex H.
- Chromium at the tag 159.0.8154.112: `headless_command_switches.cc`, `settings.json5`, `network_switches.cc`, `preferred_color_scheme.mojom`. Chrome for Testing: `last-known-good-versions.json`.
- mise 2026.12.10 and 2026.12.11, its `http` backend; Renovate 44.257.9, its custom datasource and its validator.
- The Figma file *Personal Brand → Main*, Color Specification.
- Go 1.27.5, golangci-lint, Biome, ShellCheck, shfmt, mise, Task and the other pinned tools of the repository, run in the worktree and in scratch copies.
