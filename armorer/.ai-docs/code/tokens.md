<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# tokens

The decisions of the system, as data, with the tests that hold them. Today only the neutral
rule; the tokens come with the engine's increment 3 (ADR 0024).

## The neutral rule

- `tokens/rules/neutral.json` says how the 22 neutrals are derived: their two ends, by the
  paths of two primitives; the group that holds them; the peak of chroma; the decimals each
  step keeps. The values are signed: changing one is a change of form, for
  `/sistema-progetta`.
- `tokens/rules/neutral.schema.json` checks the file alone, and its descriptions are the
  documentation of each member. What depends on the two ends is checked by
  `internal/ramp`.
- It is draft-07, which editors support whole, as the official schemas of DTCG are.
- The rule names its group, so that the code names none (principle 12), and holds no list of
  steps: a role that names a step is what makes it (`.ai-docs/code/internal/ramp.md`).
- Paths have no braces: braces are an alias of DTCG, and this file is ours.
- The hue has no setting: it always runs straight, so there is nothing to choose.
- JSON holds no comment: each file has its licence in a `.license` file beside it.

## The tests

- `tokens/neutral_test.go` holds the 22 signed steps as literals, never read from a file.
  Until the primitives exist, it also gives the two ends, from the Figma cards of Void
  Black and Paper.
- Every fault of the schema changes one member of the real rule, and stops the test when it
  changes nothing.
- **The validator is `github.com/google/jsonschema-go`, in tests only.** It adds no other
  module to the build, where `santhosh-tekuri/jsonschema` brings `golang.org/x/text`; both
  gave the same answers. It is before version 1, so an update may change what it does: the
  faults are what shows it.
- The rule `armorer` of `depguard`, in `../tools/checks/config/go/golangci.yml`, refuses
  every import outside the standard library and this module in code that is not a test.
