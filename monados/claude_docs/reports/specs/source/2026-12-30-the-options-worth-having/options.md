<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The options judged, and the trials, 2026-12-30

The conditions: 1 missing, 2 useful, 3 measured on the most common cases, 4 nothing more. "Read" means that the PC
reads the fact by itself.

## The options of today

| Option | 1 | 2 | 3 | 4 | What I would do |
| --- | --- | --- | --- | --- | --- |
| `audio` | yes | yes | wait after a silence 62 to 0 ms, 0 to 23 wake-ups a second | yes | keep |
| `wifi` | yes | yes | wait of a packet 48 to 0.17 ms; a lost network found after 307 or 67 s | yes | keep |
| `disks.*.holds` | yes | yes | an image in 86778 or 2 pieces, read at 571 or 1591 MiB/s | yes | keep: it owes no other number (the user decided) |
| `hibernation` | yes | yes | none of yes against no: the memory benchmark compares NixOS with monadOS | yes | keep: it turns on a function that the owner wants, more than it tunes |
| `keyboard.layout`, `keyboards` of a person | yes | yes | 22 of 48 keys write another character, `us` against `ch` | yes | keep |
| `bluetooth` | yes | yes | none: the emulator cannot tell the two modes apart | yes | nothing here: reported as it is |
| `desktop` | yes | one value only, so no answer changes anything | none | yes | keep: it says which desktop; it tunes only once a second one exists |
| `battery` | read, in `/sys`; the installer fills it and never asks | yes | in the benchmark of the disks | yes | keep in the host until the hardware report says it; never a question |
| `type` of a disk | read, but when Linux is unsure: then it is asked | yes | each kind has its table | yes | the same |
| `disks`, `set`, `systemSize`, `partner`, `partnerSize`, `fastStack`, `alone` of a server | read or worked out by the installer | yes | `docs/benchmarks/disks-server.md` | yes | keep: they record how the disks were formatted |
| speed or room, asked of a server | yes | yes | speed and room of each way, on the disks in hand | yes | keep |

Outside the rule (the manager session decided, delegated by the user): the facts without which a machine is not born, as its
name, the disk to erase, its person, their keys, the repository, the time zone and `stateVersion`.

The options inside the slices, as `monad.memory.compressed` or `monad.nix.sources`, are set by a role: nobody is asked.

## The two candidates

| | The hard disk at rest | The laptop at the plug |
| --- | --- | --- |
| The question | May the second disk stop when nobody uses it, and make you wait when you open it again? | Does this laptop stay at the plug most of the time? |
| What the PC does not know | whether you accept the wait | how you will use it |
| Where I looked | the disk tells that it spins, not what you accept | `/sys/class/power_supply` tells the wear and the charge, not your plans |
| What changes | `DISK_SPINDOWN_TIMEOUT_ON_AC` of TLP, which the PC has already, with its `hdparm` | `STOP_CHARGE_THRESH_BAT0` of TLP at 80 |
| Before | 3.4 to 5.4 W, always, for a disk of 1 to 3 TB | charged to 100% |
| After, expected | 0.6 to 0.75 W at rest; ready in 10 to 15 s, 17 at most | 80%; less wear, with no number for one PC |
| Whose number | the maker | a study: much wear at 100%, little under 80% |
| The trial that would give it | a real disk, an hour: the watts, the wait, how often it wakes | none: months, on two equal batteries |
| Cost | the wait; each stop counts among the 300,000 the maker allows | a fifth less time away from the plug |
| Condition that fails today | 3, until the trial | 3 |

