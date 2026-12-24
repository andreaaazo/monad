<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the open fonts, 2026-12-24

- Skill: /implementa
- Commit: `55e70e7` and `301da91`, on `cfaadf7`, in the worktree `.claude/worktrees/open-font-files`; the default branch read at `a06f41c`.
- Implements: findings 1, 2, 3, 4, 5, 6 and 8 of `.ai-docs/reports/reviews/2026-12-23-open-fonts.md`, "ready with fixes". It makes every fix of that review but 7, which is for `/consegna`.

## Agreed

- The seven findings, as one run. No font, list, licence text or token changes.
- Level: full, that of the review whose fixes these are.

## Points

The *door* is the commands of `.ai-docs/code/fonts.md` that check the fonts and push them. Every change here is a two-way door; the push of the fonts stays the one-way one.

| Finding | State | Files | Proof |
| --- | --- | --- | --- |
| 1, the door checks the disk | done | `.ai-docs/code/fonts.md`, "The door" | 24 cases in Bash and zsh, below |
| 2, a reserved name passes | done | `fonts/fonts_test.go`, `isLicensed` | three new rows, each red before the fix: the name on its own line, after it, and before the address |
| 3, a path with `..` | done | `fonts/fonts.schema.json` | four new rows, each red before the fix; one more row keeps a dot inside a name allowed |
| 4, a second push | done | "The door" | a first push and a fix after it go out; a fix that brings a font stops |
| 5, a door with no message | done | "The door" | each condition says why it stops |
| 6, false holders in REUSE | done | `fonts/fonts_test.go`, two directives | `reuse lint --json` gives one holder, and is green |
| 8, the weights of Barlow | done | `.ai-docs/code/fonts.md`, "Open points" | read in the files by the review |

Where it differs from the review:

- **The door asks for a clean tree too.** The review had dropped `git status`, and said that CI would see a file left out. False: with `fonts_test.go` left out, the fonts go out with no guard, and CI is green. The condition is back, and now stops when `git status` itself fails.
- **It fetches with `--prune`.** The new count takes every branch that Git remembers from GitHub. A branch deleted there stayed remembered, and its bad commit counted as sent.
- **The trust of mise stays in the copy,** by `MISE_STATE_DIR`. Without it each run left two entries in the home of the user.
- **The test of the licence is stricter.** The holder ends with "Authors" and the address, and the sentence of the licence comes right after: nothing can stand between.
- **The pattern of a path is shorter.** The last part may start with a dot: it ends in `.ttf` or `.woff2`, so it is never `..`.

No new ADR: 0028 and 0033 hold the decisions.

## Mutation trial

By the author, each change alone:

| What | Changes | Result |
| --- | --- | --- |
| the pattern of a path | 21 | all red |
| the expression of the licence and its block, on the final form | 11 | 10 red. One survives, harmless: more than one empty line before the sentence |
| the same, only on the first form | 7 more | 6 red. One survives, harmless: any character for the dots of "1.1" |
| the commands of the door | 9 | 8 let out a case that the door stops, or leave trust behind. One, the `cd` into the copy, still stops: mise trusts only the copy |

The cases of the door, with the three blocks taken from the doc, a remote on the disk, and stand-ins for the network and for `task verify`:

| Case | Result |
| --- | --- |
| the right commit; a first push, then a fix after it | go out |
| another font under a listed name: plain, with `git status` failing, with `assume-unchanged` | stop |
| a font missing from the commit, hidden by `info/exclude` or by `showUntrackedFiles=no` | stop |
| a font in `../monados/`, hidden; a font added by one commit and removed by the next; a fix that brings a font | stop |
| a 25th font, listed; another commit in the list, hidden | stop |
| a reserved name before the address | stops |
| the tests left out of the commit, also with `showUntrackedFiles=no`; a new file; nothing committed; nothing new | stop |
| a bad commit of a branch deleted on the remote | stops |
| `task verify` red, no remote, no temporary folder, started in `armorer/` | stop |

By a subagent, six faults and three remarks: "Independent critique", below.

## Surface

None: nothing listens, runs or is installed. The door makes a temporary copy of the repository, 165 MB, and deletes it.

## Rollout

