<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of the key of the owner in the host, 2026-12-24

- Skill: /progetta
- Commit: 98139934820acffc167e3bba1e0bd8ffdd8f32b8

## Summary

- The public key of the owner of the secrets moves to `hosts/<name>/owner.pub`; each `*.sops.json` lies in the folder of a host, and belongs to the `owner.pub` beside it.
- The plan gives each file its owner; `sync` changes only the files of the key it is given.
- Level: full, because it sets who opens the secrets, a critical part.

## Goals

With one `modules/secrets/owner.pub`, a fork with its own key is asked to take the first owner out of that owner's files: `secrets:check` exits 1, in CI too (reproduced).

- G1, a fork stays green: two owners with files in line give an empty plan.
- G2, a fork changes only its files: `sync` leaves the other's byte for byte.
- G3, two machines, one key: both `owner.pub` are accepted, and a new key names the one left.
- G4, what the plan proved stays proved: its present tests.

The request holds, but lacked a rule on whose each file is: choice 1. No secret nor `owner.pub` exists (`git ls-files`): nothing migrates. Asked: "To decide".

## Non-goals

- How a value finds its file: no consumer exists. `flake-modules/hosts.nix` can give the folder (inferred); `host.nix` cannot, since the installer rewrites a path as one of the store (reproduced).
- The copyright of a fork in `../REUSE.toml`: as before.

## Choices

Weights: Secure 3 (principle 16), Strict 3 (11), One source 2 (9), Minimal 2 (10).

### 1. Whose a file is

| Option | Secure | Strict |
| --- | --- | --- |
| Status quo, one key | – | a fork is red |
| Its folder | one owner a file | refused elsewhere (reproduced) |
| Its readers | two owners when two people read it | no reader, no owner |
| `.sops.yaml`, `sops updatekeys` | a removed host opens later values (sops 3.13.3, `updatekeys.go`) | – |

- Why it wins: a file no host reads keeps its owner, as today. It loses files beside a slice: none exists.
- Rejected: its readers, on Strict; `.sops.yaml`, on Secure.
- Risk: a slice that names one file for every host makes forks red; an open point binds the first consumer, a hope. Confirmation: the unit tests.

### 2. Where the key lies

- `owner.pub`, written whole by `secrets:owner` (principle 12).
- Rejected: a field of `host.nix`, 1959 characters the installer would ask for (`installer/program/schema.nix`); `owners/<person>.pub`, a folder and a field more.

### 3. Two machines

| Option | Strict | One source |
| --- | --- | --- |
| A copy in each | one left on a lost key is green; `secrets:owner` names it (reproduced) | two |
| A link | the same, when the link is replaced; a removed target breaks every host (reproduced) | one |

- Why it wins: folders stay independent, as ADR 0069. It loses One source.
- Risk: the message is ignored. Confirmation: its Python test.
- Critique: both critics broke the link of the draft.

### 4. The scripts

- `secrets:owner -- HOST COPY COPY`. HOST holds a `host.nix`, with no slash: an empty one passed a looser check (reproduced).
- `secrets:sync -- COPY`: 65 when COPY owns no file out of line; 1, once its own are done, naming those left. Rejected: refusing while others are left, which holds a person with two keys forever.
- The stop on a file its owner cannot open looks at the files of COPY only: a lost key holds no other owner.

### 5. The licence

In `../REUSE.toml`, `monados/hosts/*/*.pub` replaces the lines of both keys: `key.pub` proves it today (reuse 6.3.0, reproduced).

### 6. The last message of the installer

- From "send it": "send it with a pull request, and on its branch, on your PC, run task secrets:check: when this machine reads a secret, it says what to run next."
- It exits 0 with no secret (reproduced), and names a missing `owner.pub`. Rejected: today's text, which asks for a key that may not exist.

## Conflicts

One source against independent folders: the folders win.

## Pre-mortem

