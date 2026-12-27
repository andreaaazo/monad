<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The guard of a server

What takes a server back alone from a version that runs and no switch wrote, by ADR 0096. It
is on with `monad.boot.server`. What changes when the start is a trial: `trial.md`.

## Files

| File | What it holds |
| --- | --- |
| `guard.nix` | the archive's field in bootspec, `monad.minutes=` on the kernel's line, NixOS's lock |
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
  `kept` or `waits`: `switch` and `boot` write one there once a disk took it, `test` never does.
- The server restarts after `minutes` of another version that runs, or of one switch that holds
  its lock. While a switch works the first count waits for its end.
- The minutes count from the moment another version runs, however long the start took.
- The hook waits 5 minutes for `monad-boot-align`, then fails by itself, before the 10 of the
  guard.
- The guard says why, never into which version: GRUB starts the newest on the disks. Systemd
  stops the services (`SIGRTMIN+5`); after 31 minutes, one more than `reboot.target` takes to
  force itself, the guard forces it, with 10 seconds to flush.
- At most one restart for each start: whatever starts next stays, broken too.
- With no `/run/current-system` or no lock to read it never restarts; with no `kept`, or one that
  does not read, no version was written.
- The guard reads `/proc/locks` and never tries the lock, which would fail a switch: each second,
  and each 100 ms during one, so that `nh os test && nh os switch` finds the version seen.
- It never reads the turn of a disk that enters (`disks/turn.md`): a trial still ends.
- Only root opens NixOS's lock, 0600 by a tmpfiles line: a switch makes it 0644, and any account that
  held it stopped each switch and had the guard restart the server (by hand).

## Tests

- `go test`, on a fake clock: each version and each switch that stays or does not, the 31
  minutes, the numbers of a lock.
- `test-seal`: the archive, after the initrd; `kept` after a switch, with a disk out, with none.
- `update-running`, with 1 minute: the lock is root's; a version written stays; one with no
  `monad.boot`, only tested, goes back to the last written, once a slow service stopped; that one,
  with a failed service, stays; a power cut in a test. `update-hung`: a test that hangs; a version
  before that does not start: one restart, then it stays stopped.
- By hand: no console, with and without `/dev/null`; a PID 1 that ignores the request, with
  `patience` cut to 20 seconds: forced.

## Open points

- Started from an older entry of the menu, the server still goes back to the newest: `switch` to
  the older one first, which makes it the newest.
- Once root kills the guard, or its copy fails, no version goes back: then
  `journalctl --boot --identifier=monad-guard` is empty, or its process is gone.
- A start from the NixOS menu, or a `kexec`, has no guard: the seal alone adds it.
- A `switch` to a version with no `monad.boot.server`, or from before the guard, writes no `kept`:
  the server restarts once, `minutes` later.
- A new guard takes effect one restart after its version, and so does the lock for an account that
  had opened it before.
