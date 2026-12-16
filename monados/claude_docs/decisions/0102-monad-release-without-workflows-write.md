<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0102. `monad-release` gets no Workflows write until the gates of `stable` bind a source that a workflow on a side branch cannot produce, and the owner probes first whether it needs it

- Status: Accepted
- Date: 2026-12-16
- Area: `release`
- Decided by: Claude, approved by user

## Context

The job Publish of monadOS Release moves `stable` with `PATCH /git/refs/heads/stable`, as
`monad-release`, whose token asks Contents write and Attestations read
(`.github/workflows/monados-release.yml`). "Update a reference" takes either Contents
write, or Contents and Workflows write, and does not say when (`github/docs`,
`src/rest/data/fpt-2026-03-10/git.json` at `59e1cdd2c227`, read on 2026-12-16). `stable`
is at `7e15659`; `main` past it changes `.github/workflows/renovate.yml` (#80), and the
lane `ci` changes six workflow files. If GitHub refuses, each release after a change to
a workflow publishes and stops before `stable`. The nearest evidence points to a
refusal: GitHub already refuses `monad-bench`, which has no Workflows permission, on
"Update branch" when the workflows changed meanwhile (`claude_docs/code/benchmarks.md`).
It is no proof: "Update branch" writes a new merge commit, while Publish fast-forwards
`stable` to commits already in the repository.

Workflows write is no plain fix. With it, a stolen key could commit through the API, so
signed, a workflow on a side branch that descends from `main`, runs on `push` and has two
jobs named `Gate` and `monadOS Gate`; GitHub Actions reports them, which is all that
`stable-branch` binds (`.github/settings.json`; `available-rules-for-rulesets.md`, line
185 at `1e6ab0ef577d`); then it moves `stable` there without `publish`. And the move is
near: on 2026-12-16 `monados/scripts/release/choose` gave `e3b73c9`, past #80, so the run
of Sunday 2026-12-20 tries it, whether the lane is merged or not. Inferred from the
rulesets and the docs; only a write proves it. The analysis:
`claude_docs/reports/devops/2026-12-16-workflow-alignment.md`, proposal 2; the user
approved option D and its "To decide 1" on 2026-12-16.

## Drivers

1. Security, from principle 16: a permission only for a need, and a `stable` that keeps
   moving, security fixes included.
2. Durability, from ADR 0062: a release path that survives a change to a workflow.
3. Evidence before a change, from principle 15: a permission is not granted on a refusal
   no run has shown.

Constraints: only monadOS Release moves `stable`, as `monad-release` (ADR 0040, the user
decided); one GitHub App for each job that writes (ADR 0027, the user decided).

## Options

The options of proposal 2 of the report, with its scores out of 5:

| Option | Security | Durability | Evidence |
| --- | --- | --- | --- |
| Status quo: the Sunday run is the trial (A, 3.50) | no permission added, sure | if refused, an unwatched red, an immutable release out and `stable` behind for days, likely | answered after the release |
| B. Workflows write for `monad-release` now (3.40) | a stolen key could put any code on `stable`, by the path above, inferred | a release survives any change to a workflow, likely | none asked |
| C. Start monadOS Release by hand after the merge, watched; if refused, B (3.60) | ends in B | as B | answered after an immutable release |
| D. The owner probes now with a token that cannot write workflows; if refused, no Workflows write until a design binds the gates (4.40) | no permission granted, sure | a refusal is known before the release it would stop; until the design, `stable` stays behind after a change to a workflow | answered before the merge, by one write of the owner, likely the same as for the App |
| E. Move `stable` with `monad-deps`, which writes workflows (2.95) | the key of Renovate would move `stable`, sure | as B | none asked |
| F. The machines follow the tag of the release, not a branch (2.80) | a tag is a reference, with the same two permission sets, sure | ADR 0040 keeps `stable` a branch, sure | none asked |

## Decision

- Chosen: D. `monad-release` gets no Workflows permission, on the App or in the token of
  Publish, until a design binds the gates of `stable` to a source that a workflow on a
  side branch cannot produce. The owner probes, with a fine-grained token of one day,
  for this repository, with Contents write only, whether GitHub lets it fast-forward a
  branch past a change to a workflow; the steps are in
  `claude_docs/reports/reviews/2026-12-16-implementation-workflow-alignment.md`.
  Accepted: nothing changes. Refused: a design by `/progetta` at the full level comes
  first, before any permission (the user decided). Its candidates, named by the report
  and not weighed: a rule "Require deployments to succeed" on `stable`; a GitHub App
  that only writes checks, as the source of `monadOS Gate`; a check on each machine,
  before `nh os switch`, that `stable` is the commit of an attested release.
- Why it wins: on security and evidence, since no permission is granted and the answer
  comes before the release that would hit the refusal, with no red release and no
  immutable release left behind. It loses to B on durability: if GitHub refuses, `stable`
  stays behind after each change to a workflow until the design lands, accepted because
  B opens a path to `stable` for any code.
- Details: `claude_docs/topics/release.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | durability | the answer comes after an immutable release, with `stable` behind for days | no workflow had changed since `7e15659` |
| B | security | the path above, through `stable-branch`, which binds only the name of a check and its app | `stable-branch` bound its checks to a source that a side branch cannot produce |
| C | security | it ends in B | as B |
| E | security | the key of Renovate would move `stable`, against ADR 0027 and the bypass of `stable-branch-release` | the user merged the two Apps |
| F | durability | a tag takes the same two permission sets, and ADR 0040 keeps `stable` a branch | the machines had to follow a signed tag for another reason |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A fine-grained token in the hands of the owner | one day, one repository, Contents only, deleted after | `gh api user` with that token answers 401 after the delete |
| The probe differs from the App | both take the same two permission sets on the endpoint (`git.json`: `serverToServer` and `fineGrainedPat`) | a hope: no test proves it; if they differ, the next release shows it, and its `alert` opens an issue |
| The branch `probe` left behind | deleted by SSH as the last step | `gh api repos/andreaaazo/monad/branches/probe` answers 404 |
| Refused, `stable` stays behind after each change to a workflow | the design comes first, and each refused release opens an issue `red` | a hope until the design lands: nothing makes it come |

## Confirmation

- None by a machine: the permissions of the Apps are in no file (`gh api apps/<slug>`
  answers 404 for a private App), and the token of Publish asks only
  `permission-contents` and `permission-attestations`, which a reader sees in its diff.
  The probe answers once: its status and message go into `claude_docs/topics/release.md`.

## Critique

- `claude_docs/reports/reviews/2026-12-16-implementation-workflow-alignment.md`, section
  "Independent critique", at the full level.
- The strongest objection, important: the probe read any answer but 200 as a refusal,
  so a typo or a wrong token would send a false refusal to `/progetta`. It ended
  accepted: a control move where no workflow changes comes first, and only after its 200
  does a refusal count. The deadline was wrong too: the run of Sunday 2026-12-20 tries
  the move, merged or not; fixed here and in `claude_docs/topics/release.md`.
- `claude_docs/reports/reviews/2026-12-16-implementation-changes.md`, section
  "Independent critique", at the full level, on the line of the "Context" on
  `monad-bench`: its critic found the evidence and the reason it is no proof right.

## Consequences

- Until the probe answers, the run of Sunday 2026-12-20, past #80, may publish and stop
  before `stable`; its `alert` opens an issue.
- `monad-deps` still writes workflows and merges without a review (ADR 0027, the user
  decided), so a change that reaches `main` through it reaches `stable` too: I7 of ADR
  0101 names that condition.

## Revisit when

- The probe answers.
- A design binds the gates of `stable`.
