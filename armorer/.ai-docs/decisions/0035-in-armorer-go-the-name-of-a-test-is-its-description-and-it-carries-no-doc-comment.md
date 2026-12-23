<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0035. In Armorer's Go, the name of a test is its description, and it carries no doc comment

- Status: Accepted
- Date: 2026-12-23
- Area: `armorer`
- Decided by: user

## Context

- One line of ADR 0022, which stays in force for the rest: "each package, exported name and
  test function the lint asks for carries a doc comment". This ADR wins on the test functions.
- The code never followed that line: on 2026-12-23 each of the 16 files of Armorer that hold a
  test silences `godoclint` with a directive, and `.ai-docs/code/scripts.md` allowed it. A
  critic of the third pull request of the token source found the two apart:
  `.ai-docs/reports/reviews/2026-12-23-implementation-token-source-3.md`, B4.

## Drivers

1. Principle 7: an explanation lives in names first.
2. One lint for the Go of the monorepo, from principle 13.

## Options

| Option | Principle 7 | One lint |
| --- | --- | --- |
| Status quo: the ADR asks for the comment, the code silences the rule | two texts that disagree | yes |
| Tests exempt, by the directive they have (chosen) | the name says what the test proves, as `TestDocumentNamesEveryTokenFile` | yes: a directive with its reason, as `../tools/monad-yamlfmt/` has in its tests |
| A doc comment on each test | a sentence that repeats the name | yes |

## Decision

- Chosen (the user decided): a test function of Armorer carries no doc comment. Its name says
  what it proves, and the file silences `godoclint` with a directive that gives the reason.
- Why it wins: on the first driver; the second does not tell them apart.
- Details: `.ai-docs/code/scripts.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | principle 7 | an ADR and a doc that say the opposite | never |
| A doc comment on each test | principle 7 | the names are already sentences | a tool published the tests as documentation |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A name says more than its test proves | a review reads the names against the tests | none that runs: a critic found one in the pull request of this ADR, B2 of the report above |

## Confirmation

- None for a comment that comes back: no rule of the lint refuses it. A test file with neither
  comments nor the directive fails `task check`.

## Critique

- PENDING: no critic read this ADR. It answers the objection B4 of the report above, as the
  user chose.

## Consequences

- A new test file takes the directive of its neighbours.

## Revisit when

- The shared Go lint stops asking for a comment on test functions: the directive goes.
