<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0091. The CI/CD keeps nine invariants, each held by a check

- Status: Superseded by 0101
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

ADR 0062 (the user decided) wants the CI/CD built to last, and its target architecture
in an ADR once approved. The audit of 2026-12-16 proposed nine invariants and found
four broken that nothing checked: the `needs` of each gate, an alert in each scheduled
workflow, the settings of GitHub, and the image of Renovate. The user approved them on
2026-12-16. The analysis: `claude_docs/reports/devops/2026-12-16-all.md`.

## Drivers

1. Checked by a machine, from principle 11: a broken invariant fails `task check` or a
   scheduled run, not the next audit.
2. Essential only, from principle 10: a check with no present breach to catch, or a tool
   for what a pinned one already parses, is not added.
3. Developer experience, from principle 14: a red check says what to fix, and runs where
   the developer runs it.

ADR 0062 is the constraint: automatic, small and cheap; the structure over-engineered,
never the quantity.

## Options

| Option | Checked | Essential | Developer experience |
| --- | --- | --- | --- |
| Status quo: no written target, each audit judges against ADR 0062 | no: four breaches stood unseen (report, "Durability, measured"), sure | yes, sure | a breach is seen at the next audit, sure |
| The invariants in an ADR, each held where it is cheapest: `tools/maps` for the workflows, Settings for GitHub, Renovate for the pins | yes: ten breaches seen to fail on 2026-12-16 | yes: gomplate already parses the workflows, sure | the message names the job and the fix, sure |
| The invariants in an ADR, checked by each audit only | no: as the status quo, between audits, sure | yes | as the status quo |
| The workflows generated from a template, `needs` included | yes, by construction | no: a second source of every workflow, and `needs` must stay literal for GitHub | a developer edits a template, not the YAML GitHub reads |
| A script with `yq` in `tools/checks` | yes | no: a new tool for what gomplate parses | as the chosen one |

## Decision

- Chosen: the invariants in this ADR, each with its check:

  | # | Invariant | Check |
  | --- | --- | --- |
  | I1 | Small: a new slice, host, tool or tool module changes no workflow; a benchmark or a job changes one list, which a check proves | `tools/maps`: the lists of the benchmarks (ADR 0076), the `needs` of each gate and of each `alert`; the pattern `tools/[a-z][a-z0-9-]*` in `renovate.yml` |
  | I2 | Thin YAML: each `run:` calls one task or one script | none yet: an open point of `claude_docs/topics/ci.md` |
  | I3 | Automatic: every pin moves by Renovate, under the same release age | the Dependency Dashboard and each audit; the image of Renovate by ADR 0092 |
  | I4 | Pinned: actions by full commit, enforced by GitHub; runner by version; explicit shell and timeout; tools locked with checksums | zizmor, actionlint, `sha_pinning_required` (ADR 0093), `tools/maps`, `lock:check` |
  | I5 | Least privilege: read only at the top; a job that writes holds its own App key, from an environment only `main` may use; no job that writes or holds a key reads a cache | zizmor, `tools/maps` (`cache-mode`, ADR 0094), `.github/settings.json` (environments) |
  | I6 | The settings of GitHub in a file, checked every day | Settings (ADR 0095) |
  | I7 | Verifiable release: `stable` only on a commit green in both gates, its ISO attested and verified, immutable | the rulesets of `stable`, `release:publish` (ADR 0073) |
  | I8 | Loud: each workflow that runs on `main` or on a schedule opens an issue `red` when it fails | `tools/maps`: a job `alert` in each, needing the gate or every other job (extends ADR 0070) |
  | I9 | Local parity: each job runs a task a developer runs; `task verify` is CI on a pull request | the maps of `CONTRIBUTING.md`, by `docs:check` |

- Why it wins: it is the only option that is both checked and essential. It loses to
  the status quo on cost, one template of 65 lines, accepted because each rule it checks
  had a breach or held only by care.
- Details: `claude_docs/topics/ci.md`, "Built to last".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | checked | four breaches unseen until the audit of 2026-12-16 | the workflows never changed |
| Checked by audits only | checked | as the status quo, between audits | audits ran at each change |
| Workflows generated from a template | essential | a second source of each workflow; `needs` must stay literal | workflows were added often |
| A script with `yq` | essential | gomplate, pinned in `tools/maps`, already reads every workflow (ADR 0076) | `tools/maps` were dropped |
| Workflow lockfiles for I4 now | checked | Renovate flags its support experimental (`lib/modules/manager/github-actions/readme.md` at 45.38.0), as zizmor 1.33.1; actionlint does not know them | Renovate drops "experimental" |
| zizmor alone, without actionlint | developer experience | actionlint runs ShellCheck on each `run:` (`tools/checks/scripts/github/lint`), which zizmor does not | I2 moves the shell out of YAML, or actionlint needs a third ignore |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A check that never fails | each rule broken in a scratch copy | ten breaches failed with their message on 2026-12-16: a job out of a gate, no timeout, `ubuntu-latest`, no `cache-mode` on the job ISO and on Settings, no alert, an alert that misses a job, `write` at the top, no shell, no concurrency |
| The template edited more often than the workflows | the rules are few, each with its message | a hope, until the next audit counts its changes |
| actionlint stops at a new key of GitHub | a scoped ignore per key | `queue` and `cache-mode` in `tools/checks/config/github/actionlint.yaml` |

## Confirmation

- `task check`, through the `docs:check` of `tools/maps`, fails when a workflow breaks
  I1, I4, I5 or I8; Settings fails when GitHub leaves I6. I2 has no check yet.

## Critique

- PENDING: no critic ran on this change. The session that made it did not launch one,
  and the user chose on 2026-12-16 to leave it for later.

## Consequences

- A new job goes into the `needs` of its gate, or `task check` fails; a new workflow on
  `main` or on a schedule needs its `alert`.
- Operations stay out: telling the owner that a machine is behind `stable` waits for the
  first real machine (`vader` is a placeholder, ADR 0007).

## Revisit when

- Renovate drops "experimental" for workflow lockfiles.
- actionlint needs a third ignore, or on 2027-06-30, whichever comes first.
