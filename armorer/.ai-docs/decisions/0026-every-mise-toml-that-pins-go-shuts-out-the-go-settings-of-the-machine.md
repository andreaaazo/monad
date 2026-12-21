<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0026. Every `mise.toml` that pins Go shuts out the Go settings of the machine, and the root sets none

- Status: Accepted
- Date: 2026-12-21
- Area: `armorer`
- Decided by: user

## Context

- Go reads settings from the shell, from a file of the user and from the folders above a module. `GOFLAGS=-run=Nothing` alone turns `task test:unit` of `../tools/monad-yamlfmt` green with no test run, and `GOOS=windows` makes its lint read other files (both reproduced). The tests of the monadOS installer run inside a Nix build, out of reach; its lint is not. Found by the critic of the stopped second review of `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md`.
- Each Go module of the monorepo sets `GOTOOLCHAIN` in its own `mise.toml`, and nothing else.

## Drivers

1. The same result on every machine (principles 5 and 11).
2. Consistent with the monorepo, where each module holds its own tools (principle 13).
3. One source (principle 9).

## Options

| Option | Same result | Consistent | One source |
| --- | --- | --- | --- |
| Status quo: `GOTOOLCHAIN` alone | no | yes | — |
| Eight settings in every `mise.toml` that pins Go (chosen) | yes, checked in each module | yes | no: the same lines in three files |
| The settings in the root `../mise.toml` | yes | the root pins no Go | yes |
| The settings in `armorer/mise.toml` alone | in Armorer only | yes | — |

## Decision

- Chosen (the user decided), in every `mise.toml` that pins Go: `GOARCH = ""`, `GOENV = "off"`, `GOEXPERIMENT = ""`, `GOFLAGS = ""`, `GOOS = ""`, `GOPACKAGESDRIVER = "off"`, `GOTOOLCHAIN = "local"` and `GOWORK = "off"`. In the user's words: "Inutile a root, ogni modulo/sub-module/ecc... ha il suo." The user added `GOARCH`, `GOOS` and `GOPACKAGESDRIVER` on 2026-12-22, after the review of the design.
- An empty `GOOS` or `GOARCH` pins no platform: Go takes the machine's own.
- Named as the user's decision: the root would hold them once. One check over every module makes up for the copies.
- Details: `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md`, Choice 6, as finding 9 of its review corrects it, until the module has its doc.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the silent green run above | — |
| The root | driver 2 | the user's answer | the root pinned Go for every module |
| Armorer alone | driver 1 | the same leak in the two other modules | — |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A module drops a line | the shared Go lint seeds hostile values and reads the eight back | each of the first five deleted in turn on a scratch copy: the lint fails each time; the eight together shut out eight hostile values |
| A new module calls no lint | the check of `../tools/maps` asserts that each `mise.toml` git tracks is in `config_roots` and in the root `Taskfile.yml` | a seeded module in no list, on a scratch copy: red |

## Confirmation

- `../tools/checks/scripts/go/lint`, in `task check` and in CI, on each Go module.

## Critique

- `.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`: ready with fixes. The strongest objection, finding 9: with five settings, `GOARCH` and `GOOS` still changed results in silence, against what the design said. The user chose eight.

## Consequences

- A developer's own `go env -w` settings do not apply inside these modules.
- A pull request of its own changes the two modules of today, before the one of Armorer.
