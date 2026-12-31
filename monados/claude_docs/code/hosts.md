<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# hosts

The data of each machine, one folder `hosts/<name>/` each: its choices in `host.nix`, its
hardware in `facter.json`, its public key in `key.pub`: no logic
(principle 12).

## What is chosen and what is measured

| Kind | Examples | Decided by | Lives in |
| --- | --- | --- | --- |
| facts of the hardware | the CPU has AES, the RAM, the drivers, the disks present | the machine | `facter.json` |
| every choice | the role and its settings (for a workstation: the disks, hibernation, battery, its layout, who uses it, the repository), `stateVersion`, `timeZone` | the user, or the installer for them | `host.nix` |

- One file of choices per host, and no `install.json` (the user decided), which would split
  them. How many disks to install on is a choice too.
- A setting read only at install, as `hibernation`, is there too: its role warns.
- The type of a disk and the battery are facts the pinned nixos-facter does not report
  (`smbios.go`; the first not verified), so they are settings of the role: the installer
  reads them from `/sys` and `lsblk` (`claude_docs/code/installer.md`).

## host.nix

- It is plain data: the value of `monad.host`, not a NixOS module (the user decided), so
  a host sets only the fields of the contract; as a module it could set any NixOS option.
- The person is in `people/` (`claude_docs/code/people.md`): others fork the one repo and
  add their folders (the user decided, ADRs 0069, 0075).
- `name` and `facter` are not in it: they follow from the folder
  (`claude_docs/code/flake-modules.md`).
- A program never patches its text (principle 12): the installer rewrites it whole from
  its value, through `lib.generators.toPretty` and nixfmt, keeping its license header.
- That is the canonical form, keys sorted and attribute sets nested: written by hand in
  it, a reinstall does not change its look.
- One host is one machine at a time. Reinstalling reuses its folder: the installer keeps
  `host.nix`, completes it, rewrites `facter.json`, and makes a new `key.pub`.

## facter.json

- The report of nixos-facter, run as root on the machine itself and filtered by
  `contracts/host/redact.nix` (`claude_docs/code/contracts.md`). Only the filtered one
  exists: the full report goes through a pipe and never becomes a file.
- By hand, from `monados/`, with the pinned nixos-facter and Nix:

  ```bash
  sudo "${facter}/bin/nixos-facter" \
    | "${pinned_nix}/bin/nix-instantiate" --option pure-eval true \
      --eval --strict --json \
      --expr "$(<contracts/host/redact.nix)" --arg-from-stdin report -A public \
      >hosts/<name>/facter.json
  ```

- A warning names each field the filter does not know, and left out.
- It replaces `hardware-configuration.nix`: NixOS reads it through
  `hardware.facter.reportPath`, the parsed report is `config.hardware.facter.report`,
  and NixOS sets `nixpkgs.hostPlatform` from it with `mkDefault`. A host without it does
  not evaluate: the contract reads the file.
- It is committed, never edited, and rewritten whole at every install: CI evaluates every
  host from it, and a flake in Git does not see an ignored file.
- A report without the graphics card leaves its driver out (`claude_docs/code/modules/graphics.md`).
- Rejected: formatting it with biome, a second owner; sops, since Nix reads it before
  sops decrypts; git-crypt, since CI would need the key.
- `../REUSE.toml` licenses it, and the next files.

## key.pub

- The private half of `key.pub` stays in `/persist/keys/age.txt`. `secrets:check` refuses a
  host without it: commit its files after the install, not after `prepare`.
- The secrets it opens are in `people/` (ADR 0076): one in `hosts/` is refused.

## vader

- The workstation the user will install, a placeholder until then (the user decided, ADR 0192).
- Its `host.nix` holds fictitious data: a main and a bulk disk that match no real one,
  hibernation, no battery, the user `vader`; the repository is the owner's.
- Its `key.pub` is a key thrown away.
- Its `facter.json` is a real report (format `version` 1) of a throwaway QEMU VM with a
  `qemu64` CPU with AES, 16 GiB of RAM and no disk, so it holds only virtual hardware,
  filtered like any other.
- Its data never come from the machine monados is developed on. The real ones replace them.

## r2d2

- The placeholder of the server, refused by the installer (ADRs 0079, 0117), and the example
  to copy: two NVMe disks and a stick that match nothing, and the person `luke`.
- Its `facter.json` is invented, a common PC: 4 threads, 8 GiB, two NVMe disks, two network
  cards, a graphics card, a screen. Its `key.pub` is a key thrown away.
- `repository` may name one not there yet: only `nh os switch` asks for it. The one of `r2d2`,
  `example--owner/homelab`, is refused elsewhere.

## lando

- `claude_docs/code/roles/cloud.md`.

## Open points

- nixos-facter has not run through the filter on a real machine, only in `test:iso`.
