<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The start by BIOS

`monad.boot.server.bios`, on in the cloud alone (`roles/cloud.nix`): its disk starts by BIOS and by UEFI, and nobody
says which (ADR 0183). The menu, the slots and the keys are those of `claude_docs/code/modules/boot/server.md`.

## Files

| File | What it holds |
| --- | --- |
| `bios.nix`, `bios.sh` | `monad-boot-bios`, which writes what BIOS loads |
| `entries.nix` | an `efibootmgr` that does nothing without a UEFI |
| `seal.nix`, `mirror.nix` | their parameter `bios`: the step, and that `efibootmgr` |
| `seal-test/bios.nix` | the part `bios` of `test-seal` |

## What is on the disk

- BIOS reads no file. It runs the first 440 bytes of the disk, before its table (`boot.img`); they load the core of GRUB
  from partition 3, `monad-part3`, type EF02, sectors 34 to 2047: the gap before partition 1, which moves nothing.
- The core is `grub-mkimage --format=i386-pc` with `early.cfg`, our public key and `image-modules.nix`, less the
  modules `efi*`, plus `biosdisk`: 284 KiB. So it asks a signature of each file, as `grubx64.efi` does.
- Partition 3 is two halves of 1007 sectors. Bytes 92-99 of the disk hold the first sector of the half in use, and bytes
  500-507 of that core its second one. Bytes 102-103 are `90 90`: the core is on the drive that BIOS started.

## The step `bios`

- After `image` and before `slot`, in the installation and in each switch. It builds the core, and stops there when the
  half in use and the 440 bytes hold it already: most switches write nothing.
- Else it writes the other half, syncs, reads it back past the cache, and only then does the same with the 440 bytes.
  A cut leaves the old core whole.
- **The half in use is told by bytes 92-99 alone.** The rest of the 440 bytes changes with GRUB: read whole, a new GRUB
  matches neither half, and the step would write over the one in use (the test saw it).
- It refuses (1), with nothing written, a disk without that partition, a core larger than a half, and a GRUB whose three
  fields do not hold the defaults of 2.14. Then the seal stops before `slot`, and the switch fails. Each refusal ends
  with what to do: the last line, of `mirror.sh`, says that the disk is missing, which here is false.
- The seal of `monad-boot-align-<n>` (`--from`) skips it: at a start it may only read disks, and after a way back the
  core on the disk is of the newer version.

## Why so

- `seal.sh` and `mirror.sh` have no word of it: they are shared with every machine, and one byte more would change the
  start of each. `seal.nix` puts the step before the text, when asked.
- `grub-install` is not used: it writes the core in place, with no second half, and does not read it back.
- `bios.nix` copies the modules out of `pkgs.grub2`: 3 MB, in place of a second GRUB.
- By BIOS `efibootmgr` fails, and the mirror calls it to forget old entries: a start would show a failed unit.

## Tests

- `test-seal`, part `bios`, on plain files: each half, nothing written twice, another GRUB and back, another public
  key, damage in either half and in the first sector, what does not read back, each refusal with its words, the server
  with and without a UEFI, a trial with another GRUB and its way back.
- The slice `cloud-bios`: `claude_docs/code/installer/vm-test/cloud-bios.md`. It alone sees `early.cfg`, the
  prefix and `biosdisk` missing: such a core does not start; and `pgp` missing: it starts files with no signature.
- nix-unit: the option changes the hook, its default does not; the partition.
- `install_server` of `vm-test/steps.py` reads where the partitions of each new disk start: partition 1 at 2048 on both,
  and nothing before it at home, whose gap stays free (ADR 0097); in the cloud, partition 3 at 34 (`update-cloud`).

## Open points

- The BIOS of a real provider: tried on SeaBIOS alone.
- **A core that starts in SeaBIOS and not at the provider leaves no menu**, so no older version to choose. `cloud mend`
  with the same GRUB finds its core there and writes nothing. The way out, in `installer/README.md`: mend with the
  release of before the last two updates, since the version that started writes the core: `cloud-mended`, on a core
  that hangs. The old core lies whole in the other half; nothing points back to it.
- An older `boot.cfg` under a newer core, the state after a way back: inferred to work, never tried.
- Nothing checks the 440 bytes and the core before they run. By UEFI the cloud has no Secure Boot either.
