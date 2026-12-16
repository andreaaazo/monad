<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0069. Renovate leaves the `go` line of a `go.mod` alone, opens pull requests without an hourly limit, and runs every hour

- Status: Accepted
- Date: 2026-12-16
- Area: `ci`
- Decided by: Claude, approved by user

## Context

The audit of 2026-12-16 found Renovate stuck in three ways at once:

- Pull request 79 had been red since 15 December, 07:03 UTC: a rule with
  `rangeStrategy: bump` for the depType `golang` raised the `go` line of
  `tools/monad-yamlfmt/go.mod` to 1.27.5, but not the Go that `tools/monad-yamlfmt/mise.toml`
  pins (1.27.4, with `GOTOOLCHAIN=local`). The two use different datasources, so with
  `minimumReleaseAge` and `internalChecksFilter: strict` one can enter the group before
  the other. The Renovate documentation of the gomod manager (44.257.9 and `main`, read on
  2026-12-16) says its default is "not to propose upgrades" of that line.
- The lock file maintenance was "Rate-Limited" on the dashboard: `prHourlyLimit` is 2 by
  default (`lib/config/options/index.ts` at 44.257.9) and counts it too. nixpkgs stayed at
  9 December while `nixos-unstable` was 2766 commits ahead.
- The cron `41 10,22 * * *` started 4 of 9 runs from 12 to 15 December, 3 to 9 hours
  late; GitHub says a `schedule` "can be delayed" and that queued jobs "may be dropped".

## Decision

- The two rules on the `go` line of a `go.mod` are gone: Renovate keeps its default. Go is
  pinned once, by mise; the `go` line says the language, `go 1.27` in both modules.
- `prHourlyLimit: 0`. The grouping keeps the branches to four or five, and
  `prConcurrentLimit` stays as the brake.
- `.github/workflows/renovate.yml` runs at minute 41 of every hour, so a run that GitHub
  drops costs an hour, not half a day. The concurrency group `monad-deps` keeps one run at
  a time. It also sets `defaults.run.shell`, as ADR 0062 asks of every workflow.
- Details: `claude_docs/topics/ci.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Keep it as it is | the tools, nixpkgs and the security fixes reach `main` days late |
| Group the `go` of mise and of gomod with `matchDepNames`, and keep the bump | two places for one version again, with datasources that can still drift apart |
| The hosted app of Mend instead of the workflow | it runs only "a limited set of approved `postUpgradeTasks` commands", so `mise lock --bump` would likely fail; and a third party gets write access |

## Consequences

- About 24 runs of Renovate a day instead of 2, free for a public repository. The rate
  limit of the GitHub App is not verified.
- A pull request that falls behind `main` is rebased within the hour.

## Revisit when

- Hourly runs still leave gaps over 3 hours, or Renovate hits the limits of the API: then
  Renovate moves to the homelab, on a systemd timer.
