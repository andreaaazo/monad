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
  `postUpgradeTasks` commands", and gives a third party write access to the repo.
- It acts with the token of `monad-deps`, from the environment of the same name
  (`claude_docs/topics/ci/github.md`). The variable `RENOVATE_LIVE` turns the dry run off;
  it is `true` in `../.github/settings.json`.
- The engine is the image `renovate/renovate` of Docker Hub, pinned by tag and digest, and
  updated after 7 days: its datasource dates a tag only there, from `tag_last_pushed`
  (`lib/modules/datasource/docker/index.ts` at 44.257.9), and by the default
  `timestamp-required` one without a date, as on `ghcr.io`, the default of the action, never
  ripens. Runners of GitHub have no pull limit there
  (`data/reusables/actions/jobs/dockerhub-ratelimit-ghr.md` of `github/docs`). Rejected:
  `timestamp-optional`, which lifts the release age on what holds `workflows: write`; the
  input `renovate-version` alone, from `ghcr.io` with no digest.

## What it proposes

- `config:best-practices`, with the managers `github-actions`, `gomod`, `mise`, `nix`
  and four of its own (`customManagers`): the version and sha256 of mise in
  `../scripts/ci/install-mise`, the version of Biome in the `$schema` of its
  configuration, and two that the manager `mise` leaves alone: in
  `../tools/checks/mise.toml` the schemas of mise and Ruff, in `../armorer/mise.toml` the
  browser that tests its style sheet. Its versions
  come from the Stable of Chrome for Testing (`customDatasources`).
- It waits 7 days before a new version of a tool or an action. The `mise.lock` files need
  no refresh: every tool update relocks them.
- That browser has no wait either: an exception to invariant 3 of ADR 0023 (the user
  decided on 2026-12-23). Its list has no dates, so with a release age its update stays
  pending for ever (tried with 44.257.9).
- `prHourlyLimit` is 0: its default, 2 an hour, counts the lock file maintenance too, and
  held `flake.lock` back. `prConcurrentLimit`, 10 by default, stays as the brake; the
  groups keep the branches to six or seven.
- Five groups: every tool in one pull request, majors included; that browser apart, so
  that its red holds back no other tool, and the library that drives it, `chromedp`, apart
  too, since it is before version 1; the actions apart, since they change CI
  itself; `renovate.yml` apart, since only `main` runs it, so one that breaks is reverted.
- Of a `go.mod` it proposes the modules that our code imports. One marked `// indirect` is
  never proposed: it moves when a module that asks for it does (seen on
  2026-12-29). `cdproto`, the types of the protocol of `chromedp`, comes out
  almost every day: it is off, and moves with `chromedp`, since an update runs
  `go get -t ./...` (`lib/modules/manager/gomod/artifacts.ts` at 44.257.9; tried in a
  copy).
- It leaves the `go` line of a `go.mod` alone, its default: it says the language, `go 1.27`;
  bumped, it can ask a newer Go than mise, its one pin.
- Its commits are `chore(deps): …`, with the label `dependencies`, by which the notes of a
  release group them (`claude_docs/topics/release.md`).

## The flakes

- At every run it refreshes `../tools/checks/flake.lock`, whose one input is nixpkgs, with no
  release age: Hydra built its channel (ADR 0251). When that moves, `scripts/update` moves
  `flake.lock`: nixpkgs too, each other input to its head of 7 days before, by the pushes that
  GitHub dated.
- Renovate never writes `flake.lock` (`enabled: false`): it takes each head, and commits it even
  when a later command fails or puts it back (trial, its code).
- The container has no pinned Nix: the script runs Renovate's. It asks GitHub with the
  `GITHUB_TOKEN`: with none, 60 requests an hour.
- When an age is not read nothing moves, a comment says why, and Checks is red, since
  `../tools/checks` has the newer nixpkgs: `alert` opens its issue.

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
  of the schemas (dry runs gave both branches); `scripts/update` in the container.
- From 17 to 22 December 2026 GitHub started the hourly cron 5.4 hours apart on average. Over
  3, the next step is a systemd timer on the homelab: no such machine yet.
- When a PyPI tool moves, `renovate/artifacts` is red: Renovate's own `mise lock` runs
  before `postUpgradeTasks` installs `uv` and relocks. No ruleset requires it (#167).
- Renovate 45 is not yet proposed: issue #5 held it on 2026-12-18, when 45.15.x was older
  than 7 days, and on 2027-01-01. Whether Docker Hub dates a tag pushed again as new: not verified.
