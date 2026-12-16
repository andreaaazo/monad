<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0077. Two new roles, `/security-analizza` and `/sre-indaga`, and one `/implementa` for every report of monados

- Status: Superseded by 0088
- Date: 2026-12-16
- Area: `claude_docs`
- Decided by: Claude, approved by user

## Context

On 2026-12-16 the user asked for skills that act as the roles of a large engineering
company, each the best in its field, and asked which roles were missing. `README.md`
asks for Private, Protected and Secure, but `/devops-analizza` judges only the pipeline,
and no skill looked at the machines. No skill handled a failure either: Renovate takes
`nixos-unstable` without waiting, and `claude_docs/topics/release.md` says that no test
covers the update of a machine. CI was seldom red: 2 failed runs out of 156 of CI, and 2
out of 6 of Release (`gh run list`, read on 2026-12-16). So most of the value of an
incident skill is on the machines.

## Decision

- `/security-analizza`: a principal security engineer audits the machines. A threat
  model comes first, then the surface read from the evaluated hosts with its
  `surface.nix`; every control answers a threat and is kept by a test. Its report is of
  the kind `security`.
- `/sre-indaga`: a principal site reliability engineer investigates one failure. The way
  back comes first, then the evidence, the hypotheses tested from the cheapest, the root
  cause, and a blameless postmortem whose output is the fix and its regression test.
  Its report is of the kind `incidents`.
- One `/implementa` implements every report of monados: designs, reviews, security and
  incidents. `/devops-implementa` stays apart for the CI/CD, outside `monados/` too, and
  takes the fix of the CI/CD that an incident names.
- `/devops-analizza` and `/security-analizza` split the security: the pipeline and the
  path to `stable` go to the first, the machines and the trust they hold at run time to
  the second. Each names the other when a finding belongs there.
- Details: `claude_docs/README.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A performance engineer, `/performance-analizza`, now | no present use until the work on the kernel and the compiler flags of "Tailored Build" starts (principle 10) |
| An implementing skill for each role | the rules of the repo would live in several copies (principle 9); only the CI/CD has rules of its own |
| A product manager, a separate QA, an architect, a release manager, a technical writer, FinOps | the one maintainer is the product manager; `/implementa` proves the tests, and `/revisiona` and dimension 2 of `/devops-analizza` judge them; `/progetta` is the architect; `/consegna` and the automatic release are the release; `claude_docs/` and the generated pages are the writing; the runners of a public repository are free |
| The security of the machines inside `/devops-analizza` | a pipeline and a machine have other assets, adversaries and sources, and one audit of both would go shallow on each |

## Consequences

- Two more skills to keep, and two more kinds of report (ADR 0078).
- `/revisiona` names `/security-analizza` when a finding needs a threat model.

## Revisit when

- The work on the kernel, the scheduler or the compiler flags of "Tailored Build"
  starts: then a performance engineer, measured on the benchmarks.
