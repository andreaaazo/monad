<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0021. The renders of a report stay in the repository beside it, each at its size of use and never twice

- Status: Accepted
- Date: 2026-12-21
- Area: `.ai-docs`
- Decided by: user

## Context

- The user asked on 2026-12-21 whether the images of the reports belong in `.ai-docs/`.
  That day they were 109 PNG files, 25,657,957 bytes of the 28,697,100 of `.ai-docs/`
  (`git ls-files` and `du -cb`), about 6 MB a round, in a public repository whose every
  clone carries them.

## Drivers

1. Every claim of what is seen points at its render, by principle 19: for anyone, in each
   new worktree, at the commit of its report.
2. The weight of a clone, from principle 14.

## Options

| Option | Proof beside the claim | Weight |
| --- | --- | --- |
| In the repository, as "Reports" of `.ai-docs/README.md` says (chosen) | yes | about 6 MB a round, kept down by the two rules below |
| Outside, with only `source/` and the SHA-256 of each image | no: remade by whoever has the tools and the fonts | none |
| Git LFS | yes | light clones, a tool to install, the LFS quota of the forge |

## Decision

- Chosen (the user decided): the renders stay beside their report. Each is kept at its
  size of use, and a render already shipped by an earlier report of the same work is
  named by its path, never copied again.
- Details: `.ai-docs/README.md`, "Reports".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Outside | driver 1 | a fresh worktree has no copy | the images held the owner's artwork, as the routes' covers do |
| Git LFS | driver 2 for the tool, and its quota | not measured | the renders grew past what a clone can carry |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The weight keeps growing | the two rules above | none: the size of `.ai-docs/` read at each round is a hope |

## Confirmation

- None: no check measures the size of a render. The critic of a design reads the renders
  and their folder.

## Critique

- `.ai-docs/reports/reviews/2026-12-21-design-colour-token-source-and-resolver.md`: read for context by its two critics; no finding against it.

## Consequences

- What is already pushed stays in the history: the rules lighten what comes.

## Revisit when

- A clone of the repository becomes slow to make.