1. A slice names one file for all: choice 1.
2. A lost key is replaced on one machine only: the message, and `sync --help`.
3. A fork is red for another's file: it may delete that folder (tried).

## Doors and blast radius

- Two-way, all: a later move is `git mv`. The key stays the one-way door of ADR 0028.
- Reached: the scripts, on the PC and in CI; no machine.

## Surface

- The repo: an `owner.pub` for each host. A pull request that swaps it is red, but passes when it rewrites the readers too, as with `key.pub` today: an open point, for `/security-analizza`.

## Data and code

Each host: `owner.pub`, its `*.sops.json`. Fixed: the rule and the scripts.

## Tests

- nix-unit, 1 to 3: two owners, the output whole, `owner` with its file and key; an unread file; one owner in two hosts; refused: a file in no folder, no `owner.pub` beside a file while another host has one, an owner key equal to a host's or not post-quantum.
- Python, 3 and 4: A's key leaves B's files byte for byte, then B's exits 0; a copy that owns none, 65; A's file closed to its owner, and B's readers right; a lost key with two hosts, by `--help`, and the message; an unknown, an empty and a `../` host, 64, nothing written.
- Go, 6: the message; a reinstall keeps `owner.pub`. Static, 5: `reuse lint`.

All run on the PC and in CI. On a prototype the nix-unit tests and the cases of the scripts pass, and each of nine small faults fails one; the text of `--help` and the Go tests are not written.

## Plan

1. The owner in the host, about 500 lines: `modules/secrets/plan.nix`, `tests.nix`; `flake-modules/secrets.nix`, which gives each host its files and `owner.pub`; `scripts/secrets/owner`, `sync`, `test_secrets.py`; `../REUSE.toml`; the description of `values.<name>.file`, `docs/options.md`; the docs of the secrets with both open points, `hosts`, `flake-modules`, the map of `CLAUDE.md`. ADR 0071.
2. The message, about 30: `installer/program/internal/installation/install.go`, `installation_test.go`; the doc of the installer.

## Rollout

- No machine changes. The message comes with the next ISO; an old one's still works.
- `task secrets:check` exits 0. Red: revert.
- Before the first secret: `task secrets:owner -- <host> <copy> <copy>`.

## To decide

1. Whose a file is: its folder (recommended) or its readers. Answer: its folder.
2. Two machines: a copy, as ADR 0069 (recommended), or a link. Answer: a copy.

## Independent design

- `Plan` chose the readers: a slice turned off would turn CI red.
- Taken: its copy, its pattern of `REUSE.toml`. Not its `owner COPY COPY HOST...`: `cp` does it.

## Independent critique

- Level: full, because it changes keys and secrets in a critical part.
- Critic: `.claude/agents/critic.md`.
- Count A: 4 findings: 4 accepted, 0 rejected, 0 to decide.
- Count B: 5 findings: 5 accepted, 0 rejected, 0 to decide. Cost of both: 183000 tokens, 6 minutes.
- Plan: one option the author did not have, many hosts in `secrets:owner`; two choices changed, the copy and the pattern of the licence. 175000 tokens, 5 minutes.
- A1, B1, important, accepted: a lost key replaced on the linked host left the other on it, green (rerun). The copy, and the message of `secrets:owner`.
- A2, important, accepted: a broken link turned every host red, in a fork too. No link.
- A3, B3, important, accepted: the link changed a line of ADR 0069 unasked, and no ADR was planned. Asked; ADR 0071.
- B2, important, accepted: the Surface claimed more than the check holds. The row corrected, an open point.

## Sources

Read on 2026-12-24 with `nix`, `git` and `go` of the machine: sops 3.13.3 (`config/config.go`, `cmd/sops/rotate.go`, `cmd/sops/subcommand/updatekeys/updatekeys.go`); Go 1.27.5 (`os/dir.go`); by trial, Nix 2.35.6, age 1.4.0, reuse 6.3.0.

Not verified: the route of a value to its file; a fork on GitHub.
