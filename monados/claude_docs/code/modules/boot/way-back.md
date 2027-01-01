<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The way back of a server in the cloud

With `monad.boot.server.wayBack = "switch"`, which the cloud role sets, the guard (`guard.md`) leaves
a version that nobody confirms with no restart, by ADR 0151: a restart would wait for the passphrase.

## Files

| File | What it holds |
| --- | --- |
| `guard.nix` | `monad.back=` on the kernel's line; the last one counts |
| `seal.sh`, step `trial` | the word of the version before, after those of the one on trial |
| `program/cmd/monad-guard/guard.go` | `goBack`, `endSwitch`, `opened` |
| `program/cmd/monad-guard/main.go` | `run`, `inSystem`, `end`: what touches the machine |
| `program/internal/running/` | `/run/monad-boot/returned`, the version brought back |
| `vm-test/cloud.nix` | `test:slice`: `update-cloud`, `update-cloud-faults` (`wide.md`) |
| `vm-test/reached.nix` | the PC, and who may enter, of this test and of `parts.nix` |

## The way back

- It goes to the last version in `kept` that it saw run with its switch ended, else to the one that started, or
  `monad.base` in a trial. One that waits for its restart goes with the one tested over it.
- Once no write goes on (`guard.md`), it kills the process that holds NixOS's lock (`/proc/locks`), and waits
  10 seconds for it to let go. What a switch typed in a shell started may go on, and a version that it then
  runs goes back too.
- Then it runs `switch-to-configuration test` of that version. It lives in the mounts of the initrd, so
  it enters those of the system by the `nsenter` of that version, from `1/root` of its own `/proc`: a path
  from `/` may be gone, since the change of root empties the initrd.
- `NIXOS_NO_CHECK=1`: the checks before a switch protect a new version, and one that refuses the way
  back would leave the owner out. A restart runs none either. `NIXOS_NO_SYNC=1`: that version is on the
  disks already, and to sync a busy one took 36 seconds (measured on the PC).
- Its switch has as many minutes, then it is killed; memory that runs out spares it, as the guard. What
  it says is in the journal, line by line, as it comes.
- It is back once its switch ended, with 0, or 2 or 4 when a part failed (`main.rs`): `/run/current-system`
  alone moves before the units start. Else it tries again after as many minutes, never by a restart
  (ADR 0078).
- It lives on after it.

## After it

- `returned` counts as the version that started, for the hook and `monad-boot`: the one left has to be
  tested and tried at a restart again, and who enters reads that it did not stay.
- The kernel, the modules and `/run/booted-system` stay those of the version left until a restart. It starts
  the newest on the disks: the one before, its trial spent (`trial.md`), or one written since that never
  ran (`nh os boot --install-bootloader`): who enters reads it.

## A trial at a restart

- The minutes count once a disk of LUKS is open, by the `CRYPT-LUKS` of `/sys/block/dm-*/dm/uuid`: the
  wait for the passphrase has no limit, and the kernel says it whatever the version is. dm-integrity
  opens before the passphrase, with another prefix.
- No system by their end, as when its start stops: the server restarts, since there is nothing to
  switch, and the version before asks for the passphrase. A system runs once `/etc/initrd-release` is
  gone: the initrd activates it first.
- A trial that never asks for it, or a hung kernel, waits for a restart from the panel, and the version before
  starts.

## Tests

- `go test`: each way back on a fake clock, past a version that never ran, the next update after it, a switch that
  hangs or that nobody can kill, one that fails or breaks off, a `confirm` that still writes, the wait for the disk, the last
  word of the line, the command it runs.
- `test-seal`: the words of a trial over a version with each word, and with none; the hook after a way
  back.
- `update-cloud`, the disk of the cloud (`cloud` of `server-nodes.nix`), 2 GiB, 1 minute: a version that takes its cable down, then a
  switch that hangs, go back with no restart; a trial waits more than a minute for its passphrase, then
  goes back the same way; tried again, it is confirmed; a trial that nobody unlocks, then a power cut:
  the one before, which asks within 60 seconds of the power, the 30 of the menu included. First, `compile.md`.

## Open points

- A way back needs systemd and D-Bus alive: when they are not, only the restart of the owner helps.
- Not tried at a provider.
