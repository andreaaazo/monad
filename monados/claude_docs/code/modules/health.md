<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Health

## Files

| File | What it holds |
| --- | --- |
| `options.nix` | the schema: the switch |
| `login.nix` | the PAM rules of `login` and `sshd`, 30 after `motd`; the kinds of file system to read |
| `greeting.nix`, `greeting-test.nix` | what the rule runs; each of its answers, with programs that lie or hang |
| `tests.nix` | its unit tests: the rule on each role |
| `vm-test/` | a server whose board lost the time, alone, then beside one plain time server, enough here alone; two services that fail; a disk that fills. A person of `wheel` types each command as it is printed |

## How it works

- `modules/health/`: turned on for every server by `roles/base.nix`, since nothing else tells its owner: no alerts (ADR
  0035). A workstation leaves it off. A slice, and not a line of `monad-disks status`, which the cloud does not have
  (ADR 0206). The order of all that a login says: `login.md`.
- Three questions, asked at once, each as `nobody`:

  | Line | Who answers | A fault |
  | --- | --- | --- |
  | `services` | `systemctl list-units` | a unit `failed`, or one that waits to start again after it ended (`auto-restart`) |
  | `clock` | `timedatectl`, which reads the kernel | fewer than two time servers (`network/time.md`) confirmed it since the start, or for about nine hours |
  | `space` | `findmnt` | a file system on a disk with less than a tenth of its room left |

- With none it says one line, `services, clock, space: no fault`; when it dies, `not known` (`login.md`).
- Under `services`, what each unit is for, its `Description`: that of `nix-leftovers` says that no cleanup runs.
- Each line ends with the command that says more, quoted as Bash wants it: the name of a unit holds `\x2d`, and the one
  of `/` starts with a dash.
- A program that fails, or gives no answer in two seconds, is `not known`, with the command to look. One that does not
  stop, as on a mute disk, is left after three, and the others are still said: five seconds at worst.

## The clock

- The flag of the kernel, not chrony's: `chronyc tracking` still says `Normal` when no server has answered for days
  (`sources.c`, chrony 4.9). The kernel adds 500 µs a second to the error it was told, and past 16 s nobody confirms the
  time (`timedated.c`, systemd 262.2): 8.9 hours after the last answer.
- chronyd clears that flag only with `rtcsync` (`sys_timex.c`), a line of free text that `network` gives: the slice asserts
  it, or each login would call a right clock wrong for ever. It matches the line as chronyd does (`conf.c`, `cmdparse.c`;
  trial): any case, any white space around it, no comment and no argument; nixpkgs' own match takes spaces before it alone.
  Two limits: `-x` in `extraFlags` passes, though chronyd then leaves the clock alone, and an `rtcsync` that `include` reaches
  is refused.
- Its line shows the time of the machine with its zone, the `timeZone` of the host, so that a wrong one is seen at once, and
  a right one in UTC is not called wrong. The command shows the four servers and which was reached: `chronyd` and
  `systemd-resolved` write nothing of the cause (trial).
- A board that lost the time mends by itself, once two servers answer (`network/time.md`). The owner waits an hour, as long as
  chronyd may take to leave a dead address, then sets the time by hand and restarts it.
- In the first seconds of a start it is a fault too: the line is true then.

## The room

- Each file system once, by its device: on btrfs each subvolume is a mount of its own, and the command names them all,
  since `du --one-file-system` stops at each.
- Only the kinds of file system that `fileSystems` puts on a disk, so a network share that hangs does not count. A stick
  of one of those kinds, mounted by hand, does.
- Of btrfs the kernel gives 0 left when its metadata have no room (`btrfs_statfs`), so that is seen too.
- A tenth, not a setting: under it btrfs slows and a new version of the system may not fit. Not measured.

## Open points

- After its host stopped a machine, `clock` says no fault while the clock is behind, until chrony believes the new answers: 6 to
  30 minutes, an estimate (`network/paused.md`).
- A unit that starts again within milliseconds is seen only while it waits.
- After a dead disk it also names the units that failed with it, which `disks` has said.
- A disk that hangs for real is not tried: the test hangs the program.
