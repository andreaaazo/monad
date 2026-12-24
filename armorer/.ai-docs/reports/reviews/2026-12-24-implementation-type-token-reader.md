<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the reader of the type tokens, 2026-12-24

- Skill: /implementa
- Commit: written on `39235b36` in the worktree `.claude/worktrees/type-token-reader`, then joined with `main` at `d469602c`; read at `d35a7662`.
- Implements: `.ai-docs/reports/designs/2026-12-24-type-token-reader.md`, its one increment.

## Agreed

- `internal/dtcg` reads `dimension`, `fontFamily`, `fontWeight` and `typography`, whose parts may name other tokens, and gives the `$extensions` of a token as the file writes them. A token holds a `Value`, one of five Go types, in place of a colour.
- Level: normal. Every door is two-way, and the change reaches only the pipeline.
- The run was started by the session `manager-sessioni-claude`, to which the user gave the answers of this work. What it decided is marked so.

## Points

Every door is two-way.

| Point | State | Files |
| --- | --- | --- |
| The 43 rows of the official suite, from the purpose of each fixture | done | `internal/dtcg/testdata/dtcg-2025.10.expected.json` |
| The four types, the aliases of the parts, the type rule, `$extensions`, the copies | done | `internal/dtcg/`: `value.go` and `read.go`, new; `resolve.go`, `tokens.go`, `dtcg.go`, `open.go`, `error.go`, `write.go`, `color.go`; the tests, with `read_test.go`, new |
| A path or an end that is no colour is refused | done | `internal/contrast/pairs.go`, `internal/ramp/generate.go`, their tests, `orders_test.go` |
| The style sheet refuses a token that is no colour | done, and not in the design: the sheet entered `main` after it | `internal/css/css.go`, `css_test.go`, `cmd/generate/main_test.go` |
| The tests of the data read `Value` | done | `tokens/`: `tokens_test.go`, `browser_test.go`, `contrast_test.go`, `neutral_test.go`, `sheet_test.go` |
| The docs | done | `.ai-docs/code/internal/`: `dtcg.md`, `contrast.md`, `ramp.md`, `css.md`; `.ai-docs/code/cmd.md`; `.ai-docs/topics/design.md`, `design/type.md`, `design/space.md` |

Each option was read again in the text of the format at its pinned commit, and holds: the two units, the list of names, the weights from 1 to 1000 with 18 words, the five members of a style, `$extensions` to be kept, the two texts on the type of an alias.

Where it differs from the prototype of the design:

- One row of `valueKinds` that no test could hold is gone.
- The lists of fonts of the tests are in an order that no sort gives, and the tests have the cases that the faults below asked for.
- `ErrColor` of the style sheet is new. Before, the compiler stopped at the line that read `token.Color`; a style skipped there would be missing from the file with nobody told.
- The sheet keeps the alias and the colour of each role, and no more of the token: "one ink in print" compares both. One test is new for it, two themes that name one colour by two tokens.

The proof of the tests: each value, condition and message of the code changed alone, in a scratch copy whose tests pass.

| Round | Changes | Seen by a test |
| --- | --- | --- |
| First, on the tests of the prototype and mine | 191 | 173; 11 did not build and were written again; 7 passed, of which 5 were gaps |
| Last, on the code as committed, `main` joined | 205 | 201 |
| Each line of `read.go` that names the place of a fault, by program, after the critique | 17 | 17 |

- The five gaps have their test now: a weight with a fraction, `"400"` as a text, the file of a circle, the tokens given beside a refusal, the path without `$root` in the refusal of the sheet.
- The four not seen in the last round are one control, a space that changes nothing, and three redundant checks. The critic found two more. The five are listed in "Open points" of `.ai-docs/code/internal/dtcg.md`; all stood in the prototype.
- The signed type tokens, laid over the colours of `39235b36` in a scratch copy and resolved in each view: 30 views, 390 styles, 0 differences from a merge made apart in Python, and the bytes of `$extensions` as in the files. Since then the code of the reader changed in one comment.

## Surface

None: no command, dependency, port, secret or permission.

## Rollout

- It takes effect at the merge. No token, no generated file and no published name changes, so the changelog has no line.
- Whoever has code that reads `token.Color` on another branch adapts when it merges: the compiler names each place. Known: `worktree-token-views`, `internal/views/views.go`. It enters after this work, and is designed again for the twelve views (decided by the manager session, delegated by the user).
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Signal to go back: a colour of `tokens/generated/` changes with no change to a token, or a valid file of ours is refused.

## Checks

- The fast checks, on the final work: exit 0. The strict lint: 0 issues.
- The unit tests, `task test:unit`: exit 0, eight packages.
- The title `feat(armorer): read the type tokens and keep their extensions`: accepted by `task lint:title`.
- Only CI shows: the root `task test:unit`, with every module in it.

