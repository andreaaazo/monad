<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the open fonts, increment 1, 2026-12-23

- Skill: /implementa
- Commit: written on `111088a`, in the worktree `.claude/worktrees/open-fonts`; the default branch read at `ef248d1`.
- Implements: `.ai-docs/reports/designs/2026-12-23-open-fonts.md`, by the order that finding 6 of its review sets, `.ai-docs/reports/reviews/2026-12-23-design-open-fonts.md`, "ready with fixes": the first pull request, `test(armorer): refuse every font in the repository`, with findings 1, 3, 9, 12 and 13.

## Agreed

- The guard, which is the test that refuses a font anywhere in the repository; the tests that hold it; its doc, and the row of the Map. No font enters.
- Not here: the 24 fonts, their list, their licences and the door, which are the second pull request, with findings 2, 4, 10 and 11.
- Level: full. A run that makes the fixes of a review has at least the level of that review (`.ai-docs/critique.md`). Alone, this is a two-way door that reaches the pipeline: normal, as finding 6 says.

## Points

| Point | State | Files | Door |
| --- | --- | --- | --- |
| The guard: every font in the whole repository, by its content | done | `fonts/fonts_test.go` | two-way |
| Finding 1: Git starts with a closed environment | done | `runGit`, `TestGitSeesNothingOfTheMachine` | two-way |
| Finding 3: a font written as base64 text | done | `holdsFont`, `TestFontsAreKnownByTheirContent` | two-way |
| Finding 9: a plain text is not a font | done, for every format | `isFont`, the same test | two-way |
| Finding 12: use the task, not `go test` by hand | done | `.ai-docs/code/fonts.md` | two-way |
| Finding 13: why the guard lives here | done | `.ai-docs/code/fonts.md` | two-way |
| Finding 13: the message names the list | with the list, in the second pull request | none | none |
| The docs | done | `.ai-docs/code/fonts.md`, `.ai-docs/overview.md`, `.ai-docs/topics/design.md`, ADR 0033, `CLAUDE.md`, `AGENTS.md` | two-way |

236 lines of tests added, and no other code. No decision needs a new ADR: 0028 and 0033 hold them. ADR 0033 now names the test as the proof of its first risk.

Where it differs from the design and its review:

- **No list yet, and no rule on the folders of the families.** Neither has a use before the fonts (principle 10), and a message that names a list which does not exist would mislead. So the second pull request changes a little more than the one argument that finding 6 counted: the argument, the rule on the folders and the message.
- **Git gives the root of the repository.** The prototype wrote `../../`: with the folder moved one level down, it would have read Armorer alone, and stayed green.
- **`PATH` is not passed to Git.** The review listed it; the commands used here work without it.
- **The zero byte is asked of every format,** not of Embedded OpenType alone: a text that starts with `OTTO` was refused too.
- **A file that the disk cannot give is read from the index,** whatever the reason: also when its folder became a file.
- **A base64 text may begin right after a written `\n` or a character in percent form.**
- **It needs sixteen characters, not eight.** The review asked for three after the start. With three the guard refused the reply of the mutation trial, kept beside this report, which quotes nine characters of a font. Sixteen are the twelve bytes of the shortest header.

The proof of the tests:

- **In a copy merged with the default branch,** each of these turned the guard red, and nothing else did: a WOFF2 named `.bin` in `monados/`; one among the files of the type language; one staged and taken off the disk; a TTF inside a JSON file; a TTF with brackets in its name, in a new folder; one after a written `\n`, and one after `%2C`. With no font it is green on the 1,904 files.
- **On the 888 free font files of the machine,** among them the 24 to publish: the guard knows each one, as it is and as base64 text.
- **Finding 1, in a hook.** A commit of one file in a linked worktree, with the test in its `pre-commit`, holds one file, and the index keeps the others. In the review, the same commit deleted 1,908 files.
- **Each value and condition was changed alone,** or replaced by a near one: 76 changes, 63 caught. The 13 that no test sees:

| Survivor | Why it stays |
| --- | --- |
| seven that make the guard wider, such as `AAEA` for `AAEAA`, or any escape for `\n` | they refuse more, and a refusal is seen at once |
| the search of the plain bytes before the expression | it only saves time: 2 s against 0.1 |
| each of the two variables of the closed environment, alone | with no `HOME` Git finds no settings of the user; those of the system need the administrator |
| the stop when Git fails, and when a read fails | a test cannot see its own stop |
| the message of the guard | seen by eye in each trial above |

## Mutation trial

A subagent, on its own copy. Each fault was run again here, before and after the new cases.

