<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the fixes of the Go settings, 2026-12-22

- Skill: /implementa
- Commit: read at `ac0086c`, in the worktree `.claude/worktrees/go-settings`; the branch left the default branch at `33bae0d`.
- Implements: `.ai-docs/reports/reviews/2026-12-22-changes-2.md`, "ready with fixes", findings 1, 2, 3, 4, 5, 6 and 8. Finding 7 was fixed by the review.

## Agreed

- Findings 1 and 2, as the user decided (ADR 0027): eleven settings shut out, and `activate_aggressive = true` with a check. Findings 3 to 6: two messages, one line of noise, two facts of the docs. Finding 8: this report states three claims again.
- Level: full. A run that makes the fixes of a review has at least the level of that review (`.ai-docs/critique.md`).

## Points

Every point is a two-way door. "The lint" is `../tools/checks/scripts/go/lint`.

| Finding | State | Files |
| --- | --- | --- |
| 1. Three more settings | done | `../monados/mise.toml`, `../tools/monad-yamlfmt/mise.toml`, the lint and its help |
| 2. The `go` of the `PATH` | done, and made stricter by the trial | the same |
| 3. The message of `fmt` | done | `../tools/checks/scripts/go/fmt` |
| 4. The value that arrived | done | the lint |
| 5. The line with a wrong number | done | the lint |
| 6. The lost facts | done | `../monados/claude_docs/topics/ci/checks.md`, "Go" |
| 8. The three claims | done, below | this report |

Where it differs from the review:

- **The lint also leaves out the mise of the machine.** It sets `MISE_IGNORED_CONFIG_PATHS`, as `lock` and `bootstrap` do, and drops `MISE_ACTIVATE_AGGRESSIVE`. Without this, the line deleted passed the check wherever a developer had it in their own configuration, and `MISE_ACTIVATE_AGGRESSIVE=0` failed a file that was right. Found by the trial, M5 and M6.
- **The wrong value is now `from-the-machine`,** since the message shows it. The old one, "seeded", told the reader nothing.
- **The open point of the `PATH` is replaced, not only deleted:** the `_.path` of mise still gives another `go`, in the cases of "Verified".
- `sources.md` says where to read the variables of golangci-lint.

Finding 8, the claims of `.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism-2.md` stated again:

- It verified mise 2026.12.11 only. CI installs 2026.12.7: the seeds pass on both.
- It said that the change took away the `go` of the machine. In a shell where mise is active it did not; this change does it for the lint.
- It said that a folder ahead in the `PATH` gave its `go` "to every `mise exec`". It gave it only to a program that looks for `go` by itself, as golangci-lint does.

The proof, on scratch copies:

| Case | Without its fix | Now |
| --- | --- | --- |
| the check, before the lines were written | — | 78 on both modules, naming the three, then `activate_aggressive` |
| each of the eleven deleted, or with a value just past the right one | the patch setting: 0 | 78, with the line to write and the value that arrived |
| an unused function, with a hostile value of every setting in the shell | 0, "0 issues." | 1, `unusedHelper` |
| the same function, with another `go` first in the `PATH` of an active shell | 0, "0 issues." | 1, `unusedHelper` |
| `activate_aggressive` deleted or false | 0 | 78 |
| the same, with the line in the global file of mise or in the shell | 0 | 78 |
| `check` without `GOTOOLCHAIN` | names a file that does not exist | names the mise files that apply |
| mise fails | two messages | 69, one message |
| monad-yamlfmt built with `GOAMD64=v3` and `GOFIPS140=latest` | another digest, in the review | the digest of a clean shell, `e17066b8` |

"Without its fix" is each fix taken out alone, with the rest in place. The seeds: 42 of 42 for the installer, 43 of 43 for monad-yamlfmt.

## Mutation trial

A subagent, on its own copy, with the seeds as they were then, 33 cases for each module. All six faults survived; each was run again here.

| # | Fault | Verdict | Now |
| --- | --- | --- | --- |
| M1 | `fmt` runs golangci-lint out of `mise exec` | accepted: a seed was missing | caught, "check in a hostile shell" |
| M2 | the two checks run after the lint | accepted: a seed was missing | caught, a driver of the machine is run |
| M3 | the status of `go mod tidy` inverted | accepted: a seed was missing | caught, "go.mod not tidy" |
| M4 | `fmt` refuses `auto` alone | accepted: a seed was missing | caught, "fmt with another toolchain" |
| M5 | `activate_aggressive` deleted, and set by the machine | accepted: fixed in the lint | 78 |
| M6 | another `go` from a `_.path` of mise | accepted: fixed in the lint for the global file; an open point for `mise.local.toml` | 1 with the global file; 0 with the local one |

