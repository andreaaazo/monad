<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# hosts

The data of each machine, one folder `hosts/<name>/` each: its choices in `host.nix`, its
hardware in `facter.json`, its public key in `key.pub`: no logic (principle 12). Here they are
invented; the real ones live in the folder of their owner, in the same form (ADR 0194).

## Kept invented

- `.gitignore` refuses each folder of `hosts/` and `people/` that it does not name, also by
  `git add <file>`: an invented one enters with its line there (`scripts/test_ignored.py`).
- `tests/invented.nix` holds each file by its hash, for what `--force` or a named folder lets in: the verify is
  red, so run it before a push, or it is public. Write there the hash of one you invented.
- `template/.gitignore` refuses all: a folder started inside a repository stays out of it.

## What is chosen and what is measured

| Kind | Examples | Decided by | Lives in |
| --- | --- | --- | --- |
| facts of the hardware | the CPU has AES, the RAM, the drivers, the disks present | the machine | `facter.json` |
| every choice | who uses it, its repository, the role and its settings (for a workstation: the disks, hibernation, battery, its layout), `stateVersion`, `timeZone` | the user, or the installer for them | `host.nix` |

- One file of choices per host, and no `install.json` (the user decided), which would split
  them.
- A setting read only at install, as `hibernation`, is there too: its role warns.
- The pinned nixos-facter does not report the type of a disk and the battery
  (`smbios.go`; the first not verified), so they are settings of the role, which the installer
  reads from `/sys` and `lsblk` (`claude_docs/code/installer.md`).

## host.nix

- It is plain data: the value of `monad.host`, not a NixOS module (the user decided), which could set any NixOS option.
- The person is in `people/` (`claude_docs/code/people.md`; ADR 0075).
- `name` and `facter` follow from the folder (`claude_docs/code/flake-modules.md`).
- A program never patches its text (principle 12): the installer rewrites it whole from
  its value, through `lib.generators.toPretty` and nixfmt, keeping its license header: keys sorted, sets nested.
- Reinstalling reuses the folder: the installer keeps `host.nix`, completes it, rewrites
  `facter.json`, and makes a new `key.pub`.

## facter.json

- The report of nixos-facter, run as root on the machine and filtered by
  `contracts/host/redact.nix` (`claude_docs/code/contracts.md`): the full one goes through a pipe and never becomes a file.
- By hand, with the pinned nixos-facter and Nix:

  ```bash
  sudo "${facter}/bin/nixos-facter" \
    | "${pinned_nix}/bin/nix-instantiate" --option pure-eval true \
      --eval --strict --json \
      --expr "$(<contracts/host/redact.nix)" --arg-from-stdin report -A public \
      >hosts/<name>/facter.json
  ```

- A warning names each field the filter left out unknown.
- It replaces `hardware-configuration.nix`: NixOS reads it through
  `hardware.facter.reportPath`, and sets `nixpkgs.hostPlatform` from it with `mkDefault`. A host without it does
  not evaluate: the contract reads the file.
- Never edited, it is rewritten whole at every install.
- A report without the graphics card leaves its driver out (`claude_docs/code/modules/graphics.md`).
- Rejected: formatting it with biome, a second owner; sops, since Nix reads it before
  sops decrypts.
- `../REUSE.toml` licenses it, and the next files.

## key.pub

- The private half of `key.pub` stays in `/persist/keys/age.txt`. `secrets:check` refuses a
  host without it; one evaluates before its install, when it has none.
- The secrets it opens are in `people/` (ADR 0076): one in `hosts/` is refused.

## vader

- The workstation, invented for good (ADRs 0192, 0194).
- Its `host.nix`: a main and a bulk disk that match no real one,
  hibernation, no battery, the user `vader`; the repository is the owner's.
- Its `key.pub` is thrown away, its `facter.json` a real report (format `version` 1) of a throwaway QEMU VM with a
  `qemu64` CPU with AES, 16 GiB of RAM and no disk, filtered like any other.
- None comes from the machine monados is developed on.

## r2d2

- The placeholder of the server (ADRs 0079, 0117), and the example
  to copy: two NVMe disks and a stick that match nothing, and the person `luke`.
- Its `facter.json` is invented, a common PC: 4 threads, 8 GiB, two NVMe disks, two network
  cards, a graphics card, a screen. Its `key.pub` is thrown away.
- `repository` may name one not there yet: only `nh os switch` asks for it. The one of `r2d2`,
  `example--owner/homelab`, is refused elsewhere.

## lando

- `claude_docs/code/roles/cloud.md`.

## Open points

- The installer, `cloud` (by its own `git add`), `installer/README.md` and the description of `repository` still bring a
  new host here, which Git refuses: until increments 4, 5 and 9 of ADR 0194's design a warning tops that page,
  and `notYet` closes `cloud`.
- nixos-facter has not run through the filter on a real machine, only in `test:iso`.