| # | Fault | First result | Now |
| --- | --- | --- | --- |
| M1 | a base64 text begins only after a blank or a comma | survived | caught, `TestFontsAreKnownByTheirContent` |
| M2 | the characters after the start may not be digits | survived | caught, the same |
| M3 | only the first 512 bytes of a file are read | survived | caught, `TestEachFontIsFound` |
| M4 | Git lists a new folder and not its files | survived | caught, the same |
| M5 | an equals sign counts as base64 | survived | caught, `TestFontsAreKnownByTheirContent` |
| M6 | a zero byte in the first place does not count | survived | caught, the same |

Its three remarks, each run again and fixed:

- **R1.** A font right after a written `\n`, or after `%2C`, passed.
- **R2.** A text that starts with `OTTO` was refused.
- **R3.** With a folder replaced by a file, the guard stopped with a message that did not help.

## Surface

- The test starts `git`, on the machine of a developer and in the job Test. Need: only Git knows which files a push would publish. It asks for the root, lists, and reads the index; it writes only in the temporary folders of the test. No port, secret, permission or dependency.

## Rollout

- It takes effect at the merge, in the unit tests. Nothing is deployed.
- From then on a font added anywhere, `monados/` included, fails `task test:unit`, on the machine and in CI, until the list allows it.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: the guard red on `main` for a file that is no font.

## Checks

- The fast checks, on the final work: exit 0.
- The unit tests, `task test:unit`: exit 0, five packages; `fonts` takes 0.1 to 0.2 s. Once, with the machine loaded by other work, it took 12.8 s.
- The title `test(armorer): refuse every font in the repository`: accepted by `task lint:title`.
- Only CI shows: the guard in the job Test, on a fresh checkout.

## Verified

- The guard on the default branch of today, merged in a copy.
- A linked worktree, and one of a bare repository.
- `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_NOSYSTEM`, in the documentation of Git 2.53.0, `Documentation/git.adoc`.
- The files of DIN Next W1G and Tiempos were not opened: the trials used free fonts.

Not verified:

- The settings of the system in `/etc/gitconfig`: trying them needs the administrator.
- **The merge of the documents:** `.ai-docs/topics/design.md` conflicts with the default branch, which changed the lines beside those of the fonts. `/consegna` merges it.

## Way back

- Revert the commit. Nothing depends on the guard, but from then on nothing refuses a font.

## Independent critique

- Level: full, because it makes the fixes of a review at the full level.
- Critic: none in this run; at the full level the critics are those of `/revisiona`, which read the design. This run makes the fixes of a review "ready with fixes", so no second review follows.
- Trials: one mutation trial, 6 faults: 6 survived, all accepted and now caught; 3 remarks, 3 accepted. Cost: 88,258 tokens, 4.1 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-23-implementation-open-fonts/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, fixed | run again: survived, then caught | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a value just past its edge. The class came back: the proposal below |
| M2 | Accepted, fixed | the same | `held:` the same file: a test sees only the conditions its fixture meets. The same proposal |
| M3 | Accepted, fixed | the same | as M2 |
| M4 | Accepted, fixed | the same | as M2 |
| M5 | Accepted, fixed | the same | as M1 |
| M6 | Accepted, fixed | the same | as M1 |
| R1 | Accepted, fixed | rerun with a real font: passed, then refused | `work:` |
| R2 | Accepted, fixed | rerun: refused, then passed | `work:` |
| R3 | Accepted, fixed | rerun: stopped, then green | `work:` |

### To decide

| # | Question | Answer of the user, 2026-12-23 |
| --- | --- | --- |
| 1 | Add to "Write and prove" of `/implementa`, after "change or delete alone each value": "Replace each with a near one too, narrower and wider, and give each check one input of the size, place and kind it meets in real use."? It would have found M1 to M6 before the trial. | "Aggiungila". Written in `.claude/skills/implementa/SKILL.md`, and applied here: 17 near values, one more case. No case in `.ai-docs/evals/`: they test the two reviews |

### Rebuttal

- None: nothing was rejected.

## Sources

All read on 2026-12-23.

- The design, its review, ADRs 0017, 0028 and 0033, at `111088a`.
- Go 1.27.5, `net/http/internal/sniff.go`: the signatures of the fonts.
- Git 2.53.0: `Documentation/git.adoc` and `config.c`.
- `../.github/workflows/ci.yml`: the job Test, with no filter by path.
- golangci-lint, mise, Task and the other pinned tools of the repository, run in the worktree and in scratch copies.
