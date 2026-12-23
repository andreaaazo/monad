<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# scripts and tasks

The tasks of Armorer (`Taskfile.yml`), the script behind each one (`scripts/`), and the Go
that mise pins here (`mise.toml`, `mise.lock`).

## The tasks

| Task | What it does |
| --- | --- |
| `bootstrap` | installs the Go of `mise.toml`, from its lock |
| `check` | the shared Go checks, then `generate:check` |
| `fmt`, `fmt:check`, `lint` | the shared Go checks, `../tools/checks/Taskfile.go.yml` |
| `generate` | writes `tokens/generated/neutral.tokens.json` from its rule and the steps the roles name |
| `generate:check` | shows how that file differs, and changes nothing |
| `lock`, `lock:check` | bring `mise.lock` in line, moving no pin, or check it |
| `outdated` | says when Go has a newer release |
| `test:unit`; `test`, which runs each `test:<kind>` | the Go tests, never from the cache and in a random order |

- The names are those of the other modules, and the root task of each name runs the one
  here too. `test` runs each `test:<kind>`, as in monados: a new kind is added to it.
- **`generate` is the one name of its own.** The other modules name this pair `docs`, but
  tokens are not documentation. The root has no `generate`: it has only names that every
  module can share, and its `check` already runs the comparison here.
- There is no `build`: the one program, `cmd/generate`, is run by `go run`.
- `bootstrap`, `lock`, `outdated` and `test` are those of `../tools/monad-yamlfmt/scripts/`,
  byte for byte: each module keeps its own, so that it can be read and moved alone.
- `scripts/generate` has the shape of `../monados/scripts/docs`. It derives into a temporary
  folder first, so when that fails the file stays as it is. Its check prints the difference
  and the task that settles it. It takes 0.14 s with a warm cache and 3.9 s with empty ones,
  on the machine of the user, and downloads no module (2026-12-23).
- When two branches name new steps, the generated file conflicts: `task generate` rewrites it
  whole.

## Go

- `mise.toml` shuts out eleven settings of the machine that change what Go does (ADRs
  0026 and 0027). The lint of `../tools/checks/` fails when one is missing.
- The code follows the strict lint of the repository, as it is. Where it does not fit, a
  directive names the linter and the reason: `maintidx`, whose index falls under its
  limit in any function past a few lines; `wrapcheck`, which asks to wrap an error that is
  already ours; `funlen` and `goconst` in tests that are tables; `godoclint` in every test,
  whose name is its description (ADR 0035); `revive` on the `embed` tag of
  `encoding/json/v2`, which it does not know.

## Open points

- No check compares the four copied scripts with their originals.
- No test covers `scripts/generate`, as no script here: its paths were tried by hand on
  2026-12-23. A stale file fails a Go test too (`.ai-docs/code/cmd.md`). In CI its check
  runs in the job Checks, where its time is not measured.
