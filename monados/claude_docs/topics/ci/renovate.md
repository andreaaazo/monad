<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Renovate

How Renovate keeps every pin of the repo up to date: `../.github/renovate.json` and
`../.github/workflows/renovate.yml`. A part of `claude_docs/topics/ci.md`.

## How it runs

- `renovate.yml` runs at minute 41 of every hour, Europe/Zurich, and by hand, only on
  `main` of `andreaaazo/monad`. The schedule of GitHub starts late or
  drops runs: from 12 to 15 December 2026 a cron of twice a day started 4 runs of 9, 3 to 9
  hours late. So a run that GitHub drops costs an hour, not half a day. The concurrency
  group `monad-deps` keeps one run at a time.
- Rejected: the hosted app of Mend, which runs only "a limited set of approved
  `postUpgradeTasks` commands", so `mise lock --bump` would likely fail, and gives a third
  party write access to the repo.
- It acts with the token of `monad-deps`, from the environment of the same name
  (`claude_docs/topics/ci/github.md`). The variable `RENOVATE_LIVE` turns the dry run off;
  it is `true` in `../.github/settings.json`.
- The engine is the image `renovate/renovate` of Docker Hub, pinned by tag and digest.
  Renovate updates it as any image, with the release age of 7 days: its Docker
  datasource dates a release only on Docker Hub, from `tag_last_pushed`
  (`lib/modules/datasource/docker/index.ts` at 44.257.9), and with the default
  `minimumReleaseAgeBehaviour`, `timestamp-required`, an update without a date never
  ripens. So the image of `ghcr.io`, the default of the action, stayed on 44.257.9 from
  22 November to 16 December, while 45.38.0 was out. Runners of GitHub are not subject to
  the pull limits of Docker Hub (`data/reusables/actions/jobs/dockerhub-ratelimit-ghr.md`
  of `github/docs`). Rejected: `minimumReleaseAgeBehaviour: timestamp-optional`, which
  lifts the release age on the dependency that holds `workflows: write`; the
  `renovate-version` input alone, which still pulls from `ghcr.io`, with no digest.

## What it proposes

- `config:best-practices`, with the managers `github-actions`, `gomod`, `mise`, `nix`
  and three of its own (`customManagers`): the version and sha256 of mise in
  `../scripts/ci/install-mise`, the version of Biome in the `$schema` of its
  configuration, and the commit of the fork of statix in `../tools/checks/mise.toml`,
  which the manager `mise` leaves alone.
- It waits 7 days before it takes a new version of a tool or of an action. The lock file
  maintenance of the flakes waits for nothing and runs at every run: `nixos-unstable` is
  already tested. The `mise.lock` files need none: every tool update relocks them.
- `prHourlyLimit` is 0: its default, 2 pull requests an hour, counts
  the lock file maintenance too, and on 15 December it held `flake.lock` back by 2766
  commits of nixpkgs. `prConcurrentLimit`, 10 by default, stays as the brake; the groups
  keep the branches to four or five.
- Three groups: every tool in one pull request, majors included; the actions apart, since
  they change CI itself; `renovate.yml` apart, since CI lints that file on the pull request
  but Renovate runs from it only once it is on `main`, so one that breaks is reverted.
- It leaves the `go` line of a `go.mod` alone, its default: Go is
  pinned once, by mise, and the `go` line says the language, `go 1.27`. A rule that bumped
  it broke the group of 15 December: the `go.mod` asked 1.27.5 while mise pinned 1.27.4.
  Rejected: grouping the `go` of mise and of gomod, two places for one version again.
- Its commits are `chore(deps): …`, which the commit lint accepts, and carry the label
  `dependencies`, by which the notes of a release group them
  (`claude_docs/topics/release.md`).

## How it merges

- Each pull request merges by itself once CI passes, by the auto-merge of GitHub, as
  `monad-deps`, which the ruleset `main-branch-review` exempts from the review of the
  owner; the ruleset `main-branch` requires the checks, so Renovate skips its own
  (`ignoreTests`). A pull request that falls behind `main` is rebased at the next run.
- After a tool update it relocks the root and every module with `mise lock --bump`
  (`postUpgradeTasks`, allowed by `RENOVATE_ALLOWED_COMMANDS` in the workflow), with the
  `uv` that mise needs for the PyPI tools. The root pins `task`, `gh` and `jq`; without it
  in the list, a new `task` would leave the root `mise.lock` stale and the group red. The
  workflow allows any module of `../tools/` by its pattern, `tools/[a-z][a-z0-9-]*`, so a
  new module changes `renovate.json` and the root `mise.toml`, not the workflow.
- It locks with the mise that CI installs: `RENOVATE_CONSTRAINTS` comes from
  `../scripts/ci/renovate-constraints`, which asks `install-mise --print-version`.

## Open points

- The hourly cron reached `main` on 2026-12-17 at 01:07 UTC; by 2026-12-18 at 05:51 UTC
  GitHub had started 5 runs in 29 hours, 3.9 to 7.6 hours apart (`gh run list`,
  2026-12-18). The choice named this condition, gaps over 3 hours, as the one to weigh
  again, and named its next step: Renovate on the homelab, on a systemd timer. Not
  proposed yet.
- Renovate 45 is not yet proposed: on 2026-12-18 the Dependency Dashboard (issue #5)
  lists `renovate/renovate` 44.257.9 to 45.41.3 under "Pending Status Checks", with no
  branch. The releases 45.15.x of 4 December are older than 7 days on GitHub; whether
  Docker Hub dates their tags later, as a tag pushed again looks new, the risk this choice
  accepted, is not verified.
- The group of the tools, #79, is red since 2026-12-17 in Checks, at `monados:go:check`:
  golangci-lint 2.16.0 brings gosec v2.30.0, which reads a named constant as a mode and
  finds `publicFolder`, 0o755, in `keepLog` of the installer (G301). One red update holds
  back every tool of the group. The fix writes that log at the root of the persistence
  slice and creates no folder (the user decided, ADR 0011). It passes golangci-lint 2.15.0
  and 2.16.0, so it went to `main` first, in #121 on 2026-12-19, with the alert, issue
  #102, closed by hand. Renovate rebases #79 at its next run. #79 green after the rebase
  shows the rest: its run stopped at `monados:go:check`, so `monados:docs:check` and
  `monados:flake:check` have not run with its tools. The Go 1.27.5 it brings has built the
  YAML formatter and passed its `go:check` there (run 50401390108).
