<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# 0223. The secrets are kept from the folder of their owner, by a command that the folder itself gives

- Status: Accepted
- Date: 2026-12-31
- Area: `scripts/secrets`, `modules/secrets`, `flake-modules`
- Decided by: the session `manager-monados`, by delegation of the user; the form of the command by Claude

## Context

- With the people in a folder of the PC (ADR 0194), with no task, Git or CI, `task secrets:owner` would write a real key in public.
- It wins on these lines: 0029, "runs `task secrets:sync` on the PC, against `main`" and "refused in CI until it is"; 0028, "a
  warning, fatal under `abort-on-warn`"; 0076, "`secrets:check` is red on a reader no host declares"; 0196, "`iso` holds the people".
- The design: `claude_docs/reports/designs/2026-12-31-the-real-hosts-outside-the-repository.md`, increment 8.

## Drivers

1. Secure (principle 16): no key where others read, no real key in public.
2. One source (principle 9): the command is of the monad that makes the machines.
3. Essential (principle 10).

## Options

| Option | Secure | One source | Essential |
| --- | --- | --- | --- |
| Status quo: the tasks here | a real `owner.pub` in public | the code of a checkout | a checkout to keep |
| **`nix run path:.#secrets`, given by `lib.machines`** | nothing public | the lock of the folder | nothing built |
| `nix run --inputs-from path:. monad#secrets` | the same | with no lock, two releases (trial) | the same |
| A package with its tools | the same | the lock of the folder | a build on each PC |

## Decision

- Chosen: an app, `owner` and `sync`, that works in the current folder and refuses monad's own code. `sync` reads the plan as it
  runs: with no `owner.pub` it fails, and `owner` cures that.
- With a key in the folder both refuse to start, since each command of Nix copies the folder into its store.
- `sync` replaces a file by a rename, with no Git behind it.
- `lib.machines` warns at each evaluation of a key that left and still opens a file. It never refuses: a machine
  keeps its updates when another leaves.
- An ISO and the part of a machine take the secrets that its values name, and no `owner.pub`, without which `sync` refuses: it
  would shut the other machines out.
- Here `task secrets:check` refuses any secret and any `owner.pub`.
- Why it wins: driver 1 over the status quo, 2 over `--inputs-from`, 3 over the package.
- Details: `claude_docs/code/modules/secrets.md`.

## Rejected

- Status quo: driver 1.
- `--inputs-from`: driver 2. It would win if Nix wrote the lock.
- A package: driver 3. It would win with a cache of ours.

## Risks

| Risk | Mitigation | Proof |
| --- | --- | --- |
| It writes in a place that is not the folder | it wants `flake.nix`, and refuses `contracts/host` | Python test |
| A key is refused once Nix has already copied it | the message says it | Python test |
| `sync` shuts out a host whose `key.pub` is lost | it stops on that key | Python test |
| Nobody runs `sync --check` | the warning, for who left; not for a host that reads less | Python tests |

## Confirmation

- `scripts/secrets/test_secrets.py`, `scripts/test_folder.py`, `tests/template.nix`.

## Critique

- The strongest, of both critics: `sync` cut the only copy of a secret when its write failed. Accepted.

## Consequences

- `lib.machines` gives both.
