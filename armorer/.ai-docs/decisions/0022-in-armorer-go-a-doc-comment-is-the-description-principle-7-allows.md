<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0022. In Armorer's Go, a doc comment is the description principle 7 allows, and no other comment is written

- Status: Accepted
- Date: 2026-12-21
- Area: `armorer`
- Decided by: user

## Context

- Principle 7 allows no comment in code but the licence header and the directives of
  tools; an explanation lives in names and in "the descriptions of the schema (they
  become the generated docs)". The shared Go lint of the monorepo,
  `../tools/checks/config/go/golangci.yml`, enables every rule of revive, with
  staticcheck and godoclint. Reproduced on 2026-12-21 with golangci-lint 2.16.0 on a
  scratch package with no comment: "should have a package comment" (revive), ST1000
  (staticcheck), "exported ... should have comment or be unexported" (revive), and
  "symbol should have a godoc" (godoclint) on each exported name and each test function.
  Asked in `/progetta`:
  `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver.md`.

## Drivers

1. Principle 7, the taste of the owner.
2. One lint for the Go of the monorepo, from principle 13.

## Options

| Option | Principle 7 | One lint |
| --- | --- | --- |
| Status quo: no rule for Armorer's Go | the lint fails on the first package | yes |
| A doc comment as the Go form of a schema description (chosen) | read as allowed: checked by the lint, read by `go doc` | yes |
| No comment at all, the four rules turned off for Armorer | to the letter | no: a module's own configuration, read by a changed `../tools/checks/scripts/go/lint` |

## Decision

- Chosen (the user decided): in Armorer's Go, each package, exported name and test
  function the lint asks for carries a doc comment, which says what it is; no other
  comment is written, inside a function or beside a line.
- Details: `.ai-docs/overview.md`, once the module exists.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| No comment, lint adjusted | driver 2 | a second configuration to keep | the doc comments drifted into explanations the lint cannot judge |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A doc comment grows into an explanation of the code | a review reads each one as a description | `/revisiona`, by principle 7; no linter can tell |

## Confirmation

- The shared Go lint, `task check` in `armorer/`, fails on a missing doc comment.

## Critique

- `.ai-docs/reports/reviews/2026-12-21-design-colour-token-source-and-resolver.md`: not ready, on the design. The strongest objection: monad-yamlfmt silences `godoclint` on its tests with directives, while this ADR asks for doc comments; it stands as the user's decision.

## Consequences

- The same reading may serve `../tools/`, where `../monados/claude_docs/topics/ci/checks.md`
  leaves it open; this decision is Armorer's alone.

## Revisit when

- The shared Go lint changes its rules on comments.
