<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0159. A folder of working papers says itself that no archive and no ISO takes it

- Status: Accepted
- Date: 2026-12-27
- Area: `installer/iso`, `release`
- Decided by: the session `manager-sessioni-claude`, which the user delegated

## Context

- The ISO carries the repository, 204.0 MB compressed; 199 are `armorer/.ai-docs`, images that
  prove Armorer's decisions, from 31 to 241 MB in four days.
- A person builds the ISO from GitHub's archive (ADR 0066), 211.0 MB, which each update of a machine
  downloads too.
- `claude_docs/reports/designs/2026-12-27-the-iso-without-the-work-images.md`.

## Drivers

1. Resilient: an installation, and the clone it leaves, stay whole.
2. Verifiable: CI tries what a person builds, and a needed file left out is red.
3. Lightweight.
4. Essential, principle 10.

Constraint: the images stay beside their report (Armorer's ADR 0021, the user decided), and no
history is rewritten.

## Options

| Option | 1 | 2 | 3: an update | 4 |
| --- | --- | --- | --- | --- |
| Status quo | whole | one tree | 211.0 MB | nothing |
| `export-ignore`, `exportIgnore=1` in our addresses | whole after a step more | the checks read what ships | 5.7 MB | an attribute, a flag |
| A filter in Nix, for the ISO | the same step | the checks read more | 211.0 MB | a filter |

## Decision

- Chosen: `export-ignore`, in a `.gitattributes` inside the folder, which GitHub's archives obey.
  Every `git+file` address of `scripts/` carries `exportIgnore=1`, so that both give one tree.
- The ISO's copy of the repository fails its build past 64 MiB, and names the largest folders.
- After the first login the person writes back what is missing: `git ls-files --deleted -z |
  git checkout-index -z --stdin`.
- It wins on 2 and 3, and loses that tested step on 1.
- A two-way door: a revert undoes it.
- Details: `claude_docs/code/flake.md`, `claude_docs/code/installer.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 3 | above | the images stopped |
| A filter in Nix | 2, 3 | a file it drops is missed on the ISO only | Nix dropped `exportIgnore` |
| A sparse checkout | 1 | the folder is absent without a word | nobody needed it there |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| An address with no flag | the limit; a test of `scripts/` | the whole tree, 245 MiB, was stopped (trial) |
| The step skipped, and a commit that deletes the folder | `&&` before it, `git status` after | none: a hope |
| Nix changes what it leaves out | the checks read that tree | a file left out by mistake was red (trial) |
| GitHub leaves out something else | its hash compared before the release | `cakephp/cakephp`, marked inside a folder |
| GitHub's ZIP files, releases included, lack the folder | the repository keeps it | accepted here |

## Confirmation

- `scripts/iso/test_build.py`, `test-installer-repository` and the Go test of the printed steps, all
  of the first increment; none until then.

## Critique

- Two critics, 16 findings accepted. The strongest: nobody had seen GitHub obey a mark written
  inside a folder.

## Revisit when

- The limit stops a build: `claude_docs/` is next to say the same of itself.
- Nix drops `exportIgnore`.
