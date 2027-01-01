<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The ideas left, and the trials, 2027-01-01

The search of new options stopped here: one line for each idea, what its trial said, and where it stopped. The virtual machines
ran Linux 6.18.71 and the nixpkgs of `flake.lock`; the PC, which ran two trials itself, Linux 7.3.11. It was busy with other work. The trials that are worth running again are in `trials.patch`.

## The trials that gave a number

### Builds that give way

A build-like load, 16 jobs of `gzip`, on 4 processors of a PC, beside a program that wakes 100 times a second, and beside one that
computes without a pause for 6 s. On the PC itself, with no virtual machine. Four rounds in random order; the range is that of the
rounds. Both sides are units of one slice, which is not how a server runs them: there is no "before" of a server here.

| How the build runs | Wait of the waking program, median | 99 of 100 under | The other program gets, of 6 s | The build takes, beside each |
| --- | --- | --- | --- | --- |
| no build | 0.05-0.06 ms | 0.06-1.7 ms | 5.99 s | – |
| two units of one slice, the same weight | 3.1-3.7 ms | 8.0-8.7 ms | 1.7-1.8 s | 7.5-7.8 s, 7.7-7.9 s |
| `CPUSchedulingPolicy` `idle`, in its own unit | 3.1-3.8 ms | 11.1-16.5 ms | 1.6-1.9 s | 7.5-7.9 s, 7.7-7.9 s |
| `CPUWeight=idle` on its unit | 0.01-0.06 ms | 2.0-2.7 ms | 5.96-5.98 s | 7.5-7.9 s, 8.7-9.2 s |

- The weight counts among the units of one slice (`systemd.resource-control.xml`, systemd 262.2). `nix-daemon` is in
  `system.slice`, who enters by SSH in `user.slice`: the daemon needs a slice of its own beside them. Inferred:
  `builds/daemon.nix` tries it on the real daemon, and never ran to its end.

### The first heap of Nix

The evaluation of each host on the PC itself, 6 rounds. Seconds of processor, default against a first heap of 1 GiB: `vader` 5.40 (5.11-5.79) and
4.51 (4.08-5.68), `r2d2` 3.78 and 3.64, `lando` 3.58 and 3.40. By the clock nothing moves: 5.17 and 4.98 s, 4.02 and 4.12, 4.07 and
3.96. The collector takes 0.04 to 0.10 s in all, and the larger heap 67 to 159 MiB more. Dropped.

### `vm.swappiness`

At 60, 100, 150 and 180, three rounds each, on a machine of 2 GiB with zram and one with zswap: 1.2 GiB left idle beside 1.2 GiB of
files read again and again. From the disk 4199 to 4221 MiB, in 7.53 to 7.57 s, at every value (medians). No page went to the swap,
so nothing is known of a machine whose memory is short. Nothing to change today.

### The country of the radio (workstation)

Simulated radios, `General.Country` of iwd taken from the time zone, against today.

| | Today | Told, CH |
| --- | --- | --- |
| channels at 6 GHz, before it joins a network | 0 | 24 |
| a network at 6 GHz alone, two rounds | never found | joined |
| one name at 5 and 6 GHz, three rounds | 5220 MHz | 6135 MHz |
| a search, three rounds | 3.5 s | 4.7 s |

Once it joins a network that says its country, the kernel takes that one by itself. Not verified: which real cards obey, since
some manage the country alone, and the speed.

## The ideas, a line each

| Idea | Where it stopped |
| --- | --- |
| Workstation: a closed lid hibernates when the battery is at 5%, where hibernation was chosen: `HandleLidSwitch = "sleep"`, `suspend` today | read in systemd 262.2 (`logind-action.c`, `sleep.c:403`); its trial is written, and never ran |
| Workstation: with no battery, an NVMe never sleeps: `nvme_core.default_ps_max_latency_us=0` | today Linux lets it sleep after 100 ms idle, and deeper after 2 s (`core.c:69-93`); `wake.py` found no quiet moment in 13 tries: no number |
| Workstation: the fastest rate of the monitor at its own size, where the example configuration of Hyprland takes the preferred one | in a virtual machine a monitor with faster modes ran at 60 Hz; in a public collection of EDID, 22% of 63440 monitors prefer 60 and do 99 or more. Never `highrr`: it picks a smaller size on 68% (a copy of its sort, not Hyprland itself) |
| Workstation: `hibernate.compressor=lz4`; `rcu_nocbs=all` on a battery | trials built, never run |
| Huge pages for every program; a limit to what waits to be written | trials built, never run |
| Server and workstation: `bfq` on a hard disk | one round of a simulated disk: 200 small reads beside a large read in 1.2 s, not 8.5; beside a large write half as many, 51 and not 103. It decides nothing |
| May the hard disks of a server stop? | still waits for a real disk (spec of 2026-12-30); new: on SATA the kernel stops them by itself, with no program (`libata-scsi.c:1107`) |
| The shared read-ahead of the swap, `vm.page-cluster` | the kernel already skips it on zram for a page of one program (`mm/memory.c:4744`): dropped |
| `kernel.split_lock_mitigate=0` and `ntsync` where a disk holds `gaming`; `ttm.pages_limit` where it holds `ai` | no program of today would use them: they wait for the games and for the models |
| `data`, the only copy of the data, power cuts, the distance from the screen, a shingled disk, Windows on the same PC | dropped: no gain measured, or the PC reads it, or already refused |
