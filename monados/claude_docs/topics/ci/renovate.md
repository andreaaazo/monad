<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Renovate

How Renovate keeps every pin of the repo up to date: `../.github/renovate.json` and
`../.github/workflows/renovate.yml`. A part of `claude_docs/topics/ci.md`.

## How it runs

- `renovate.yml` runs only on `main` of `andreaaazo/monad`: at minute 41 of every hour,
  Europe/Zurich, which GitHub starts late or drops ("Open points"), by hand, and after each
  merge of its own (the user decided, ADR 0053).
- On a push to `main` the `if` of its job skips one that `monad-deps[bot]` did not send, by
  `github.event.sender`: zizmor refuses `github.actor` (`bot-conditions`).
- The group `monad-deps` keeps one run at a time, with `queue: max`, or a run to skip would
  replace one that waits. `tools/maps` holds the triggers, the group and the whole
  job, but its name, runner, timeout and versions.
- Rejected: the hosted app of Mend, which runs only "a limited set of approved
  `postUpgradeTasks` commands", so `mise lock --bump` would likely fail, and gives a third
  party write access to the repo.
- It acts with the token of `monad-deps`, from the environment of the same name
  (`claude_docs/topics/ci/github.md`). The variable `RENOVATE_LIVE` turns the dry run off;
  it is `true` in `../.github/settings.json`.
- The engine is the image `renovate/renovate` of Docker Hub, pinned by tag and digest.
  Renovate updates it as any image, after 7 days: its Docker
  datasource dates a release only on Docker Hub, from `tag_last_pushed`
  (`lib/modules/datasource/docker/index.ts` at 44.257.9), and with the default
  `minimumReleaseAgeBehaviour`, `timestamp-required`, an update without a date, as on
  `ghcr.io`, the default of the action, never ripens. Runners of GitHub are not subject to
  the pull limits of Docker Hub (`data/reusables/actions/jobs/dockerhub-ratelimit-ghr.md`
  of `github/docs`). Rejected: `minimumReleaseAgeBehaviour: timestamp-optional`, which
  lifts the release age on the dependency that holds `workflows: write`; the input
  `renovate-version` alone, from `ghcr.io` with no digest.

## What it proposes

- `config:best-practices`, with the managers `github-actions`, `gomod`, `mise`, `nix`
  and five of its own (`customManagers`): the version and sha256 of mise in
  `../scripts/ci/install-mise`, the version of Biome in the `$schema` of its
  configuration, and three that the manager `mise` leaves alone: in
  `../tools/checks/mise.toml` the schemas of mise and Ruff and the commit of the fork of
  statix, in `../armorer/mise.toml` the browser that tests its style sheet. Its versions
  come from a list of Google (`customDatasources`), Stable of Chrome for Testing.
- It waits 7 days before a new version of a tool or an action. The lock file
  maintenance of the flakes runs at every run: `nixos-unstable` is already
  tested. The `mise.lock` files need none: every tool update relocks them.
- That browser has no wait either: an exception to invariant 3 of ADR 0023 (the user
  decided on 2026-12-23). Its list has no dates, so with a release age its update stays
  pending for ever (tried with 44.257.9).
- `prHourlyLimit` is 0: its default, 2 an hour, counts the lock file maintenance too, and
  held `flake.lock` back. `prConcurrentLimit`, 10 by default, stays as the brake; the
  groups keep the branches to six or seven.
- Five groups: every tool in one pull request, majors included; that browser apart, so
  that its red holds back no other tool, and the library that drives it, `chromedp`, apart
  too, since it is before version 1; the actions apart, since they change CI
  itself; `renovate.yml` apart, since CI lints that file on the pull request but Renovate
  runs from it only on `main`, at once, so one that breaks is reverted.
- Of a `go.mod` it proposes the modules that our code imports. One marked `// indirect` is
  never proposed: it moves when a module that asks for it does (seen on the Dependency
  Dashboard on 2026-12-29). `cdproto`, the types of the protocol of `chromedp`, comes out
  almost every day: it is off, and moves with `chromedp`, since an update runs
  `go get -t ./...` (`lib/modules/manager/gomod/artifacts.ts` at 44.257.9; the same command
  took it to the version that a newer `chromedp` asks for, tried in a copy).
- It leaves the `go` line of a `go.mod` alone, its default: Go is
  pinned once, by mise, and the `go` line says the language, `go 1.27`; bumped, it can ask
  a newer Go than mise pins.
  Rejected: one group for both, two places for one version.
- Its commits are `chore(deps): …`, with the label `dependencies`, by which the notes of a
  release group them (`claude_docs/topics/release.md`).

## How it merges

- Each pull request merges by itself once CI passes, by the auto-merge of GitHub, as
  `monad-deps`, which the ruleset `main-branch-review` exempts from the review of the
  owner; the ruleset `main-branch` requires the checks, so Renovate skips its own
  (`ignoreTests`). Each merge puts the others behind `main`, and the run it starts rebases
  them; after any other merge they wait for the next.
- After a tool or mise moves it relocks the root and every module with `mise lock --bump`
  (`postUpgradeTasks`, allowed by `RENOVATE_ALLOWED_COMMANDS` in the workflow), with the
  `uv` that mise needs for the PyPI tools. `../tools/maps/templates/relock.tmpl` fails on
  the root or a module left out; of the globs it reads only `*` inside a folder and a
  final `/**`. The workflow allows any module of `../tools/` by its pattern,
  `tools/[a-z][a-z0-9-]*`, so a new one there leaves the workflow alone; one of the root,
  as armorer, is allowed by its name, also in `workflows.tmpl` beside `relock.tmpl`.
- It locks with the mise that CI installs: `RENOVATE_CONSTRAINTS` comes from
  `../scripts/ci/renovate-constraints`, which asks `install-mise --print-version`.

## Open points

- Not yet seen: the relock in the pull requests of the browser, `renovate/test-browser`, and
  of the schemas. Dry runs gave both branches.
- Not yet seen: the `sender` of an auto-merge. Were it `ghost`, as GitHub allows,
  `gh run list --workflow renovate.yml --event push` would show every run `skipped`.
- From 17 to 22 December 2026 GitHub started the hourly cron 5.4 hours apart on average. Over
  3, the next step is a systemd timer on the homelab: no such machine yet.
- When a PyPI tool moves, `renovate/artifacts` is red: Renovate's own `mise lock` runs
  before `postUpgradeTasks` installs `uv` and relocks. No ruleset requires it (#167).
- Renovate 45 is not yet proposed: on 2026-12-18 issue #5 holds it as pending, though 45.15.x
  was older than 7 days. Whether Docker Hub dates a tag pushed again as new: not verified.
- #335 waits for `nixos-unstable` with NixOS/nixpkgs#607347. The manager session looks each
  day: red on 2026-12-30, or a grave fix before, starts action 3 of
  `claude_docs/reports/incidents/2026-12-26-ci-red-on-pr-335.md`.
