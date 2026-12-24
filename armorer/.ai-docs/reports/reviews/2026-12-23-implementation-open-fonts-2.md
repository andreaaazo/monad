<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the open fonts, increment 2, 2026-12-23

- Skill: /implementa
- Commit: written on `09bae16`, in the worktree `.claude/worktrees/open-font-files`; the default branch read at `d3f0c68`.
- Implements: `.ai-docs/reports/designs/2026-12-23-open-fonts.md`, by the order that finding 6 of its review sets, `.ai-docs/reports/reviews/2026-12-23-design-open-fonts.md`, "ready with fixes": the second pull request, `feat(armorer): add the four open font families`, with findings 2, 4, 10 and 11, and the part of 13 that waited for the list.

## Agreed

- The 24 fonts and 4 licence texts that the user approved on 2026-12-23, their list and its schema, their licences, the tests of all of them, and the door as commands.
- Not here: weights, sizes, `@font-face`, tokens and renders. The guard shipped before, in `d7e41ac`.
- Level: full, by the rule "a one-way door".

## Points

| Point | State | Files | Door |
| --- | --- | --- | --- |
| The 28 files, 2,907,221 bytes | done | `fonts/barlow/`, `fonts/inter/`, `fonts/jetbrains-mono/`, `fonts/literata/` | **one-way, at the push** |
| The list and its schema | done | `fonts/fonts.json`, `fonts/fonts.schema.json`, each with its `.license` | two-way |
| The licences | done | four blocks of `../REUSE.toml`, `../LICENSES/OFL-1.1-no-RFN.txt` | two-way |
| Each file is the one recorded, and no other font or stray file stands | done | `fonts/fonts_test.go` | two-way |
| Finding 2: the door is a gate, joined to the push | done | `.ai-docs/code/fonts.md`, "The door" | two-way |
| Finding 4: the command after the merge runs | done | "Rollout", below | two-way |
| Finding 10: an annotated tag is read as its commit | done | the first block of the door | two-way |
| Finding 11: two files of one name do not hide one another | done | `placeDigests`, `findChanged` | two-way |
| Finding 13: the message names `armorer/fonts/fonts.json` | done | `fonts/fonts_test.go` | two-way |
| The docs | done | `.ai-docs/code/fonts.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`, `README.md`, `CLAUDE.md`, `AGENTS.md` | two-way |

No new ADR: 0028 and 0033 hold the decisions.

Where it differs from the design and its review:

- **A test reads the licences too.** The design left the holder and the identifier in `../REUSE.toml` to the review, and the origin to the check against it. The trial showed both to be too weak: a fork passed as the origin. Now the first line of each licence text must name the repository of the list, and the block must repeat its holder.
- **A link does not count as a file,** though its bytes are right.
- **A failed download stops the check against the origin.** The block of the review took the SHA-256 of nothing for an answer.
- **The push looks at `armorer/fonts` twice,** the second time without the ignore file of the machine.
- **Git gives the place of the folder,** as it already gave the root: the design wrote `armorer/fonts/` in the code.
- **The size of the image of monados is no longer a risk.** The design counted the bytes left under the limit of a release file. Since ADR 0066 of monados, of the same day, a release holds no file.

The proof of the tests:

- **Each step was red before it was green:** no list; the list and no files; the files and no block in `../REUSE.toml`; the blocks and no licence text.
- **In a copy of the whole repository,** nine wrong files at once, each named: Barlow 1.422 under the name of 1.408; a listed font missing; a font in `monados/` named `.bin`; one in the folder of a family; one beside the list; one in a fifth family; a note in a family; one as text in a JSON file; one staged and taken off the disk.
- **The check against the origin,** copied from the doc, in Bash and in zsh: 32 `ok` and exit 0 on the real list. It exits 1 on another digest, commit, tag, path or repository; a line less; one more; a broken list; none; and no network. Literata 3.102, whose tag is annotated, is read right.
- **The push,** against a copy of the forge on the disk, with the two slow steps replaced by a stand-in: nothing goes out after a red check, a red verify, a new file, a file staged with other bytes, a second commit, or a font hidden by the ignore of the machine. With all right it pushes.
- **327 changes were made alone,** 218 to the schema, the list and the files, and 109 to the code: 309 fail a test. The 18 that do not:

| Survivor | Why it stays |
| --- | --- |
| seven that make the guard wider | they refuse more, and a refusal is seen at once |
| the search of the plain bytes; the two variables of Git, each alone; the stop when Git or a read fails; the message | as in the report of the first increment |
| two refusals of a missing file, each alone | the other still holds |
| the check that an edit of a test changes something | it guards the tests, not the fonts |
| the line `$schema` of the schema | only editors read it |
| a licence text of another kind than `.txt` | its first line is still read |

## Mutation trial

A subagent, on its own copy. Each fault was run again here, before and after the fix.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | an empty file, with the SHA-256 of nothing and a path that does not exist | survived, 32 `ok` | `WRONG`, exit 1 |
| M2 | another text of the project in place of the licence | survived | red, `TestEachFamilyHasItsLicense` |
| M3 | a fork as the origin | survived, 32 `ok` | red, the same |
| M4 | a block of `../REUSE.toml` one folder too wide | survived | red, the same |
| M5 | a link in place of the file | survived before the push | red, `TestEachFileIsTheOneRecorded` |
| M6 | another font under a listed name, with its hash | caught by the check against the origin alone | the same: the reason why it is joined to the push |

