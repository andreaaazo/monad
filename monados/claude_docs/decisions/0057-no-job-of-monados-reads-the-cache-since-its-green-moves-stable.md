<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0057. No job of monadOS reads the cache, since its green moves stable

- Status: Accepted
- Date: 2026-12-23
- Area: `ci`
- Decided by: user

## Context

- VM (slices), VM (hosts) and each Measure restored 720 MB of tools, of which they use only
  `task`: the rest comes from Nix. The setup took a median of 25 seconds, a p90 of 68 to 87.
- Any job on `main` can write that cache, and the green of these jobs moves `stable`: a tool
  planted there could turn a red test green.
- ISO, which signs, already read none. Analysis: `claude_docs/reports/devops/2026-12-23-the-slices-job-and-the-ci.md`, proposal 2.

## Drivers

1. Least privilege, invariant 5 of ADR 0023: nothing planted by another job runs where
   `stable` is decided.
2. Feedback speed, from principle 14.
3. The fewest parts, from principle 10.

## Options

| Option | 1 | 2 | 3 |
| --- | --- | --- | --- |
| Status quo | no | 25 s, p90 68 to 87 (verified) | a rule for ISO alone |
| A. `cache-mode: none` for the workflow, `modules: false` | yes | 8 s, p90 10, as ISO (verified) | one rule for every job |
| B. `modules: false` alone | no | the same restore | two kinds of job |
| C. A second, small cache | no | about as A (inferred) | a second key to keep |

## Decision

- Chosen: A. `cache-mode: none` is at the top of `monados.yml` and `monados-benchmarks.yml`,
  so a new job has it by construction; each setup passes `modules: false`.
- Why it wins: driver 1 over all, driver 2 over the status quo and B. It loses none.
- Details: `claude_docs/topics/ci.md`, "The cache".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 1, 2 | 26 runs | the jobs used the tools of the modules |
| B | 1, 2 | the token still reads the cache | downloads from GitHub failed often |
| C | 1, 3 | `main` writes that one too | mise or `task` took a minute to install |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A download from GitHub fails, and a job with it | "Re-run failed jobs" repeats it alone | none failed in 26 runs of ISO |
| A script comes to need a tool of a module | the automatic installs of mise are off, so it fails at once | the first run |

## Confirmation

- `tools/maps`, for `monados.yml` and each workflow it calls: no `cache-mode: none` at the
  top, a job with one of its own, or a setup that installs every module fails `task check`.

## Critique

- The rule named the two workflows by hand, so a third one, called by `monados.yml`, could
  read the cache in green (rerun). Accepted: the rule follows the calls.

## Consequences

- The jobs of CI on `main` still read the cache, and their `Gate` moves `stable` too: an
  open point of `claude_docs/topics/ci.md`.

## Revisit when

- A test in a virtual machine needs a tool that mise pins.
