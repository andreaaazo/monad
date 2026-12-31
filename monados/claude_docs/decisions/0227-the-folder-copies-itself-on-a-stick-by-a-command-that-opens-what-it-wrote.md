<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0227. The folder copies itself on a stick, by a command that opens what it wrote and compares it

- Status: Accepted
- Date: 2026-12-31
- Area: `scripts`, `flake-modules`, `installer`
- Decided by: the session `manager-monados`, by delegation of the user; the form of the command by Claude

## Context

- ADR 0195 puts the whole folder on a stick, by `age --passphrase`, with a hash left in the folder, and does not say who types what.
- With the PC lost, `cloud mend` needs it: it is made again after each installation, mend and new key.
- The design: `claude_docs/reports/designs/2026-12-31-the-real-hosts-outside-the-repository.md`, increment 7.

## Drivers

1. Resilient: a copy that does not open is found today.
2. Essential (principle 10): what the owner types.
3. Private (principle 16).

## Options

| Option | Resilient | Essential | Private |
| --- | --- | --- | --- |
| Status quo: none | no | nothing | yes |
| `tar`, `age`, the comparison and the hash, by hand | each step can be left out | four commands, every time | yes |
| **`nix run path:.#copy -- <stick>`, given by `lib.machines`** | one command makes, opens and compares | one command | yes |
| `cloud` and the installer, at their end | not after a new key | nothing | yes |

## Decision

- Chosen: an app of the folder, as that of the secrets (ADR 0223). The copy gets its name once opened by the passphrase typed again,
  compared, and on its disk; then the hash goes in `copied`.
- The hash leaves out `flake.lock`, which each update moves: a warning always there is not read. With no `copied` there is none, as in the
  part of a server.
- A private key in the folder is refused: the passphrase of the copy would let in who guesses it.
- `cloud` and the last screen of a server name it.
- `age` and `tar` alone open it: nothing of monad has to work that day.
- Why it wins: drivers 1 and 2 over the commands by hand, driver 1 over the others.
- Details: `claude_docs/code/scripts/copy.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| None | driver 1 | `errNoHostHere` of `cloud mend` | servers carried the whole |
| By hand | drivers 1, 2 | four commands | it were made once a year |
| At their end | driver 1 | a key changes with neither | the stick were always in |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A copy cut takes the place of a good one | it gets its name last | Python test |
| The folder changes meanwhile | the hash is taken first, then compared | Python test |
| Nobody makes it again | each command on the machines warns | `test_folder.py` |
| An old copy brings a lost key back | the command names the older ones; the server wins | Python test, `update-alone` |

## Confirmation

- `scripts/test_copy.py`, `scripts/test_folder.py`.

## Critique

- With no stick mounted the copy went on the PC's disk, and was compared from memory. Accepted: that place is refused, and the pages are
  dropped first.

## Consequences

- `lib.machines` gives `apps.copy` and `lib.copy`; the folder holds `copied`.

## Revisit when

- Two devices write the folder (ADR 0194).
