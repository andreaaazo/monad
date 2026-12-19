<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0018. A workflow of its own takes the token of the release at each merge that changes the workflow of the release, and publishes nothing

- Status: Accepted
- Date: 2026-12-19
- Area: `ci`
- Decided by: user

## Context

On 2026-12-19 monadOS Release went red: Publish asked `attestations: read` since #98, and
the installation of `monad-release` had never accepted it. Only a token asked with the key
of the App shows that, and the only job with that key also publishes an immutable release.
So the fault waited two days for a release. The user chose a job that takes the token at
each merge that changes `monados-release.yml`, and publishes nothing
(`claude_docs/reports/incidents/2026-12-19-github-refused-the-token-of-monados-release.md`,
"To decide"). Where it lives was asked apart, on the options below: the user chose
"Workflow a parte (Recommended)", on 2026-12-19.

`github/docs` is read at `92b5c4d58ad6`, and `create-github-app-token` at `f418cff399f7`
(v3.4.0), on 2026-12-19.

## Drivers

1. No release by accident, from principle 17: a release is one-way, so nothing but a
   schedule or the owner may start one.
2. The fault is seen at the merge that brings it, from principle 11 and from "loud", an
   invariant of `claude_docs/topics/ci.md`.
3. Single source of truth, from principle 9: the permissions asked live in one place, or a
   check compares the copies.
4. Essential, from principle 10: few files, few jobs beside the key.

Constraint, a choice of the user: one GitHub App for each job that writes, its key in an
environment that only `main` may use (`claude_docs/topics/ci.md`).

## Options

| Option | 1. No release by accident | 2. Seen at the merge | 3. One source | 4. Essential |
| --- | --- | --- | --- | --- |
| Status quo: the next release is the probe | yes, verified | no: two days on 2026-12-17, verified | one step, verified | nothing to keep |
| A. A workflow of its own, `monados-release-token.yml` | by construction: `monados-release.yml` starts on no push, and the new workflow holds no step that publishes; `tools/maps` holds both (reproduced) | yes (documented; seen first at the merge that adds it) | two steps, held equal by `tools/maps` (reproduced) | one file, with its `alert` |
| B. A job in `monados-release.yml`, which also starts on a push | by a condition on Choose, which `tools/maps` could hold too: were both lost, each merge that changes the file would publish the last green commit (inferred). A push that waits in the group of the workflow also cancels a release that waits there, unless `queue: max` (`actions-group-concurrency.md:3,17-18`, verified) | as A | better than A: a YAML anchor writes the permissions once (`reusing-workflow-configurations.md`, "YAML anchors and aliases"); monad-yamlfmt and yamllint accept it (tried), actionlint and zizmor not tried | one job, no new file |
| C. A job in `settings.yml` | by construction | each morning too, whatever changed: a push cannot tell which path started it without a script (inferred) | as A | one job, the key out each day |
| D. A read of the installation, `GET /repos/{owner}/{repo}/installation` | by construction | as A | a list of permissions compared by our code | our own code signs with the key of the App, where the action does it (`apps.json`, verified) |

## Decision

- Chosen: A. The job has one step, the one of Publish, so a merge asks GitHub exactly what
  the release will ask. `tools/maps` compares each part whole with what it must be: the
  trigger, the jobs, the keys of the job and its `if`, the step but for its `id`, the
  environment, and what starts `monados-release.yml`.
- Why it wins: on driver 1, over B. A guard lost in A costs a late alarm; lost in B, an
  immutable release that nobody asked for. It also leaves `monados-release.yml` untouched,
  so the release that just worked stays as it was. It loses to B on driver 3, a copy held
  equal by a check where an anchor needs none, and on driver 4, by one file of 67 lines,
  27 of them the `alert` that each workflow has: accepted, since neither can publish.
- Details: `claude_docs/topics/release.md`, "monadOS Release".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 2 | run 50419579265, two days after #98 | no permission of the App ever changed again |
| B | driver 1 | one `if`, and the rule that holds it, between a push and an immutable release | a release were a two-way door |
| C | driver 4 | the key of the release would run each morning for a fault that only a change brings | the permissions on GitHub changed with no merge |
| D | driver 4 | code of ours beside the key, for what one action does | the action stopped failing on a permission it cannot get |
| A start by hand beside the push | driver 4: the probe the user approved starts only at a merge | "Re-run all jobs" starts the last run again, for 30 days (`re-run-workflows-and-jobs.md:4`) | the key were renewed often, past those 30 days |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A second job beside the key that moves `stable` | no checkout, no setup and no code of ours: the one action that Publish already runs beside it, which revokes the token when the job ends, and only warns when it cannot (`lib/post.js`); it expires after an hour (`README.md:16`) | `tools/maps` fails on a second step or job; the log says "Token revoked", as in run 50422299203 |
| The probe asks other permissions than the release, or with another key | the steps and the environments are compared whole | `docs:check` of `tools/maps` goes red, tried on a permission more, one less, another version and another environment |
| A red nobody sees | its `alert` opens an issue | the same script opened #124 on 2026-12-19; the one of this workflow is not seen yet |
| The key renewed, or a permission taken away, with no merge | "Re-run all jobs" on the last run | a hope: the owner has to think of it; the next release shows it |

## Confirmation

- `docs:check` of `tools/maps`, in the fast checks and so in the job Checks of CI, fails
  when the workflow is gone, its trigger, its jobs, the keys of its job, its step or its
  environment are not what they must be, or `monados-release.yml` starts on anything but
  its schedule or by hand. The run of monadOS Release Token confirms the rest, at each such
  merge.

## Critique

- `claude_docs/reports/reviews/2026-12-19-implementation-github-refused-the-token-of-monados-release.md`,
  "Independent critique", at the full level. The strongest objection, its finding 3: driver
  1, the one that decides, had no check, and a second job that publishes, or a push added
  to `monados-release.yml`, stayed green. Accepted: both turn `tools/maps` red now.

## Consequences

- An update of `create-github-app-token` or of `checkout` by Renovate changes
  `monados-release.yml`, so the probe also tries each new version with the key, before a
  release needs it.
- A permission asked in a pull request turns the probe red after the merge, until the owner
  accepts it: so it is accepted first, and the probe is its proof.

## Revisit when

- GitHub lets the login of the owner read the permissions of an installation of a private
  App: `../scripts/settings` would compare them, with no job beside the key.
