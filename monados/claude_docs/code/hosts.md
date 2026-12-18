<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# hosts

The data of each machine, one folder `hosts/<name>/` each: its choices in `host.nix`, its
hardware in `facter.json`. No logic and no comments, by principle 12.

## What is chosen and what is measured

| Kind | Examples | Decided by | Lives in |
| --- | --- | --- | --- |
| facts of the hardware | the CPU has AES, the RAM, the drivers, the disks present | the machine | `facter.json` |
| every choice | the role and its settings (for a workstation: the disks, their type and what each holds, hibernation, battery), `stateVersion`, `timeZone` | the user, or the installer for them | `host.nix` |

- One file of choices per host, and no `install.json` (the user decided): a second file
  would split the choices. How many disks to install on cannot be derived from the
  hardware, so it is a choice, and the layout follows from it. A setting read only at
  install, as `hibernation`, stays there too: the description of the role warns instead.
- The type of a disk and the battery are facts, but the pinned nixos-facter 0.4.4 does
  not report them: it drops the SMBIOS battery table (`SmbiosTypeBattery` is "currently
  not supported" in `pkg/facter/smbios.go` at `v0.4.4`, read with `gh` on 2026-12-18),
  and it has no rotational field (not verified again). So they are settings of the role,
  which the installer reads from `/sys` and `lsblk` (`claude_docs/code/installer.md`).

## host.nix

- It is plain data: the value of `monad.host`, not a NixOS module (the user decided). So
  a host can set only the fields of the contract, and chooses only through its role; a
  host written as a module could set any NixOS option and bypass the roles. A file of
  data named `default.nix` was rejected: everywhere else that name is code.
- `name` and `facter` are not in it: they follow from the folder
  (`claude_docs/code/flake-modules.md`).
- A program never patches its text (principle 12): the installer rewrites it whole from
  its value, through `lib.generators.toPretty` and nixfmt, keeping the license header it
  had. That is the canonical form, keys sorted and attribute sets nested: written by hand
  in it, a reinstall does not change its look. `tests/host.nix` and `hosts/vader/host.nix`
  are complete examples.
- One host is one machine at a time. Reinstalling reuses its folder: the installer keeps
  `host.nix`, completes it when something is missing or does not match the machine, and
  rewrites `facter.json`.

## facter.json

- The report of nixos-facter, run as root on the machine itself and filtered by
  `contracts/host/redact.nix` (`claude_docs/code/contracts.md`). There is one, the
  filtered one, for the machine, the repo and CI: the full report goes through a pipe and
  never becomes a file. By hand, from `monados/`, with the pinned nixos-facter and Nix:

  ```bash
  sudo "${facter}/bin/nixos-facter" \
    | "${pinned_nix}/bin/nix-instantiate" --option pure-eval true \
      --eval --strict --json \
      --expr "$(<contracts/host/redact.nix)" --arg-from-stdin report \
      >hosts/<name>/facter.json
  ```

- It replaces `hardware-configuration.nix`: NixOS reads it through
  `hardware.facter.reportPath` (`core/hardware.nix`), the parsed report is
  `config.hardware.facter.report`, and NixOS sets `nixpkgs.hostPlatform` from it with
  `mkDefault`. A host without it does not evaluate: the contract reads the file.
- It is committed, generated, never edited, and rewritten whole at every install. CI and
  the updates of Renovate evaluate every host from it; a flake in Git does not see an
  ignored file; and a new report of the same machine can give another system, as one
  without a graphics card leaves its driver out
  (`claude_docs/code/modules/graphics.md`). Rejected: formatting it with biome, a second
  owner of a generated file; sops, since Nix reads the file at evaluation, before sops
  decrypts anything on the machine; git-crypt, since CI would need the key. A `task
  facter` that writes it was left to be weighed again with the installer (the user
  decided), which now writes it.
- Generated, it carries no header: `../REUSE.toml` gives it its license.

## vader

- vader is a placeholder for a future machine (the user decided), so the whole
  `monad.host` namespace is evaluated before the real one exists. Its `host.nix` holds
  fictitious data: a main disk `nvme-vader-main` and a bulk disk `ata-vader-bulk` under
  `/dev/disk/by-id/`, which match no real disk, hibernation, no battery, the user
  `vader`.
- Its `facter.json` is a real report (format `version` 1) of a throwaway QEMU VM with a
  `qemu64` CPU with AES, 16 GiB of RAM and no disk, so it holds only virtual hardware
  (read on 2026-12-18: virtualisation `kvm`, "QEMU Virtual CPU version 2.5+"), filtered
  like any other.
- Its data never come from the machine monados is developed on: that machine must not be
  touched. The real choices and report replace them when the machine exists.

## Open points

- nixos-facter has not run through the filter on a real machine: the filter was tried on
  reports already written (`claude_docs/code/contracts.md`), and the installer runs it
  in `test:iso` in a VM only.
