<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Renovate

In line with: e07aa6a

How Renovate keeps the dependencies up to date. A part of `claude_docs/topics/ci.md`.

## How it runs

- `.github/workflows/renovate.yml` runs at minute 41 of every hour (ADR 0069). The
  schedule of GitHub starts late or drops runs: from 12 to 15 December 2026 the cron
  twice a day started 4 runs of 9, 3 to 9 hours late. The concurrency group `monad-deps`
  keeps one run at a time.
- `prHourlyLimit` is 0. Its default, 2 pull requests an hour, counts the lock file
  maintenance too, and on 15 December it held `flake.lock` back by 2766 commits of
  nixpkgs. `prConcurrentLimit`, 10, stays.
- Renovate leaves the `go` line of a `go.mod` alone, its default: Go is pinned once, by
  mise, and the `go` line says the language, `go 1.27`. A rule that bumped it broke the
  group of 15 December: the `go.mod` asked 1.27.5 while mise pinned 1.27.4.
- It installs the mise that CI installs: `RENOVATE_CONSTRAINTS` comes from
  the root `scripts/ci/renovate-constraints`, which asks the version of
  the root `scripts/ci/install-mise`, with `--print-version`.
- After a tool update it relocks the root and every module with `mise lock --bump`
  (`postUpgradeTasks`, allowed by `RENOVATE_ALLOWED_COMMANDS` in the workflow). The root
  pins `task`, `gh` and `jq`; before the root was in the list, a new `task` would have
  left the root `mise.lock` stale and the group red. The workflow allows any module of
  `tools/` by its pattern (`tools/[a-z][a-z0-9-]*`), so a new module changes
  `renovate.json` and the root `mise.toml`, not the workflow.
- The engine is the image `renovate/renovate` of Docker Hub, pinned by tag and digest
  (ADR 0092). Renovate updates it like any image, with the release age of 7 days: its
  Docker datasource dates a release only on Docker Hub, from `tag_last_pushed`
  (`lib/modules/datasource/docker/index.ts` at 44.257.9), and with the default
  `minimumReleaseAgeBehaviour`, `timestamp-required`, an update without a date never
  ripens. So the image of `ghcr.io`, the default of the action, stayed on 44.257.9 from
  22 November to 16 December, while 45.38.0 was out. GitHub-hosted runners are not
  subject to the pull limits of Docker Hub (`github/docs`,
  `data/reusables/actions/jobs/dockerhub-ratelimit-ghr.md`). Its pull requests are in
  the group `renovate workflow`: CI lints the file on the pull request, but Renovate runs
  from it only once it is on `main`, so one that breaks is reverted.

## Open points

- Not yet seen on GitHub: the first pull request of Renovate 45 from Docker Hub.
