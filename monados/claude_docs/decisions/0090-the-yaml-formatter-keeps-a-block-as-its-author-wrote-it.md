<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0090. The YAML formatter keeps a block as its author wrote it

- Status: Superseded by 0189
- Date: 2026-12-25
- Area: `ci`
- Decided by: user (the manager session, on delegation of the user)

## Context

yamlfmt 0.21.0, the last release, writes a `>` block wrongly when it holds an indented line
or keeps its last blank lines, so monad-yamlfmt refused valid files.

## Drivers

1. A valid file is accepted, with the same data, from principle 11: a refusal that is
   wrong stops `task check`.
2. The style is a choice of the author, and a line that no longer folds can turn yamllint
   red, from principle 12.
3. The native mechanism first, from principle 8.

## Options

| Option | Valid file accepted | Style kept | Native |
| --- | --- | --- | --- |
| Status quo | no: 2034 of 3588 generated documents fail (trial) | yes | yes |
| A: write it as `\|` | yes (trial) | no | no: a rule of ours on each block |
| B: refuse it, with a message that says what to rewrite | no | yes | yes |
| C: copy its lines | yes: 0 of 3588 fail (trial) | yes | yes: `scan_folded_as_literal` of yamlfmt |

## Decision

- Chosen: C. `scan_folded_as_literal` must be true, where it had to be false with
  `scalar_layout`, a rule with no recorded reason.
- Why it wins: on every driver, for two calls and one rule of the configuration. The other
  faults of yamlfmt strike `|` too, so their workarounds stay under each option but the
  status quo. It costs the refill of a `>` of several paragraphs, whose
  lines now stay where the author broke them; one paragraph is still filled to
  `max_line_length`.
- Details: `claude_docs/topics/ci/monad-yamlfmt.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | the valid file | the trial above | never |
| A | the style | a folded text becomes one long line under `\|` | yamlfmt dropped its mode |
| B | the valid file | the author rewrites a right file | C had cost over a hundred lines (the manager session) |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| An update of yamlfmt changes how it writes a block | the data are compared before each write | `internal/composition/blocks_test.go`, and `internal/verification` |

## Confirmation

- `internal/composition/blocks_test.go` turns red on a block whose lines change, and
  `internal/config/config_test.go` on a setting that is false.

## Critique

- The critic argued for B: yamllint refuses a blank line in a block, so many files C accepts
  still fail `task check`, and C may cost over a hundred lines. Held: yamllint names the
  line to rewrite, as B would, and B would also refuse the blocks yamllint takes; C itself
  costs under ten lines. Its finding that a long line of a second paragraph was broken was
  right, and is fixed.

## Consequences

- A configuration with `scan_folded_as_literal: false` no longer loads.

## Revisit when

- yamlfmt publishes a release after 0.21.0 that writes a `>` right with the mode off.