Its three remarks:

- **R1.** A placeholder stood in the doc: a draft of this run, already replaced when the reply came.
- **R2.** A font that the ignore file of the machine hides is missing from the commit, while the tree looks clean. Fixed in the push, and tried.
- **R3.** The doc did not say that the guard misses fonts drawn in SVG and bitmap fonts. It says so now.

## Surface

- **Four origins are trusted, once.** The files came from four repositories on GitHub. Need: the fonts. Threat: a file changed at the origin or on the way. Answer: the commit of a tag and a SHA-256, held by the tests; nothing is downloaded again but by the check.
- Nothing listens, runs with a privilege or holds a secret. Nothing reads the fonts yet.

## Rollout

- **The door opens at the push,** not at the merge. The two blocks of "The door" of `.ai-docs/code/fonts.md` run on the one commit that goes out; before them `/revisiona` reads the change, as the plan of the door asks.
- **After the merge,** on a fresh clone: `task --dir armorer test:unit` prints `ok` for each package, and the first block prints 32 lines `ok`. Both only read.
- **What it costs:** 2.9 MB more in each checkout, and in the next image of monados, unused.
- **Signal to go back:** a `WRONG`, or a holder who objects.

## Checks

- The fast checks and the unit tests: exit 0 on the final work; `fonts` takes 0.1 s.
- `reuse lint`: compliant, all files.
- The title `feat(armorer): add the four open font families`: accepted by `task lint:title`.
- Only CI shows: the same tests on a fresh checkout, in the job Test.

## Verified

- The four tags still name the four commits, and no family has a newer release that the design did not weigh.
- The 28 files were downloaded today, into an empty folder, from the list the user approved: each has its bytes and its SHA-256.
- SPDX 3.29.0 is still the latest, and its licence text has the hash of the design.
- No file of DIN Next W1G or Tiempos was opened: the trials used free fonts.

Not verified:

- The push with the real `task verify` and the real forge: `/consegna` runs it.
- The rendering on Windows, on macOS and on paper, as in the design.

## Way back

- Before the push: drop the commit.
- After it: revert empties `main`, not the history, the clones and the forks. For a wrong file: delete the branch, remove the file, ask GitHub to purge it. No backup is needed, since nothing is changed or deleted.

## Independent critique

- Level: full, because the push publishes files that cannot be called back.
- Critic: none in this run; at the full level the critics are those of `/revisiona`, which reads this change before the push.
- Trials: one mutation trial, 6 faults: 5 survived, all accepted and now caught; 1 caught; 3 remarks, 3 accepted. Cost: 125,473 tokens, 6.5 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-23-implementation-open-fonts-2/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, fixed | run again: 32 `ok`, then `WRONG` | `bar:` the proposal below. The design, its review with two critics and this run had all let it pass |
| M2 | Accepted, fixed | run again: green, then red | `held:` `.claude/skills/progetta/SKILL.md`: a claim of what a check sees is tried with one case outside it |
| M3 | Accepted, fixed | run again: 32 `ok`, then red | as M2: the design said that this check holds the origin |
| M4 | Accepted, fixed | run again: `reuse lint` green, then a test red | as M2 |
| M5 | Accepted, fixed | run again: green, then red | `held:` `.claude/skills/implementa/SKILL.md`: an input of each kind. The next rung is a test, written here |
| M6 | Caught | the list with another digest: `WRONG`, exit 1 | none |
| R1 | Accepted, fixed before the reply | the doc, read | `work:` |
| R2 | Accepted, fixed | run again: the tree looks clean; then the push stops | `work:` |
| R3 | Accepted, fixed in the doc | the signatures of Go, read | `work:` |

One more, of the author: the first case of a fork in the new test was red for the wrong reason, since it changed the licence text and not the block. The change of each value alone showed it.

### To decide

| # | Question | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| 1 | Add to "Tests" of `.claude/skills/revisiona/checklist.md`: "A check that reads the output of another command fails when that command fails: what a failed download gives has a SHA-256 too."? It would have caught M1. | "Aggiungila". Written. No case in `.ai-docs/evals/`: the folder has none yet, and its first patch is a work of its own |

### Rebuttal

- None: nothing was rejected.

## Sources

All read on 2026-12-23.

- The design, its review, the report of the first increment, ADRs 0017, 0028 and 0033, at `09bae16`; ADR 0066 of monados.
- `jpt/barlow` at `v1.408`, `rsms/inter` at `v4.1`, `JetBrains/JetBrainsMono` at `v2.304`, `googlefonts/literata` at `3.103`: the tags, the releases and the 28 files.
- `spdx/license-list-data` v3.29.0: `OFL-1.1-no-RFN`.
- REUSE 6.3.0, Go 1.27.5, `github.com/google/jsonschema-go` v0.4.4, jq 1.8.2, golangci-lint and Task, as the repository pins them.
