<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0027. The Go modules shut out eleven settings of the machine, and keep the tools of mise first in the `PATH`

- Status: Accepted
- Date: 2026-12-22
- Area: `armorer`
- Decided by: user

## Context

- The line of ADR 0026 that lists eight settings changes; this ADR wins on it. The rest stands: each `mise.toml` that pins Go holds its own lines, and the root sets none.
- With the eight in place, a result could still change in silence (each reproduced on `../tools/monad-yamlfmt`):
  - `GOLANGCI_DIFF_PROCESSOR_PATCH` in the shell: the lint says "0 issues." where there is one;
  - `GOAMD64` and `GOFIPS140`: another binary, which `scripts/build` promises reproducible;
  - a folder put in the `PATH` after `mise activate`: golangci-lint runs its `go`, and can pass with another one.

## Drivers

1. The same result on every machine (principles 5 and 11).
2. Essential only: a line for what changes a result today (principle 10).
3. The native mechanism first (principle 8).

## Options

| Option | Same result | Essential | Native |
| --- | --- | --- | --- |
| Status quo: eight settings | no | yes | — |
| Nine: with `GOLANGCI_DIFF_PROCESSOR_PATCH` | the checks yes, the binary no | yes | — |
| Eleven: with `GOAMD64` and `GOFIPS140` too (chosen) | yes | yes | — |
| Twelve: with `CGO_ENABLED` too | yes | no: no Go file uses cgo or its tag | — |
| `activate_aggressive = true` in each of these files (chosen) | yes | one line | yes, a setting of mise |
| The lint compares the `go` it finds with the pinned one | refuses the shell, never repairs it | more code | no |
| The `PATH` as an open point | no | — | — |

## Decision

- Chosen (the user decided): `GOAMD64 = ""`, `GOFIPS140 = ""` and `GOLANGCI_DIFF_PROCESSOR_PATCH = ""` join the eight under `[env]`, and `activate_aggressive = true` goes under `[settings]`, in every `mise.toml` that pins Go. The shared Go lint checks the twelve lines.
- Why it wins: it is the least that gives one result everywhere today. It costs a developer the `PATH` of their own shell, inside these folders only.
- `CGO_ENABLED` stays an open point: an empty value would not make it the same everywhere either, since Go then looks for a C compiler.
- Details: `../monados/claude_docs/topics/ci/checks.md`, "Go".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Eight, or nine | driver 1 | the trials above | the binary were never built, for nine |
| Twelve | driver 2 | no `import "C"` nor `//go:build` in the modules | a Go file used cgo |
| A comparison in the lint | driver 3 | `settings.toml` of mise 2026.12.7 | mise dropped the setting |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A later golangci-lint or Go reads one more setting | none: a hope | — |
| The mise of the machine stands in for a line, or gives its own `go` | the lint reads neither its global files nor `MISE_ACTIVATE_AGGRESSIVE` | on a scratch copy: red without either part. A `mise.local.toml` with `_.path` still passes, and a global one still reaches `test` and `build`: a hope |
| A module drops a line | the shared Go lint | on a scratch copy: each line deleted, or with another value, turns it red, in both modules |

## Confirmation

- `../tools/checks/scripts/go/lint`, in `task check` and in CI, on each Go module.

## Critique

- `.ai-docs/reports/reviews/2026-12-22-changes-2.md`: ready with fixes. The strongest objection, critic B's: with the eight, one variable in the shell still makes the lint pass on a fault.

## Consequences

- The module of Armorer starts with the twelve lines.
