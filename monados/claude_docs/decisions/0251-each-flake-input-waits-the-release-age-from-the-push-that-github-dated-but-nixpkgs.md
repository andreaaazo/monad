<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0251. Each flake input waits the release age from the push that GitHub dated, but nixpkgs

- Status: Accepted
- Date: 2027-01-01
- Area: `ci`
- Decided by: the session `manager-monados`, by delegation of the user

## Context

Invariant 3 of ADR 0023, the user's, wants every pin under one release age. Renovate merged the heads of five inputs,
home-manager 0.4 hours old; they run as root. The manager session decided seven days.

## Drivers

1. A stolen commit can be found before it runs (principle 16).
2. A fix of security is not late for nothing.
3. What fails moves nothing, and says so (principle 11).

## Options

| Option | 1. Found | 2. Fixes | 3. Fails closed |
| --- | --- | --- | --- |
| Status quo | no | at once | yes |
| A. The age from the push; nixpkgs exempt | 7 days, by a date no author writes | nixpkgs at once | yes: Renovate never writes that lock |
| B. From the date of the commit | no: its author's; sops-nix pushed one 294 hours old | as A | as A |
| C. A, over the lock that Renovate wrote | as A | as A | no: it commits the heads if the script fails or changes nothing (trial) |
| D. A, for nixpkgs too | 7 days | each a week late | as A |

## Decision

- Chosen: A. It wins on 1 over B and the status quo, on 2 over D, on 3 over C.
- An input goes to what the branch that `flake.nix` names held when the `minimumReleaseAge` of `../.github/renovate.json`
  ended, by the `activity` of its repository, if that follows the locked commit, is still there, and nothing was reverted
  since.
- nixpkgs has none: the bot of NixOS moves its channel once Hydra built it, 11 hours after the commit or more.
- The lock moves with the nixpkgs of `../tools/checks/flake.lock`, every 2 days at the median, unless its pull request is red.
- `task update -- <input>` takes the newest, and says that no age was held; the title of the pull request says why.
- Details: `claude_docs/topics/ci/renovate.md`.

## Rejected

| Option | Loses on | Would win if |
| --- | --- | --- |
| Status quo | 1 | each had a channel |
| B | 1 | GitHub dated no push |
| C | 3 | `execute-post-upgrade-commands.ts` (44.257.9) read again a file put back |
| D | 2 | a stolen commit passed Hydra |
| Renovate alone | 1: it dates the head alone | it took an older commit |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A bad commit taken out with no word of it | a `rev` in `flake.nix`, which the script leaves | none: a hope |
| Who holds the bot of NixOS skips the age | none | accepted |
| A rule gives the lock back to Renovate | `tools/maps` refuses it | `test_docs.py` |

## Confirmation

- `scripts/test_update.py`, and `test_docs.py` of `../tools/maps`.

## Critique

- A reverted commit was taken, a changed default branch skipped the age, a failed run merged with no issue (important):
  accepted, cured.

## Consequences

- A fix of these five is late too; an age not read stops all.

## Revisit when

- Renovate gives its `nix` manager a release age.
