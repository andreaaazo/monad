<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0017. A unit test reads the source of TLP while Nix evaluates, to know that TLP reads each key

- Status: Accepted
- Date: 2026-12-19
- Area: `tests`
- Decided by: user

## Context

- TLP ignores a key it does not know without a word, and the test that compares the settings
  with a literal repeats the mistake of the code.
- Reading the source is an import from derivation, the first of the project; principle 13
  asks an ADR for a new pattern. Analysis:
  `claude_docs/reports/designs/2026-12-19-the-two-tlp-profiles-at-their-extremes-2.md`.

## Drivers

1. Before the merge: the failure belongs to the pull request that updates TLP.
2. Consistent (principle 13).
3. Essential.

## Options

| Option | Before the merge | Consistent | Cost |
| --- | --- | --- | --- |
| Status quo | never | yes | none |
| A unit test that reads the source | yes | no: a new pattern | the source, once |
| `system.checks` of each host | no | yes | a derivation per build |
| A step of `scripts/test/unit` | yes | in part | a fourth suite |
| A step of the VM test | no | yes | sees one machine's keys |

## Decision

- Chosen: a unit test of `modules/power/tests.nix` that looks for each key of a desktop, as
  a whole name, in `func.d/`, `rename.conf` and the readers of TLP's pinned source.
- Why it wins: driver 1 over `system.checks`; it loses on driver 2, accepted by the owner.
- The limit: a unit test only, never a module, so no host waits for a build to evaluate.
- Details: `claude_docs/code/modules/power.md`; the limit, `claude_docs/code/tests.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | driver 1 | TLP refused an unknown key |
| `system.checks` | driver 1 | every host were built on pull requests |
| A step of `scripts/test/unit` | driver 3 | a second program needed the check |
| The VM test | drivers 1, 3 | - |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| No network and no source in the store stops the test | the error names the source | reproduced |
| A name TLP only mentions in a comment passes | none | a hope |
| The pattern spreads to the modules | the limit above | the review |

## Confirmation

- The test itself, seen to fail on a key TLP does not read.

## Critique

- `claude_docs/reports/reviews/2026-12-19-design-the-two-tlp-profiles-at-their-extremes-3.md`,
  B4: a search of the text finds keys inside longer ones; now compared whole.

## Consequences

- TLP 1.11, which renames `_ON_AC`, passes: the test reads `rename.conf` too.

## Revisit when

- Nix or `nix-unit` forbids an import from derivation, or every host is built on pull
  requests.
