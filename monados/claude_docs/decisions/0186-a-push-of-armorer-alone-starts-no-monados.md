<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0186. A push that changes only armorer starts no monadOS

- Status: Accepted
- Date: 2026-12-31
- Area: `ci`, `release`
- Decided by: user

## Context

- monadOS ran after each merge, whatever changed (the user decided): no list to keep right. The user decided, 2026-12-31: a push of
  `../armorer/` alone starts none.
- Of the last 300 pushes that started monadOS, since 2026-12-22, 54 changed `../armorer/` alone: 23 ran whole, 504 to 535 machine
  minutes each (three measured), and 31 were cancelled in the queue.
- Analysis: `claude_docs/reports/devops/2026-12-30-the-runs-of-main-that-pile-up.md`, proposal 5. Two-way door.

## Drivers

1. Nothing untested reaches `stable`, from principle 11.
2. No machine repeats a run on the same machines, from principle 14.
3. The fewest parts, from principle 10.

## Options

| Option | Driver 1 | Driver 2 | Driver 3 |
| --- | --- | --- | --- |
| Status quo | holds | no: 23 whole runs in 9 days | nothing |
| A. `armorer/**` in `paths-ignore` | holds: with no run, `choose` passes the commit over (test) | yes | one line and its rule |
| B. `paths`, the folders monados reads | a folder forgotten starts nothing, in silence | yes, and more | a list to keep right |

## Decision

- Chosen: A. It wins on 2; it costs 3 one line.
- The commit left out is never released itself: `stable` wants `monadOS Gate` on it. The next push of anything else is tested
  whole, with it inside, and can be released.
- Details: `claude_docs/topics/release.md`, "monadOS".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | 2: it also tried a red by chance again, for free | the 23 runs | monados read `../armorer/` |
| B | 1 | what is not listed is not tested | the repository held many products |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A fault of `../armorer/` turns red the CI of a commit of monados, and a push of `../armorer/` alone cures it: neither has both gates, and `choose` says only that `stable` is up to date | the next push of anything else has both: Renovate made one on 16 of the last 17 days | `test_release.py`: `choose` takes neither |
| monados starts to read `../armorer/` | the next run reads it too: late, never released | `test_release.py` |
| The copy of the repository in the ISO passes 64 MiB by a push of `../armorer/`, 7 of its 20 MB | the next run is red, and names the largest folders | `installer/iso/repository-test.nix` |
| A push of over 3,000 files hides one of monados behind them, and starts none (`github/docs`) | the next run reads it; the largest push had 1,064 | a hope |

## Confirmation

- `../tools/maps` compares the whole trigger; `test_docs.py` breaks it four ways.
- `test_release.py`: with a newer commit that has no run of monadOS, `choose` takes the last one green in both.

## Critique

- Strongest objection: a commit whose CI is red by `../armorer/` alone, cured by a push of `../armorer/` alone, can no longer reach
  `stable`, nor can the cure (important). Accepted as a risk: none in 400 pushes; one like it, on 2026-12-26, was a red by
  chance, which "Re-run failed jobs" cures. "14 of 60" counted commits, not pushes (important): measured again.