## Verified

- The official suite: 250 of 250 fixtures end as their row says; 59 of the 147 invalid ones on their own fault, and 11 of the 103 valid ones read. The critic counted them again.
- The colours do not change: the two generated files have the same bytes.
- **What the critic read is what ships.** Two works were to enter `main` first, so it read this one over them: `main` at `39235b36`, #259, and "one ink in print" at `7719bdf1`, joined in a scratch clone (decided by the manager session, delegated by the user). Once #261 was in `main`, as `d469602c`, `main` was joined here and the two diffs compared, `.ai-docs/` apart. Of 30 files 28 are the same; `read_test.go` and the comment of `Value` in `value.go` differ, by the fixes of findings 1, 2 and 6. So no code was given to the critic a second time.

Not verified:

- A number written the same way on a processor that is not amd64.
- Two resolutions of one document at the same time.

Found on the way, and written in `.ai-docs/topics/design/type.md`: the tokens of the type cannot enter alone, since the sheet refuses them and `task generate` stops. The design of the second increment chooses.

## Way back

- Revert the commit: no data and no generated file depends on it. A work that reads `token.Value` by then is reverted first.

## Independent critique

- Level: normal, because every door is two-way and the change reaches only the pipeline.
- Critic: `.claude/agents/critic.md`.
- Count: 8 findings: 7 accepted, 1 rejected, 0 to decide; 0 withdrawn after the rebuttal. Cost: 182,185 tokens, 9 minutes.
- The brief and the reply, word for word: `.ai-docs/reports/reviews/2026-12-24-implementation-type-token-reader/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| 1 | Accepted, fixed | run again: survived; with `TestResolveKeepsTheExtensionsOfAStyle`, red | `held:` `.claude/skills/implementa/SKILL.md`, "Write and prove": "one input of the size, place and kind it meets in real use". Every `$extensions` of the tests stood on a colour |
| 2 | Accepted, fixed | each of the six lines changed alone: green; with seven cases more in `styleCases`, each red | `held:` the same file: "change or delete alone each value". The list of the faults was written by hand: of the six lines it moved the place of one, with another change beside it that a test saw. The class has come back, so the next rung: To decide 1 |
| 3 | Accepted, written in `type.md`, "Open points" | the refusal of a size among the roles is a test of `cmd/generate` | |
| 4 | Accepted, the doc written again | `design-token.md` at the pinned commit, "Type": "MUST be determined as follows", then "Otherwise" | |
| 5 | Accepted, the doc says five | both checks deleted alone: green | |
| 6 | Accepted, the doc and the comment of `Value` written again | a type that embeds `dtcg.Color` compiles as a `Value` in `internal/ramp` | |
| 7 | Accepted, the doc written again | "value of a size no float holds" in `read_test.go` | |
| 8 | Rejected | `.ai-docs/README.md`, "Order": "On the default branch only the status and the `Details:` line of an ADR change." ADR 0097 is on `main` since #258, and its next sentence says that the first increment makes the reader take the types | |

### To decide

| # | Question | Answer |
| --- | --- | --- |
| 1 | Add to "Write and prove" of `/implementa`, after "it meets in real use.": "List the faults by program, from each line of the diff that holds a value, a condition or a message, and change one thing in each: a list by hand leaves out the lines its author does not think of."? It would have caught finding 2: made so, the list found the lines at once. Earlier ones of the class: M5 of `2026-12-23-implementation-open-fonts-2.md`, B2 of `2026-12-23-open-fonts.md`, M6 of `2026-12-24-implementation-open-fonts.md`, M1 of `2026-12-24-implementation-change-mark-role-2.md` | Left out of this work, and kept here as a proposal: the manager session, delegated by the user, brings it to the user, whose yes a change of a skill needs. On a yes it enters with another work |

### Rebuttal

- None: the one finding rejected is minor.

## Sources

All read on 2026-12-24.

- The design and its prototype, `source/reader.diff`; ADRs 0022, 0023, 0024, 0035, 0038, 0053, 0097, 0101, 0102.
- Design Tokens Community Group, format 2025.10: `types.md`, `composite-types.md`, `aliases.md`, `design-token.md`, `groups.md` of `design-tokens/community-group` at `882ebd6716abef9a46d8ef5fb12e82009d6cee2e`. The official suite, as vendored in `internal/dtcg/testdata`.
- The signed type tokens: `.ai-docs/reports/systems/2026-12-24-type-foundations.md` and its folder.
- The works that enter before this one: "the line that marks a change", #259, and "one ink in print", #261, read first as `worktree-one-ink-in-print` at `7719bdf1`.
- Go 1.27.5, golangci-lint 2.16.0, mise and Task, the pinned tools of the repository.
