<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The guard of a server

What takes a server back alone from a version that runs and no switch wrote, by ADR 0096. It
is on with `monad.boot.server`. A start that is a trial: `trial.md`; a way back with no restart, in the
cloud: `way-back.md`.

## Files

| File | What it holds |
| --- | --- |
| `guard.nix` | the archive's field in bootspec, `monad.minutes=` on the kernel's line |
| `program/archive.nix` | the archive |
| `program/cmd/monad-guard/main.go` | what touches the machine: the start, the journal, the restart |
| `program/cmd/monad-guard/guard.go` | the rule, on a folder that stands for `/proc` |
| `mirror.sh` | `/run/monad-boot/kept`, each version a disk took for good since the start; `waits`, one on trial |
| `vm-test/running.nix` | `test:slice`: `update-running`, `update-hung` |

## How it starts

- The seal appends the archive to the initrd of a slot and adds `rdinit=/monad-guard`, together:
  with the word alone the kernel panics. A `boot.json` with no guard fails the seal (65).
- The archive is compressed: the kernel wants an uncompressed one aligned to 4 bytes.
- As PID 1 the program leaves a copy of itself, then becomes `/init` with the same words. When
  the copy does not start, the server does, with no way back.
- The archive holds a file at `/dev/null`: with a `console=` that does not exist PID 1 has no open
  files, and Go stops there without it (`runtime/fds_unix.go`).
- The copy is no unit. Its name starts with `@`, so systemd spares it at the stop
  (`killall.c`); it has its own mounts and `/proc`, which the change of root leaves; the kernel
  spares it when memory runs out.

## The rule

- The version that started always stays, whatever fails in it, and so does each version in
  `kept` or `waits`: `switch` and `boot` write one there once a disk took it, not `test`.
- The server restarts after `minutes` of another version that runs, or of a switch that holds
  its lock. The first waits for the end of a switch.
- However long the start took, they count since it runs.
- Past them it waits for a write of the disks that goes on, as many at most: what it wrote stays, or starts when its
  switch still works. It keeps that lock (`server.md`) until the restart, or the
  switch it kills ends: none begins.
- A write waits 5 minutes for `monad-boot-align`, then fails, before the guard's 10.
- The guard says why, never into which version: GRUB starts the newest on the disks. Systemd
  stops the services (`SIGRTMIN+5`); it forces it after 31 minutes, one past `reboot.target`'s, with 10 seconds to flush.
- At most one restart for each start: what starts next stays.
- With no `/run/current-system` or lock to read it never restarts; with no `kept` that reads, no
  version was written.
- The guard reads `/proc/locks` and never tries NixOS's, which would fail a switch: each second,
  and each 100 ms during one, so `nh os test && nh os switch` finds the version seen.
- It ignores the turn of a disk that enters (`disks/turn.md`).
- Only root opens NixOS's lock (`switch.nix`): a switch makes it 0644, and any account could stop each switch, and
  have the guard restart the server (by hand).

## Tests

- `go test`, on a fake clock: each version, switch and write that stays or does not, the 31
  minutes, the numbers of a lock.
- `test-seal`: the archive, after the initrd; `kept` after a switch, with a disk out, with none.
- `update-running`, with 1 minute: both locks are root's; a version written stays; one with no
  `monad.boot`, only tested, goes back to the last written, once a slow service stopped; that one,
  with a failed service, stays; a power cut in a test. `update-hung`: a test that hangs; a version
  before that does not start: one restart, then it stays stopped.
- By hand: no console; a PID 1 that ignores it.

## Open points

- Started from an older entry of the menu, the server still goes back to the newest: `switch` to
  the older one first, which makes it the newest.
- Once root kills the guard, or its copy fails, nothing goes back: then
  `journalctl --boot --identifier=monad-guard` is empty, or its process is gone.
- A start from the NixOS menu has no guard, nor has a `kexec`, which a server lacks (`left-out.md`).
- A `switch` to a version with no `monad.boot.server`, or from before the guard, writes no `kept`:
  the server restarts once, `minutes` later.
- A new guard takes effect one restart after its version, and so does a lock for who
  opened it before.
