<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0194. The real hosts and people live in a folder of the owner's PC, whose flake calls monad

- Status: Accepted
- Supersedes: 0069
- Date: 2026-12-31
- Area: `flake-modules`, `hosts`, `people`, `installer`
- Decided by: user; the PC as the one device by the session `manager-monados`, by delegation

## Context

- A public repository never forgets. The user wants none of their disks, hardware reports, SSH keys, keyboards, email and Git
  author in it.
- ADR 0069 put them there, and refused two repositories.
- The design: `claude_docs/reports/designs/2026-12-31-the-real-hosts-outside-the-repository.md`.

## Drivers

1. Private (principle 16).
2. One build, one lock (principle 1), of ADR 0069.
3. Essential (principle 10).

Constraints of the user: one repository, public; the data on one device.

## Options

| Option | Private | One lock | Essential |
| --- | --- | --- | --- |
| Status quo | no, for good | yes | nothing new |
| **A folder whose flake calls monad** | yes | a second one, of monad alone (trial) | a few lines |
| The folder as an input, by `--override-input` | yes | yes | typed at each command |
| Encrypted in the repository | the ciphertext is public | yes | a key in CI |

## Decision

- Chosen: a folder, no Git repository, with `hosts/<name>/`, `people/<name>/` and a `flake.nix` that calls `lib.machines` of monad.
- The repository keeps invented hosts and people, built by the same function.
- Of 0069 this holds: no default for a forgotten value, no field called `name`, no keyboard at first (the user decided).
- It wins on these lines:
  - 0075 and 0193: the `repository` of the host goes, since `flake.nix` says where the code comes from;
  - 0076: `people/` is the one of the folder;
  - 0109: the names are not public, so no yes of the user is due; the choice of the name stays;
  - 0192: `vader` stays invented for good;
  - 0088, "the report of the real machine joins them": the installer evaluates it before the erase, and a fault enters the tests
    invented.
- Why it wins: driver 1; an update takes the pins of monad's own lock (trial).
- Details: `claude_docs/code/flake-modules.md`.

## Rejected

| Option | Loses on | Evidence | Would win if |
| --- | --- | --- | --- |
| Status quo | driver 1 | the user's words | no data were real |
| `--override-input` | driver 3 | forgotten once, the host is not found (trial) | it were typed once |
| Encrypted | driver 1 | Nix reads disks before sops decrypts | Nix decrypted |

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| A real host enters the repository | `.gitignore` keeps it out; a hash holds each invented file; `cloud` refuses that folder | Python, unit and Go tests |
| A release renames a field | the lock keeps the version before; the error names the file | unit test |
| A release breaks a machine CI never saw | nobody confirms it: it goes back (ADR 0078) | `update-shut-out` |

## Confirmation

- The unit tests of `lib.machines`.

## Critique

- `placeholder` proves nothing: `vader` had it with a real email. Accepted: `.gitignore`, the hashes.

## Consequences

- The interface is one-way from the first real machine (the user said yes). Others need no fork.

## Revisit when

- Two devices have to write the folder.
