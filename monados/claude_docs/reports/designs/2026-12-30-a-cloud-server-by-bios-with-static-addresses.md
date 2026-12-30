<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Design of a cloud server by BIOS, with static addresses and a disk that grows, 2026-12-30

- Skill: /progetta
- Commit: `715afc01`
- **One-way door**: the format with partition 3, from the first real server. Before it, the user says yes in
  person; until then it changes freely.

*BIOS* starts a machine from the first sector of its disk, *UEFI* from a file. The *core* is the GRUB that BIOS
loads, outside any file.

## Summary

- Every cloud disk starts by BIOS and by UEFI. The PC reads a static address from the provider's Linux. An
  enlarged disk grows at the next restart. No new option.
- In `modules/{disks,boot,network}/` and `installer/`. Level: full (a one-way door).
- Options, risks, sources: `choices.md`; trials: `trials.md`; both in
  `source/2026-12-30-a-cloud-server-by-bios-with-static-addresses/`.

## Goals

Met in the slice `cloud-bios`:

- C2 by BIOS: installed, updated, started after each on virtio block; last, the same disk by UEFI.
- C2, static: no DHCP server, gateways outside the network; SSH answers on IPv4 and IPv6.
- C2, no disk taken for spinning: `ssd` among the mount options.
- C11: it and `cloud-uefi` green on `main`.
- C16: the image enlarged, one restart, the space there.

### The first server before this increment

- With UEFI and DHCP it may, by today's code. Hetzner's new types use UEFI (its changelog); users report BIOS on
  CX. DigitalOcean probably not: its custom images "must boot using BIOS". `cloud look` tells, changing nothing.
- Gained: a real provider sooner, by about 1650 lines. The security gate and the yes in person come first anyway,
  and `cloud-uefi` has never been green.
- Risked: no IPv6 at Hetzner, where it is static; no start after a move to a BIOS type; the disk grown by hand;
  partition 3 added by hand, or the first update with increment 1 stops.
- Advice: wait for increment 1 alone, which fixes the format. The choice is the user's.

## Non-goals

BIOS at home; a second network card; ARM; Secure Boot; disks of 4096-byte sectors, Hyper-V or Xen, which no
provider named here needs; lifting `notYet`.

## Choices

| # | Chosen | Why, in a line | Runner-up |
| --- | --- | --- | --- |
| 1 | Both starts on every disk (ADR 0183) | Hetzner has both kinds, and a server can move | the hardware report decides |
| 2 | The core in two halves, then the first sector | the old one starts until the new one reads back | `grub-bios-setup`, in place |
| 3 | The address from `ip -json`, in one file of networkd | any Linux has it | a credential on the installed system |
| 4 | `systemd-repart` in the initrd, before the unlock | later, LUKS refuses to grow | after the start |
| 5 | `ssd` on the mounts | QEMU calls virtio disks spinning | a udev rule, too late |

## Data and code

One datum, as today: `role.cloud.disk`. The rest is fixed:

- **Partition 3**: type EF02, label `monad-part3`, sectors 34 to 2047; two halves of 1007 sectors.
- **Seal, step `bios`**, cloud only, run when `image` is. It builds the core with prefix `(,gpt1)/grub`; if the half
  in use lacks it, it writes the other half, reads it back, then writes 440 bytes of the first sector. It refuses a
  GRUB whose three fields lack their defaults, and a disk without partition 3. With `--from`, as at every start,
  it does nothing: `monad-boot-align` may not write disks.
- The firmware's entries are skipped only where the step exists and `/sys/firmware/efi` does not.
- **`cloud look`** says `bios` or `uefi`, and asks Secure Boot of UEFI only.
- **`cloud reach`** reads `ip -json address`, `ip -json route`, `ip -6 -json route`. Global with no `dynamic`
  is static. It writes one file for the link of the default routes: MAC, `DHCP=yes`, addresses, gateways
  `GatewayOnLink=yes`, and the two `SendHostname=no` of `addresses.nix`. It refuses two such links. The file
  travels as the credential `network.network.50-provider`. In memory it reads them again: one that differs
  stops it.
- **`begin`** refuses 4096-byte sectors before it erases, and writes
  `/persist/etc/systemd/network/50-provider.network`, root's, empty without a static address. A link in `/etc`
  points there where `clients` is `anywhere`.
- **`mend`** rewrites it from a static address; finding none, it shows the kept one and asks.

## Conflicts

Resilient beats Native in 2: we set three numbers of GRUB, each checked first.

## Pre-mortem

1. A rebuilt server got another MAC, and was silent: the README warns.
2. The slice was too long: no impostor, cut or mend in it.
3. GRUB moved a field: the step refuses.

## Risks

