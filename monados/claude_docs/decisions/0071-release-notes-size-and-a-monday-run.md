<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0071. The release notes leave out the benchmarks and group the dependencies, the size of the ISO is shown, and monadOS Release runs again on Monday

- Status: Accepted
- Date: 2026-12-16
- Area: `release`
- Decided by: Claude, approved by user

## Context

The first release, of 14 December, listed about 50 pull requests, among them every
update of the dependencies and of a benchmark. The ISO had 2,061,582,336 bytes: 82 MiB
under the limit of GitHub for a file of a release, and nobody saw the margin shrink. The
schedule of GitHub starts late or drops runs, as Renovate showed, and a release missed on
Sunday waits a week.

## Decision

- `.github/release.yml`, the native configuration of the notes GitHub generates, leaves
  out the pull requests of `monad-bench[bot]` and groups those with the label
  `dependencies`, which Renovate sets, apart from the rest.
- `release:build` ends with a line that gives the size of the ISO and its margin; the job
  ISO of monadOS writes it in the summary of the run. The notes of a release say how
  large a USB stick must be.
- monadOS Release runs also on Monday at 08:17: when `stable` is already on the last
  green commit, it does nothing. The weekly cadence of ADR 0041 stays.
- Details: `claude_docs/topics/release.md`.

## Rejected

| Option | Why not |
| --- | --- |
| Keep it as it is | unreadable notes, and a margin nobody sees |
| Notes written by `release/publish` from `git log` | new code in a long script, where the native file does it |
| git-cliff or release-please | one more tool; release-please is already rejected by ADR 0042 |

## Consequences

- Sometimes two releases in 12 hours, when a commit turns green on Monday morning.
- The login of the bot is written as GitHub shows it in the notes, `monad-bench[bot]`;
  that the exclusion matches it is seen at the next release.

## Revisit when

- The notes stay hard to read because the type of a commit matters more than its author.
