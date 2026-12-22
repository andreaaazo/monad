<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Implementation of the DTCG mechanism, increment 2, 2026-12-22

- Skill: /implementa
- Commit: read at `33bae0d`, the default branch; written in the worktree `.claude/worktrees/go-settings`.
- Implements: `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md`, increment 2, with findings 9, 11 and 19 of its review, `.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`, "ready with fixes".

## Agreed

- Increment 2, the Go settings (G4, Choice 6, ADR 0026): no Go setting of the machine changes a result in silence, in each Go module, and a check fails when a line is deleted.
- Finding 9: eight lines, not five (the user decided). Finding 11: `fmt`, `build` and `test` keep checking `GOTOOLCHAIN` alone, and a doc says that only `task check` proves the eight. Finding 19: `checks.md` joins the docs.
- Level: full. A run that makes the fixes of a review has at least the level of that review (`.ai-docs/critique.md`). Alone, this is a two-way door that reaches the pipeline: normal.

## Points

Every point is a two-way door.

| Point | State | Files |
| --- | --- | --- |
| The eight lines | done | `../monados/mise.toml`, `../tools/monad-yamlfmt/mise.toml`: seven each, beside `GOTOOLCHAIN` |
| The check, in place of the one of `GOTOOLCHAIN` | done | `../tools/checks/scripts/go/lint`, with its help and its message |
| `golangci-lint config verify` runs the Go of the module | done, found here | the same file |
| The docs | done | `../monados/claude_docs/topics/ci/checks.md`, `ci.md`, `code/scripts.md`, `sources.md` |

Where it differs from the design:

- **The check reads all eight from the environment that mise gives,** not seven from `go env` and one from there. `go env GOOS` prints the machine's own when the value is empty, so it cannot tell `""` from a pinned `"linux"`. That Go obeys these values was read in its source and seen once with `go env`.
- **`config verify` moved into `mise exec`, after the check.** It ran the `go` found on the machine, with the settings of the machine: `GOTOOLCHAIN=go1.99`, or a `go.work` above that asks for it, ended in "golangci-lint rejected its configuration". That is the fault G4 names, and neither the design nor its review had seen it.
- **The message names the lines to write,** all at once, and speaks of "the mise files that apply to" the module: that of the installer is two folders above it, and a `mise.local.toml` can override it.

The proof, on scratch copies:

| Case | Before (`33bae0d`) | Now |
| --- | --- | --- |
| tests of monad-yamlfmt with `GOFLAGS=-run=Nothing`, in the shell or in the file of `GOENV` | green, "[no tests to run]" | green, every test run |
| the same with `GOARCH=386` | green, for another processor | `go env GOARCH` is `amd64` |
| lint with a `gopackagesdriver` on the `PATH` | runs it | does not |
| the check, before the lines were written | — | 78 on both modules, naming the seven |
| each of the eight deleted, in each module | — | 78, naming that line alone |
| each with a value just past the right one, as `GOOS = "linux"` or `GOWORK = ""` | — | 78, the same |
| a `mise.local.toml` that sets `GOFLAGS` | green | 78 |
| all eight hostile in the shell, with a false `go` and `gopackagesdriver` first in the `PATH` | — | 0; an issue only Linux sees is still found; neither is run |
| mise fails | — | 69 |

The last five rows are the seeds: 46 of 46. They are in `.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism-2/critique.md`, ready to run again.

## Mutation trial

A subagent, on its own copy, with the first 38 seeds. Each survivor was run again here; M7 and M8 are the author's.

| # | Fault | First result | Verdict | Now |
| --- | --- | --- | --- | --- |
| M1 | the wrong values seeded empty | caught | — | — |
| M2 | the status of mise not read | survived | accepted: a seed was missing | caught, "mise fails" |
| M3 | `golangci-lint run` out of `mise exec` | survived | accepted: a seed was missing | caught, "hostile shell" |
| M4 | a `mise.ci.toml` that sets `GOFLAGS` | survived | accepted, no fix | 78 in a shell with `MISE_ENV=ci`; nothing in the repository sets it |
| M5 | `GOFLAGS` read from another variable by a template | survived | accepted, no fix | 78 in a shell that has that variable |
| M6 | `GOFLAGS` exported after entering the folder | survived | rejected | the scripts run every test: it reaches only a `go` typed by hand |
| M7 | `config verify` out of `mise exec` | — | — | caught, "hostile shell" |
| M8 | `go mod tidy` out of `mise exec` | — | — | caught, "hostile shell" |

M4 and M5 need a line written on purpose in a file git tracks, and the review of the change sees it. A check of the text of every file mise reads would copy its rules of precedence.

## Surface

- None: no permission, port, secret or dependency is added. The change takes away two programs the lint could run by chance: the `go` of the machine and `gopackagesdriver`.

## Rollout