- The provider's BIOS is not SeaBIOS: a hope, until a real server.
- A rescue system shows one family of two: `reach` prints what it carries, to compare with the panel.
- A copy of the disk beside it has its labels: detach it.

## Doors and blast radius

- One-way: the format, from the first real server; a grown partition. Two-way: the rest.
- Migration: partition 3 fits in the gap with no format. Backup: a snapshot. Test: `cloud-bios`.
- Wrong, one server does not start.

## Surface

For the security gate: a root unit in the initrd writes the partition table; the seal writes the first sector, and
BIOS checks no signature (ADR 0086); a file made from the provider's text, parsed, never copied.

## Tests

- PC: nix-unit (layout, `ssd`, `repart` and its order, the link in the cloud only); `test-seal` (writes,
  skips, `--from`, a trial and a way back with another GRUB, other fields, a cut before the first sector,
  entries skipped in the cloud only); Go (facts, file, hostile text, refusals, the question of `mend`).
- CI: `cloud-bios`, 12 to 15 minutes (inferred).

## Plan

`cloud-uefi` green comes first: the slices share `cloud.nix` and `cloud.py`.

1. BIOS, choices 1, 2 and 5, the slice by DHCP; 850 lines: `virtual.nix`; `modules/boot/{seal,mirror}.{sh,nix}`,
   `image-modules.nix`, `seal-test.nix`; `remote/{needs,facts}.go`, `order.go`; `cloud.{nix,py}`; `roles/cloud.nix`.
2. Addresses, choice 3, the slice without DHCP; 650: `reach.go`; `installer/memory/`; `order.go`, `mend.go`;
   `addresses.nix`; `installer/README.md`.
3. Growth, choice 4; 150: `virtual.nix`, `cloud.py`.

Increment 1 stops, and asks, past 20 lines outside the start and the disks (ADR 0183). Tried first, being only
supposed: an installation and a switch by BIOS (1), the growth in the role's own layout (3).

## Rollout

By `nh os switch`; an older version starts from the same disk. Then `systemctl --failed`, `lsblk`, `networkctl
status`. No passphrase asked: the version before, in the menu.

## To decide

Answered by the session `manager-sessioni-claude`, which the user delegated:

1. Partition 3 on every cloud disk, or by the report? Every one.
2. The address: a file of the encrypted disk, or a credential? The file.
3. Does the kill criterion of ADR 0086 stop BIOS, for its code in the installer? No.

## Independent design

`Plan` agreed on 1, 3 and 4. It wrote the core in place, which no unit test can run: the halves stay.

## Independent critique

- Level: full, because of a one-way door.
- Critic: `.claude/agents/critic.md`, two, each with one half of the checklist.
- Count A: 7 findings: 6 accepted, 0 rejected, 1 to decide; 0 withdrawn. Cost: 169192 tokens, 3 minutes.
- Count B: 9 findings: 9 accepted, 0 rejected, 0 to decide. Cost: 177673 tokens, 3 minutes.
- Plan: it found the closure of the modules alone, `discard = false` and the label as device.
- Trials: 14, in `trials.md`.
- A1 (blocking), B2: the step would write at each start, where it may not. With `--from` it does nothing; the
  critic agrees the fix closes it. `held:` `claude_docs/decisions/0095-the-start-of-a-server-is-all-ours.md`.
- A2, B1: a disk of 4096-byte sectors would fail by UEFI too, after the erase. Refused by either firmware.
  `work:` its first partition starts at sector 256.
- A3: the kill criterion was not answered. Decided: "To decide", 3. `held:`
  `claude_docs/decisions/0086-the-cloud-starts-by-bios-too-and-every-other-machine-by-uefi-only.md`.
- A4: one half had no log. Tried again, then by UEFI. `work:` its log was overwritten.
- A5, B8: `ip -json route` shows IPv4 alone. Both commands are named. `work:` the trial had used both.
- A6: the yes of the user in person was missing. In the header and in ADR 0183. `held:`
  `claude_docs/principles.md`.
- A7, B7: `mend` kept a static address after a move to DHCP. It asks. `work:` a rescue system looks the same.
- B3: entering proves one family. The addresses are read again in memory. `work:` the PC uses one.
- B4: the link reached every machine. Only where `clients` is `anywhere`. `work:` `begin` alone writes the file.
- B5: the limit is of DigitalOcean's custom images. Said so. `held:`
  `claude_docs/decisions/0086-the-cloud-starts-by-bios-too-and-every-other-machine-by-uefi-only.md`.
- B6: no test started one disk both ways. `cloud-bios` ends by UEFI. `work:` no slice changed firmware.

## Sources

In `choices.md`. Not verified: a real provider; the start of DigitalOcean's own images.