- The logic that M1 to M4 break is older than this change, and was right. No job runs the seeds, so each of the four would still pass CI.

## Surface

- None: no permission, port, secret or dependency is added.

## Rollout

- It takes effect at the merge to the default branch. Nothing is deployed.
- Inside `../monados/` and `../tools/monad-yamlfmt/`, the shell of a developer with mise active puts the tools of mise before any folder added later.
- The key of the tools' cache in CI holds each `mise.toml`, so the first run after the merge fills it again, once.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success".
- Roll back when a Go task is red on the default branch with "must set, under" and the lines are there.

## Checks

- The fast checks, with the root `task check`: exit 0, 46 s. The root `task test:unit`: exit 0, 65 s. `task lock:check`: exit 0. The three ran together.
- The unit tests of Armorer: none.
- Nothing is left to CI alone: its job Checks runs the same `task check`.

## Verified

- mise 2026.12.7, installed by `../scripts/ci/install-mise` in a scratch folder, and 2026.12.11: `activate_aggressive` in a `mise.toml` puts its `go` first, and the lint finds the function again; the seeds of monad-yamlfmt pass on both.
- With this change in place, a revert of increment 1 alone has no conflict. Its unit tests were not run again.
- The work merges with the default branch at `661aba4` and with the worktree `secrets-enrollment` with no conflict.

Not verified, or found and not done:

- **A `mise.local.toml` with `_.path` still gives golangci-lint another `go`,** in green. It is a line written on purpose, and git shows the file.
- **The global file of mise still reaches `test` and `build` of monad-yamlfmt:** with a `_.path` there, both ran the other `go` (run here). So it was before. No script of `../tools/` that only runs a tool leaves that file out, and `fmt` neither; it was not agreed, and is an open point of `checks.md`.
- **No job runs the seeds:** already an open point of `ci.md`, left by the user to a later `/qa-analizza`. The trial shows its cost: four faults of the logic that `task check` does not see.
- `../scripts/ci/cache-key` still prints the line with a wrong number when mise fails.

## Way back

- Revert the commit, the lines and the check together. No data, lock or configuration of a deployment changes.

## Independent critique

- Level: full, because it makes the fixes of a review at the full level.
- Critic: none in this run; the review that asked for these fixes had two, and said "ready with fixes".
- Trials: one mutation trial, 6 faults: 0 caught, 6 survived; 6 accepted, 0 rejected, 0 to decide. Cost: 93,363 tokens, 9 minutes.
- The brief, the reply, word for word, and the seeds: `.ai-docs/reports/reviews/2026-12-22-implementation-changes-2/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M1 | Accepted, seed added | run again: 3 for 1 with an unformatted file | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a test sees only the conditions its fixture meets |
| M2 | Accepted, seed added | run again: 78, but the driver ran once | the same line |
| M3 | Accepted, seed added | run again: 0 for 1 with a `go.mod` that is not tidy | the same line |
| M4 | Accepted, seed added | run again: `fmt` 0 for 78; `check` still 78 | the same line |
| M5 | Accepted, fixed | run again: 0; now 78 | `held:` `../monados/claude_docs/code/scripts.md`, "The template of a script": the global configuration never leaks in |
| M6 | Accepted, fixed in part | run again: 0; now 1 with the global file | the same line |

- The lesson of M1 to M4 has come back again. The next step after words is a test, and it is already the user's, for a later `/qa-analizza`. Nothing new is proposed.

### Rebuttal

- None: nothing was rejected.

## Sources

- The review and its critique file, ADRs 0026 and 0027, at `ac0086c`.
- `../tools/checks/scripts/go/`, the two `mise.toml`, `../monados/scripts/lock`, at `ac0086c`.
- mise: `settings.toml` at the tag `v2026.12.7`, `activate_aggressive` and `ignored_config_paths`, read with `curl` on 2026-12-22.
- Go 1.27.5 and golangci-lint 2.16.0, run on scratch copies on 2026-12-22.
