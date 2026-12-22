<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0023. Armorer is one Go module: its tokens are data in `armorer/tokens/`, resolved by a strict DTCG subset in `internal/dtcg` that the official schemas and test suite prove

- Status: Accepted
- Date: 2026-12-21
- Area: `armorer`
- Decided by: Claude, approved by user

## Context

- The first code of Armorer gives the module its shape, a new pattern (principle 13),
  and publishes third-party files of the DTCG community group:
  `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver.md`, then, after
  its review, `.ai-docs/reports/designs/2026-12-21-colour-token-source-and-resolver-2.md`.

## Drivers

1. Correct to DTCG 2025.10 and to the signed form, refusing by name what it does not
   support (principles 11 and 21).
2. Essential only (principles 8 and 10).
3. Consistent with the Go of the monorepo (principle 13).
4. Each failure caught at the lowest level (principle 4).

## Options

| Option | Correct | Essential | Consistent | Lowest level |
| --- | --- | --- | --- | --- |
| Status quo: the tokens in a report, read by a JavaScript prototype | not a source a build reads | — | — | outside the repository |
| One module at `armorer/`; data in `tokens/` with the tests of their decisions; mechanism in `internal/dtcg`; the official schemas and suite vendored (chosen) | each fixture of the suite with its expected kind, held by `armorer/internal/dtcg/testdata/dtcg-2025.10.expected.json` and its test; our own fixtures for what the suite cannot reach; the files valid under the official schemas, reproduced | no third-party code in the resolver, one validator in the tests | as `../tools/monad-yamlfmt/` | unit |
| A Go module in `../tools/armorer/` reading `armorer/tokens/` | same | same | `../tools/` holds the shared checks | a slice across two modules |
| Data and Go in one folder | same | same | no precedent | unit |

## Decision

- Chosen: the first. `internal/dtcg` opens its folder through `os.Root`, decodes with
  `encoding/json/v2`, strict, checks structure before the types of values, and accepts
  the subset Armorer uses (colour in OKLCH, aliases in braces), refusing the rest: each
  fault with a kind of its own, each unused feature as unsupported, by its name. The official schemas validate the token files in a
  test of the data. The official test suite of 2025.10 runs against the decoder, each
  fixture with its expected kind. The mechanism ships first, by
  `.ai-docs/reports/designs/2026-12-21-dtcg-mechanism.md`, then the data.
- The one-way door, approved by the user on 2026-12-21 and again with corrected numbers:
  the two schemas (127,248 bytes) and the suite's 250 fixtures and 3 manifests (186,556
  bytes) enter the public repository under the W3C 3-clause BSD License, read at the
  origin, byte for byte as served, pinned by SHA-256, and the suite by its digest and its
  tree.
- Details: `.ai-docs/overview.md`, `.ai-docs/code/internal/dtcg.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| `../tools/armorer/` | principle 1 | the data and their resolver in two modules | the tools served other modules |
| One folder | principle 2 | policy and mechanism together | the slice had no data |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A later language resolves the tokens again | one resolver; the engine generates the resolved permutations for every other reader (ADR 0024) | the designs of the increments that add a reader |
| The wiring turns every pull request's CI red, or Renovate cannot relock Armorer | the verify of `CLAUDE.md`, the root `task verify`, before the hand-over; Renovate's allowlist names `armorer` | the root `task verify`, and an assertion of `../tools/maps` over each config root |

## Confirmation

- The conformance test of `internal/dtcg`, and the tests of `armorer/tokens/`.

## Critique

- `.ai-docs/reports/reviews/2026-12-21-design-colour-token-source-and-resolver.md`: not ready. The strongest objection, finding 2: as asserted, the official suite proves 14 of 147 negatives and 2 of 103 positives; the user chose to keep it, with a kind asserted per fixture and structure checked before the types of values.
- `.ai-docs/reports/reviews/2026-12-22-design-dtcg-mechanism.md`, on the design of the mechanism: ready with fixes. The strongest objection, findings 3 to 6: the order of the resolver document could undo a theme in silence, and the official suite proves less than claimed. Rules and fixtures of our own close both.

## Consequences

- Third-party files under a W3C licence live in the repository, out of the formatter.

## Revisit when

- The community group publishes a new version of the format or the resolver.
- Before the first persistent consumer (ADRs 0011, 0012): the subset gains `$deprecated`,
  with the test that each alias resolves.
- The first file that needs `$extensions`, likely the identity of a Figma variable: the
  subset keeps it whole.
- A second token type: the type rule of an alias (Format 2025.10, §5.2.2).
