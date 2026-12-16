<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0094. A job that writes or holds a key reads no cache

- Status: Accepted
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

`.github/actions/setup` restores the cache of mise in every job that calls it, and saves
it from any job on `main` (ADR 0075). So the job ISO, which signs the attestation with
`id-token: write`, and the job that moves `stable` with the key of `monad-release` ran
tools that any earlier job on `main` could have planted. Since September 2026 GitHub has
`cache-mode`, at the level of a workflow or a job, enforced "with scoped cache tokens"
(`github/docs`, `content/actions/reference/workflows-and-actions/workflow-syntax.md` and
`data/features/actions-cache-mode.yml`, read on 2026-12-16). The analysis:
`claude_docs/reports/devops/2026-12-16-all.md`, proposal 3.

## Drivers

1. Security, from principle 16: a credential that signs or publishes never runs a tool
   another job left behind.
2. Declarative, from principle 8: the native control of GitHub, not logic in YAML.
3. Feedback speed, from principle 14: a pull request keeps its cache.

## Options

| Option | Security | Declarative | Feedback speed |
| --- | --- | --- | --- |
| Status quo | the cache reaches the signing and publishing jobs, sure | yes | 20 seconds of setup, sure |
| `cache-mode: none` on each job with an environment or a permission `write` | GitHub gives their token no cache, sure (`dependency-caching.md`, "Controlling cache access with `cache-mode`") | yes | about 50 seconds more in those jobs only, none on the critical path |
| An input `cache: false` of the setup action, read by an `if:` | the token could still reach the cache | logic in YAML | as the chosen one |
| A separate cache key for each job | `main` still writes every key | yes | as the status quo |
| No cache at all | yes | yes | about 50 seconds more on every job of every pull request |

## Decision

- Chosen: `cache-mode: none` on the job ISO, the job `propose` of the benchmarks and every
  `alert`, and on the whole of monadOS Release, Renovate and Settings. `tools/maps` fails
  when a job with an environment, a permission `write` or a secret (`secrets` and `.`,
  `[`, `)` or `}`, in the job or in the `env` of its workflow) lacks it (ADR 0101, I5).
- Why it wins: it ties "No cache at all" on security and keeps the cache where no
  credential is worth stealing. It loses about 50 seconds in the ISO job, which is not
  the critical path (31 minutes against the 39 of the benchmark of the disks), and once
  a week in monadOS Release.
- Details: `claude_docs/topics/ci.md`, "The jobs".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | security | the threat model of the report, row B | the jobs that sign had no setup |
| An input of the setup action | security, declarative | an `if:` skips a step, the token keeps its access | GitHub had no `cache-mode` |
| A key for each job | security | the save runs on `main` for every job (`.github/actions/setup/action.yml`) | keys were written by one job only |
| No cache at all | feedback speed | a cold setup is about 70 seconds against 20 (ADR 0075) | pull requests ran no setup |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| `actions/cache` v6.1.0 does not read the mode: the refused restore and save | it logs them as warnings and goes on (`dist/restore-only/index.js` at its commit: "Failed to restore"; `@actions/cache` 6.1.0 notes: "cache write denied") | the first run of the job ISO; `@actions/cache` 6.2.0 reads `ACTIONS_CACHE_MODE` and skips both (its `RELEASES.md`), and Renovate brings it with the next release of `actions/cache` |
| actionlint 1.7.12 does not know the key | a scoped ignore in `tools/checks/config/github/actionlint.yaml` | `task check` passes with it, fails without it |
| A new job that writes forgets it | `tools/maps` | seen to fail without it on the job ISO and on Settings, and on a job of CI that names a secret, on 2026-12-16 |

## Confirmation

- `task check`: `tools/maps/templates/workflows.tmpl` fails on a job with an
  environment, a permission `write` or a secret in its text or in the `env` of its
  workflow whose `cache-mode` is not `none`.

## Critique

- `claude_docs/reports/reviews/2026-12-16-chore-claude-docs-and-skills.md`, the review of
  `e81ae00` at the full level, with two critics. The strongest objection, finding 7,
  important: each `alert`, under `cache-mode: none`, installed every pinned tool of the
  repo cold to run one `gh`, so an install that failed, the red it reports, stopped it
  too. It ended accepted: the setup action has the input `modules`, each `alert` asks
  `modules: false`, and `tools/maps` fails without it. Finding 14, minor: the rule saw
  environments and permissions, not a secret named outside them; it counts a secret now,
  and the critic of
  `claude_docs/reports/reviews/2026-12-16-implementation-chore-claude-docs-and-skills.md`
  found `secrets['X']`, `toJSON(secrets)` and the `env` of a workflow missed, which it
  sees since.

## Consequences

- Those jobs install the pinned tools cold, and log two warnings until `actions/cache`
  reads the mode.

## Revisit when

- `actions/cache` ships `@actions/cache` 6.2.0 or later: the warnings end.