- Nothing reads the fonts yet, so no user sees a change. They are public from the push.
- `/consegna` gives the three blocks to the user. After the merge: `task --dir armorer test:unit`, from the root, is green.
- Signal to go back: a red unit test on the default branch, or a holder who objects.

## Checks

- On `301da91`: fast checks green from the root; unit tests green, 6 packages; `reuse lint` green; the strict lint of Go, 0 issues.
- `check_commit` on the real commit, with the real origins: 6 packages and 32 lines `ok`, exit 0, in Bash and in zsh.
- ShellCheck with the rules of the repository, on the three blocks: one note, SC2312, on the count. When that command fails its answer is empty, which is not 1, so the door stops.
- Only CI can show: the checks of a pull request on the merged tree.

## Verified

- REUSE 6.3.0 ignores what stands between its two directives, in `reuse/extract.py`, `filter_ignore_block`; a reason on their line does no harm.
- Git 2.53.0: `rev-list --remotes=<pattern>` and `fetch --prune`, in their manual.
- mise 2026.12.11: `MISE_STATE_DIR` in `docs/directories.md`, `trusted_config_paths` in `settings.toml`.
- The four licence texts have the holder, an empty line, then the sentence.

Not verified:

- The door as a whole, with the real `task verify` and the real push: for `/consegna`.
- The conflict with the default branch in `.ai-docs/topics/design.md`, finding 7: for `/consegna`.

## Way back

- These fixes: a revert, with nothing lost.
- The fonts, once pushed: a revert takes them out of the default branch, never out of its history.

## Independent critique

- Level: full, because this is the change of a one-way door, and the fixes of a review keep its level.
- Critic: none in this run; the two of the review read the change, and these are its fixes.
- Trials: one mutation trial, 6 faults: 1 caught, 5 survived; 3 remarks. All accepted: 5 fixed in the change, 3 are faults of the commands that the cases above catch. Cost: 152,272 tokens, 8.9 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-24-implementation-open-fonts/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted: a fault in the commands, which no test of the repository holds | run again: the door as written refuses the 25th font; without the count of lines it goes out | "To decide" |
| M2 | Accepted, as M1 | run again: refused; without the `cd`, mise now stops it, since the trust is in the copy | as M1 |
| M3 | Accepted, as M1 | run again: refused; without the count, both commits go out | as M1 |
| M4 | Accepted, fixed | run again: pushed with no test; then "not in the commit", exit 1 | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a check that is removed keeps what it proved, or says where else it is proved. The review said CI, and had not tried it |
| M5 | Caught | the font and its hash changed together: `WRONG`, exit 1 | none |
| M6 | Accepted, fixed | run again: pushed; then the test of the licences is red | `held:` `.claude/skills/implementa/SKILL.md`: an input of the place it meets in real use. The next rung is a test: the new row |
| R1 | Accepted, fixed | run again: both commits pushed; then refused | `held:` as M6, for the commands. The next rung is "To decide" |
| R2 | Accepted, fixed | run again: 18 entries left; then none | `work:` |
| R3 | Accepted, fixed | run again: "squash them first" with nothing committed; then the files left out | `work:` |

Two more edits of its reply were taken: the identifier cut short now fails a row, "a like license". The guard that reports with no failure stays with no test of its own; the case of a font in `../monados/` stops on it.

The entries that the trials of this work had left in the state of mise were removed, those of deleted trial folders alone.

### To decide

| # | Question | Answer of the user, 2026-12-24 |
| --- | --- | --- |
| 1 | The commands of the door have no test in the repository, and three rounds found faults in them. Do they become a script with its task and its tests? | "Sì, in un lavoro a parte". Not in this change: an open point of `.ai-docs/code/fonts.md`, before the next change of a font |

### Rebuttal

None: nothing was rejected.

## Sources

Read on 2026-12-23 and 2026-12-24.

- The review and its findings, at `cfaadf7`; the design; ADRs 0028 and 0033; the principles and the checklist.
- REUSE 6.3.0, `reuse/extract.py`; the manual of Git 2.53.0; `jdx/mise` at `v2026.12.11`.
- The 28 files and the four tags at their origin, by the door itself.
