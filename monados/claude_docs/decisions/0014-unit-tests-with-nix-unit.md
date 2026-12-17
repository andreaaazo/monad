<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0014. Unit tests with nix-unit, each refusal tested by its message

- Status: Accepted
- Date: 2026-12-12
- Area: `tests`
- Decided by: Claude, approved by user

## Context

A test must fail when its rule is removed, and never pass on another error.

## Decision

- `task test:unit` runs nix-unit on `lib.tests`. A refusal is tested by its message
  (`expectedError.msg`).
- A new test must fail when its rule is removed: check it once.
- Details: `claude_docs/code/tests.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `lib.runTests` | it cannot check the message of an error |
| Comparing the whole layout with a saved copy | it fails at every intended change |
| A coverage percentage | no tool was found that measures it for Nix: `addCoverage` of nix-unit only checks that a group of tests has the name of what it covers. Evaluating one host already reads almost every line, so the number would be high with nothing checked |
