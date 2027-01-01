<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What only the first real servers say

`installer/first-servers.md`, walked once, before any file: each number that no virtual machine gives, beside ours and the
choice that it refutes. The guide sends there after step 7 at home, and after step 2 in the cloud. What the benchmarks do
say: `claude_docs/code/benchmarks/green.md`.

## Why so

- Each step reads, or writes a file of its own and deletes it. What can ask to install again comes before any file.
- The cut counts on the ESP of each disk too: it alone is on one disk with no mirror, so a number lower than the one printed
  names the disk whose flush lied (`fat_file_fsync` sends one). On the system and the fast data the other copy, or the
  resync of md, would hide it.
- It writes over one block of a file made before, in a folder of its own, so a cut touches no entry of what starts. A `sync`
  of all comes first: that of a file on vfat does not keep its new folder (trial).
- No disk is taken out for it: with one out the fast data are not mounted, and a write to them falls on the system
  (ADR 0035), and two cuts with a different one out make two halves.
- The health is read three times: the writes of the page itself are not those of a day of rest.
- The system has dm-integrity, and the fast data of two fast disks has not: both written in one reading say what it costs
  there, with no raw disk to write on. Ours: the 82 kept runs of `bench:disks-server`, whose flushes cost nothing.
- The queue of dm-crypt on reads is judged by reading the system before and after LUKS. To turn it on and off wants the
  passphrase, and once the header keeps the flag only a write of the header takes it off (cryptsetup 2.8.9).
- A disk of the large data holds a spare of the system, which md leaves alone (`md_update_sb`, `md.c`), so it may sleep; one
  that holds the system in use never does.
- Port 22 is tried, not `ssh`, which would ask the passphrase of its key at each try.
- The numbers go in the page itself: with no serial number they are of no machine of the owner.
- `noise` takes the `PATH` of who types it, since a unit has none of these programs, and keeps its `$` from systemd.
- Left out: a flush in the cloud, where a restart leaves the cache of the provider whole; `turbostat`, a download.

## Tests

- `steps`, in `installer/tests.nix`: the steps of the guide that the page calls by number.
- `test-programs`: each program that its commands name is on the server that types it. One after `nixpkgs#` is fetched then, and a
  path names none.

## Open points

- No command of it ran on a real server. In a virtual machine all ran but the meter, the download of the
  tools, and the sleep of a disk, which QEMU denies. Of two disks, the one made to drop its writes read 17 once the
  screen said 55, the other 56 (trial).
- 90%, 10% and two seconds are proposed; 45% is the design's, and 28% our worst run. The first numbers judge them too.
- The 65 MiB of each disk become 9 once the journal is made smaller.