The user left the disks on battery out of the power profiles (`claude_docs/code/modules/power.md`, "each host's choice, a loss, or no
measured gain"). What changes here: the plug, not the battery, and a person who says yes to the wait. The missing number is the same.

## The candidates left out

| Fact | Where I looked | Fails | Why |
| --- | --- | --- | --- |
| How fast the line sends | the trial below | 1 | the PC reads it from its own uploads, 3 to 13% low; told by a person, 10 on a line of 20 halves the upload, and 40 leaves the ping no better than today, or worse |
| Whose microphone to use in calls, with Bluetooth headphones | WirePlumber takes theirs, 2010 points against 2009 of the PC's own, and the headphones fall from 44.1 or 48 kHz on two channels to 16 on one | 2 | the PC's, chosen once in the sound settings, wins from then on (`find-selected-default-node.lua`, `state-default-nodes.lua`), and monadOS keeps that choice: read, not tried |
| Whether you play with Bluetooth headphones, for less delay and less quality | `bluetooth.profile-preference` | 2 | the same: it acts only until a profile is chosen once, and that is kept (`state-profile.lua`) |
| Whether a server keeps databases or virtual machines | the server role; the kernel | 1 | its services are written in the repo, so monadOS will know when the first one enters; the trial below says what it must not do |
| Whether the parts of the PC will change, to drop the other firmware | the system built: 469 MiB of about 3300 | 4 | it needs a new way to pick firmware, and a part added later would not start: weighed for servers in `40dd3946`, not merged |
| Whether the sources of nixpkgs are used on the PC | ADR 0171: 209 MiB | – | a workstation keeps them, decided there |
| `audio.rates`, fixed or by the song | `/proc/asound`; the trial below | 1, 3 | the card says its rates; what the conversion adds is 143 dB below the sound |
| `journal.mode`, on disk or in memory | `README.md`, "Volatile Logs" | 3 | a matter of privacy, not of speed; in memory a PC that hangs leaves no trace |
| Direct scanout of Hyprland | `render.direct_scanout` | 1 | good or bad for every PC alike: a setting, tried on a real one |
| A program that ends what eats the memory | earlier trials: 62, 41 and 77 s against the 30 wanted | 4 | a new function |
| `ananicy-cpp` | earlier trials: 99 of 100 waits under 3.6 and 11.3 ms without, 7.0 and 4.8 with | 3, 4 | no clear gain, and a new program |
| Where the user is, for the radio of the Wi-Fi | `timeZone` | 1 | already told |
| How much memory the models take from the graphics card | `holds = ai` | 1 | already told |
| Which day and hour the PC is idle | the timers of systemd | 1 | the PC sees it |
| Whether every program can be trusted, to drop the guards of the processor | principles 5 and 16 | – | less secure |
| Whether the disk may skip the encryption for games | `README.md` | – | less protected, and a new format |
| Whether there is a UPS, to write with no barriers | btrfs, `nobarrier` | – | a power supply that breaks loses the file system |
| Quiet or fast at the plug | ADR 0013 | – | the user decided: the maximum |
| Low latency to record music | `claude_docs/code/roles.md` | – | rejected by the user |

## The trials

Each ran in one virtual machine of 4 processors, in under two minutes, with the pinned nixpkgs, `c4761e9`, and Linux 6.18.71;
the PC was busy with other work. One run each: they tell a large difference from none, and are no benchmark.

### The line

Three network namespaces: the PC, a router that sends 20 Mbit/s and queues 1000 packets, a far server at 10 ms. The PC sends for
6 seconds; 30 pings meanwhile. "Told" is `cake` with that `bandwidth`, in the place of today's `fq_codel`.

| Queue of the PC | Upload | Ping, median | 95 of 100 under | Upload speed |
| --- | --- | --- | --- | --- |
| today | none | 10.3 ms | 15.1 ms | – |
| today | one, `bbr` | 20.0 ms | 32.8 ms | 19.0 Mbit/s |
| today | four, `bbr` | 50.8 ms | 54.3 ms | 18.9 Mbit/s |
| today | one, `cubic` | 52.9 ms | 61.3 ms | 19.0 Mbit/s |
| today | UDP at 25 Mbit/s | 615.0 ms | 619.0 ms | 19.3 Mbit/s |
| told 19 | one, `bbr` | 10.9 ms | 13.2 ms | 16.4 Mbit/s |
| told 19 | four, `bbr` | 10.8 ms | 13.4 ms | 17.4 Mbit/s |
| told 19 | one, `cubic` | 11.0 ms | 15.4 ms | 17.8 Mbit/s |
| told 19 | UDP at 25 Mbit/s | 12.9 ms | 27.4 ms | 17.3 Mbit/s |
| told 10, too low | one, `bbr` | 11.1 ms | 13.4 ms | 9.4 Mbit/s |
| told 40, too high | one, `bbr` | 25.0 ms | 33.3 ms | 18.9 Mbit/s |
| told 40, too high | one, `cubic` | 73.5 ms | 78.5 ms | 18.9 Mbit/s |

What the PC reads of its own upload, `delivery_rate` of `ss -tin`, 4 seconds in:

| Line | Read | Of the line |
| --- | --- | --- |
| 5 Mbit/s | 4.6 | 92% |
| 20 Mbit/s | 18.3 | 91% |
| 20 Mbit/s, a program that sends 3 Mbit/s | 19.3 | 97% |
| 100 Mbit/s | 86.9 | 87% |
| 40 Mbit/s, the PC holding its uploads at 19 | 18.2 | 46% |

The last row is the limit of a PC that does it alone: once it holds its uploads it reads its own hold, so it must let go now and then.

### Databases and images on a server

btrfs with `xxhash`, no encryption, each disk 1 GiB of memory. An image of 256 MiB takes 20000 random writes of 4 KiB, the
work of `docs/benchmarks/disks.md` made smaller. "In place" is a folder with `chattr +C`, as `vms` on a workstation.

| Copies | Written | Pieces | Time of the writes |
| --- | --- | --- | --- |
| one | as today | 32084 | 17.8 s |
| one | in place | 2 | 5.8 s |
| two, btrfs RAID1 | as today | 32085 | 15.5 s |
| two, btrfs RAID1 | in place | 2 | 4.4 s |

The reads after that moved from 526 to 1939 MiB/s with no order: not used.

Then one block of 4 KiB is spoiled on one disk of the two, and read 24 times with an empty cache:

| Written | Good answers | Spoiled answers | Errors told | `btrfs scrub` after |
| --- | --- | --- | --- | --- |
| as today | 24 | 0 | 0 | no errors |
| in place | 12 | 12 | 0 | no errors |

In place there is no checksum (`BTRFS_INODE_NODATASUM`), so btrfs cannot tell which copy is right, nor that they differ. The
installer gives btrfs RAID1 to a server with two fast disks or more, and md over dm-integrity, whose checksum lies below, to one
with a single fast disk (`installer/program/internal/layout/layout.go`): there nothing is lost, by the design; not tried here.

### The conversion of the sound

`spa-resample` of PipeWire 1.6.12, quality 4, its default: a tone of 997 Hz at 44.1 kHz made 48 kHz. All that is not the tone is
143.3 dB below it.

### The keys

`xkbcli compile-keymap` of libxkbcommon 1.13.2, `us` and `ch`: of the 48 keys that write, 22 give another character, plain or with
Shift.
