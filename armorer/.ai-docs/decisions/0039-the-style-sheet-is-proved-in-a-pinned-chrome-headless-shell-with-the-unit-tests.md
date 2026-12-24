<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0039. The style sheet is proved in a pinned Chrome headless shell, with the unit tests, and Renovate updates it with no release age

- Status: Accepted
- Date: 2026-12-23
- Area: `armorer`
- Decided by: user

## Context

- ADR 0025 asks the increment of the CSS for a test in each combination of the reader's choice and the preference of the system. Only a browser says which rule wins and what is drawn.
- A binary of others then runs on the machine of the user and in CI. The repository updates its tools by itself, 7 days after their release.
- The analysis: `.ai-docs/reports/designs/2026-12-23-css-and-json-outputs.md`, Choice 5.

## Drivers

1. The same browser everywhere, pinned by a hash (principles 5 and 6).
2. A fault seen before the push (principle 11).
3. Little to run and to keep (principles 10 and 14).

## Options

| Option | Pinned | Seen early | Cost |
| --- | --- | --- | --- |
| Status quo: no browser | — | no: ADR 0025 is not met | nothing |
| Chrome headless shell from Chrome for Testing, through mise, in `task test:unit` (chosen) | yes, by SHA-256 | yes, in 0.3 s | 126 MB to download, 282 MB on disk; one rule in Renovate |
| The same, only in a job of CI | yes | after the push | 13 to 26 s to set up a job, 58 to 94 with an empty cache, for a test of 0.3 s |
| Chromium from nixpkgs, by a `flake.lock` in `armorer/` | yes, with its libraries | yes | a flake, three scripts that learn it, nix to run the unit tests |
| The Chrome of the runner or of the machine | no | yes | nothing |

## Decision

- Chosen (the user decided): the second row. Renovate reads the Stable version of Chrome for Testing, with no release age for this tool alone, and merges it when CI is green.
- Chosen by the review: the browser has a pull request of its own, so one that fails holds back no other tool.
- Why it wins: it is the only one that is pinned, seen before the push and needs no new kind of tool. It loses to nixpkgs on the libraries, which come from the system: a missing one stops the browser with its name.
- Named as the user's decision: the better practice is to wait, as for the other tools. The list has no dates, so with the wait the update would stay pending for ever (tried with Renovate 44.257.9). The refresh of every `flake.lock` has the same exception.
- Details: `.ai-docs/code/scripts.md`, "The browser".

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Only in CI | driver 2 | the setup of a job, read in the last run on `main` | the test grew past a few seconds |
| nixpkgs | driver 3 | `../tools/checks/scripts/lock`, the form with a flake | the libraries of the system differed between machines |
| The Chrome of the runner | driver 1 | 159.0.8154.58 there, 159.0.8154.112 at the origin on 2026-12-23 | never: principle 6 |
| The dated list of Chrome releases | the update itself | 13 of its last 40 versions have no headless shell to download, and one of them would stop the update | each release had its download |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| The browser runs without its own sandbox, since Ubuntu blocks it for programs with no profile | it opens one local page of ours, with a profile that is deleted | traced on 2026-12-23: no network connection; no test repeats it |
| A later version calls the network | a switch that resolves no name | tried on this version; a call to a bare address is not stopped |
| A bad release arrives on its first day | the hash pins what CI ran; the merge asks a green CI | none: a hope for a release that is bad and still passes |

## Confirmation

- `mise.lock`: `task lock:check` fails when the lock and `mise.toml` differ. The test itself stops when the browser is missing.

## Critique

- `.ai-docs/reports/reviews/2026-12-23-design-css-and-json-outputs.md`. The strongest objection: with all the tools in one pull request, this browser could stop their updates. It ended in a pull request of its own.

## Consequences

- `task bootstrap` downloads the browser on every machine, and the cache of CI grows from 689 MiB by about 126.
- Four jobs of CI restore that cache, and only one starts the browser. Each update empties it, about once a week: about a minute more for each job, on the pull request and on `main`. The other tools already empty it more often.
- It is an exception to "every pin moves by Renovate, under one release age", invariant 3 of ADR 0023 of `../monados/claude_docs/decisions/`, which is the user's: on this tool, this ADR wins.
- The version "Chromium 159" of `.ai-docs/topics/design.md`, "What is supported", becomes the pinned one, with the increment.

## Revisit when

- Chrome for Testing publishes dates; the renders of the components need a browser too.
