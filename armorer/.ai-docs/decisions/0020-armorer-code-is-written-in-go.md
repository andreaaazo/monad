<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0020. Armorer's code, from its token resolver on, is written in Go

- Status: Accepted
- Date: 2026-12-21
- Area: `armorer`
- Decided by: user

## Context

- The first increment of the colour foundations is the first code of Armorer, and no
  language was chosen ("No runtime has been selected" in `CLAUDE.md` until 2026-12-21).
  The scratch prototype of the three rounds is JavaScript, kept as evidence in the
  reports. Asked in `/progetta` on 2026-12-21:
  `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver.md`.

## Drivers

1. One language and one toolchain for the module, from principles 10 and 14: each
   toolchain is pinned, locked, linted and updated.
2. The pinned references used as they are, from principle 8: APCA is pinned as the
   JavaScript library `apca-w3` 0.1.9 (ADR 0006).
3. Consistency with the monorepo, from principle 13: Go 1.27.5 is pinned in
   `../tools/monad-yamlfmt/mise.toml` and `../monados/mise.toml`, with its shared checks in
   `../tools/checks/Taskfile.go.yml`.

## Options

| Option | One toolchain | Pinned references as they are | Monorepo precedent |
| --- | --- | --- | --- |
| TypeScript on Node | yes: the in-page audits and the Figma sync are JavaScript in any case | yes: `apca-w3` imported | Node 26.15.0 in `../tools/commits/mise.toml`, for its CLIs only |
| Go (chosen) | no: renders and Figma stay JavaScript later | no: APCA ported, and tested against `apca-w3` | yes, with its shared lint |
| C++ | no | no | checks prepared, no module (`../tools/checks/Taskfile.cpp.yml`) |

## Decision

- Chosen: Go (the user decided).
- The better practice, named as the user's decision: TypeScript on Node keeps one
  language end to end, since the render audits run inside the page and the Figma plugin
  API is JavaScript, and it uses `apca-w3` itself, with no port to keep identical.
- Details: `.ai-docs/topics/design.md`, "System".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| TypeScript on Node | the user's choice | the answer of 2026-12-21 | the user chose it |
| C++ | drivers 1 to 3 | no C++ module in the monorepo; APCA ported | a C++ consumer needed the code itself rather than a generated file |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A second resolver appears in JavaScript for the renders or Figma | one resolver, in Go; every other language reads what it generates | the design of each later increment names its input |
| The APCA port drifts from `apca-w3` 0.1.9 | the port is tested against values computed by `apca-w3` | the pair test of increment 2 |

## Confirmation

- `armorer/go.mod`, and the Go tasks of `armorer/Taskfile.yml` wired into the root tasks.

## Critique

- `.ai-docs/reports/reviews/2026-12-21-design-colour-token-source-and-resolver.md`: not ready, on the design. No finding against the language, the user's decision; the strongest objection near it, finding 7: the Go environment file and `GOFLAGS` leak into the go commands (principle 6), fixed by `GOENV=off`.

## Consequences

- The renders and the Figma sync, later, are JavaScript that reads the generated output
  of the Go code: two languages in the module from increment 5.

## Revisit when

- A later increment needs a resolver outside Go.