- It takes effect at the merge to the default branch. Nothing is deployed: Nix builds the installer and reads no `mise.toml`.
- Inside these modules a developer's own `go env -w` stops applying.
- The key of the tools' cache in CI holds each `mise.toml` (`../scripts/ci/cache-key`), so the first run after the merge fills it again, once.
- After the merge: `gh run list --workflow ci.yml --branch main --limit 1` reads "success" (the command was run here).
- Roll back when a Go task of a module is red on the default branch with "must set, under [env]" and the lines are there.

## Checks

- The fast checks: exit 0, 52 s beside the two below.
- The unit tests: none in Armorer. Those of the modules this change touches, the root `task test:unit`: exit 0, 61 s.
- `task lock:check`: exit 0. The title `fix(mise): shut the go settings of the machine out of every module`: accepted by `task lint:title`.
- Nothing is left to CI alone: its job Checks runs the same `task check`.

## Verified

- Go 1.27.5: an empty variable counts as absent, then the file of `GOENV` is read, and `off` skips it (`Getenv` and `EnvFile` of `cmd/go/internal/cfg/cfg.go`).
- golang.org/x/tools 0.53.0, the one in golangci-lint 2.16.0: `off` stops the search of `gopackagesdriver` on the `PATH` (`go/packages/external.go`).
- mise 2026.12.11 gives an empty value as empty, over the one of the shell.
- `env --null` exists in the uutils coreutils of Ubuntu 26.04, the image of CI: this machine runs it.
- The work merges with the default branch at `661aba4`, and with the worktree `secrets-enrollment`, which edits two of the same docs, with no conflict (`git merge-tree`).

Not verified, or found and not done:

- **In a shell where mise is active, a folder ahead of mise's in `PATH` gives its own `go` to every `mise exec`.** It was so before; a plain shell, as in CI, is safe. An open point of `checks.md`.
- **No job runs the seeds.** `go/lint` joins the scripts with no test in the open points of `ci.md`; a test of a Bash script is a new level, which the user left to a later `/qa-analizza`.
- `GO111MODULE=off` reaches Go and fails loudly (3). The design had read "the same result".
- When mise fails, Bash prints a line of its own before the message, with the wrong line number. `../scripts/ci/cache-key`, whose pattern this is, has the same form.

## Way back

- Revert the commit. No data, lock or configuration of a deployment changes. The check and the lines go back together; reverting the lines alone turns `task check` red.

## Independent critique

- Level: full, because it makes the fixes of a review at the full level.
- Critic: none in this run; at the full level the critics of `/revisiona` read the code.
- Trials: one mutation trial, 6 faults: 1 caught, 5 survived; 4 accepted, 1 rejected, 0 to decide. Cost: 83,146 tokens, 5 minutes.
- The brief, the reply, word for word, and the seeds: `.ai-docs/reports/reviews/2026-12-22-implementation-dtcg-mechanism-2/critique.md`.

### Verdicts

| # | Verdict | Evidence | Lesson |
| --- | --- | --- | --- |
| M2 | Accepted, seed added | run again: 44 of 46, "mise fails" gives 78 for 69 | `work:` a case missing from the seeds |
| M3 | Accepted, seed added | run again: 41 of 46 | `held:` `.claude/skills/revisiona/checklist.md`, "Tests": a test sees only the conditions its fixture meets |
| M4 | Accepted, no fix | run again: 0, then 78 with `MISE_ENV=ci`; no `MISE_ENV` in the repository outside the docs | `work:` a limit, written above |
| M5 | Accepted, no fix | run again: 0, then 78 with the variable set | `work:` the same |
| M6 | Rejected | `GOFLAGS=-run=Nothing` exported, then `scripts/test`: no "[no tests to run]"; `mise exec` gives an empty value | — |

- The lesson of M3 has come back: the review of the design held its A3 by the same line. The next step after words is a test, and that of a Bash script is already the user's, for a later `/qa-analizza`. Nothing new is proposed.
- Also seen by the trial: a `mise.toml` in a folder below the module passes the lint. It reaches no script, which all start from the root of the module, and `task check` refuses it once git tracks it, since `config_roots` does not hold it (run here).

### Rebuttal

- None: the one rejected is a survivor of a trial, with no gravity.

## Sources

- The design, its review and ADRs 0016, 0017 and 0026, at `33bae0d`.
- `../tools/checks/scripts/go/`, `../tools/monad-yamlfmt/scripts/`, `../scripts/ci/cache-key`, the two `mise.toml`, at `33bae0d`.
- Go 1.27.5, from its installation: `go help environment`, `src/cmd/go/internal/cfg/cfg.go`, `go.env`.
- golang.org/x/tools 0.53.0, from the module cache: `go/packages/external.go`; its version from `go version -m` of golangci-lint 2.16.0.
- mise 2026.12.11 and golangci-lint 2.16.0, run on scratch copies, on 2026-12-22.
