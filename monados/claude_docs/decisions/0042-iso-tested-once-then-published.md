<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0042. An ISO is tested once, then published by monadOS Release

- Status: Superseded by 0073
- Date: 2026-12-14
- Area: `release`
- Decided by: user

## Context

The same commit holds the same versions, so a second test before publishing would only
add the chance of a red by accident.

## Decision

- monadOS tests every commit that reaches `main` and keeps its ISO; monadOS Release runs
  no test and publishes a green commit with the very ISO that was installed in the test
  (the user decided).
- The tag and the ISO are named after the date and the commit; the signature is the one
  GitHub makes for an immutable release.
- `release:publish` stops without `GH_TOKEN`, so the PC never publishes (the user
  decided).
- Details: `claude_docs/topics/release.md`.

## Rejected

| Option | Why not |
| --- | --- |
| A `release` that runs `release:build` and `release:publish` | from the PC it would publish an ISO that nobody has installed; it is for CI, after the tests |
| `release-please` or `semantic-release` | they compute a version such as `v1.2.0`, for a program that others depend on; the date and the commit say more about an ISO |
| `actions/attest` for the ISO | GitHub already signs an immutable release, without one more action and permission |
| A key of ours to sign the ISO | a secret to keep, to renew and to lose |
| The jobs of monadOS Release inside monadOS | one workflow would do two things, with some jobs skipped at every run, and a release would wait in line with the tests of the merges, which can take its place |
