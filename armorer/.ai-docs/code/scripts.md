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
| `check`, `fmt`, `fmt:check`, `lint` | the shared Go checks, `../tools/checks/Taskfile.go.yml` |
| `lock`, `lock:check` | bring `mise.lock` in line, moving no pin, or check it |
| `outdated` | says when Go has a newer release |
| `test:unit`; `test`, which runs each `test:<kind>` | the Go tests, never from the cache and in a random order |

- The names are those of the other modules, and the root task of each name runs the one
  here too. `test` runs each `test:<kind>`, as in monados: a new kind is added to it.
- There is no `build`: nothing here is a program yet.
- The four scripts are those of `../tools/monad-yamlfmt/scripts/`, byte for byte: each
  module keeps its own, so that it can be read and moved alone.

## Go

- `mise.toml` shuts out eleven settings of the machine that change what Go does (ADRs
  0026 and 0027). The lint of `../tools/checks/` fails when one is missing.
- The code follows the strict lint of the repository, as it is. Where it does not fit, a
  directive names the linter and the reason: `maintidx`, whose index falls under its
  limit in any function past a few lines; `wrapcheck`, which asks to wrap an error that is
  already ours; `funlen`, `goconst` and `godoclint` in tests that are tables; `revive` on
  the `embed` tag of `encoding/json/v2`, which it does not know.

## Open points

- No check compares the four scripts with those they were copied from.
