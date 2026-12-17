<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0044. A task name says one thing, the same everywhere

- Status: Accepted
- Date: 2026-12-14
- Area: `scripts`
- Decided by: user

## Context

The root and every module have tasks; a name must mean the same in all of them, and say
what is tested.

## Decision

- One name, one meaning, in the root and in every module. The short name runs all of its
  parts. A kind is named after what it tests, not after how long it takes (the user
  decided).
- A task enters a Taskfile together with its script. The root has only what concerns the
  whole repo (the user decided).
- Details: `claude_docs/code/scripts.md`.

## Rejected

| Option | Why not |
| --- | --- |
| `test:fast` and `test:long` | the time of a test changes and its name would not, and a red `test:long` does not say what is broken (the user decided) |
| `iso:test` for every test in a virtual machine | it is about the ISO only; a slice and a whole host have a kind of their own (the user decided) |
| The benchmarks, `test:slice`, `test:host`, `test:iso` and `release:…` in the root Taskfile too | tasks that only forward to monados, in a list that is about the whole repo (the user decided) |
| The old names of the tasks as `aliases` | two names for one thing, and nothing outside the repo uses them |
