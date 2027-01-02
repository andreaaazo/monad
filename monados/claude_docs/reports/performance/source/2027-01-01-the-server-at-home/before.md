<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Written before any result of the runs 53134927978, 53134931056, 53134934007 (2027-01-01T12:07:32Z)

| Run | The one row that decides | Least gain worth it | Loss not accepted | What refutes me |
| --- | --- | --- | --- | --- |
| cuts | cuts with a fault, of 10, for each journal size | 0 in every size of J | any fault | J with a fault; or D with none (then the check proves nothing) |
| rest | memory of one leg of 64 GiB, by journal size | 64 MiB default to 16 or 8: at least 40 MiB a leg | – | a leg at 64 MiB holds under 50 MiB |
| layers-real, journal | synced writes a second (sw) of the pair, size against 64 | none: it must not lose | sw, lw or rw 10% under J64 | a small journal under J64 by 10% on any of the three |
| layers-hdd, journal | large write (lw) of the pair with the partner on HDD, size against 64 | none: it must not lose | 10% | the same |
| layers-real, read queue | whole wait of a read alone (full50), pairJ-nr against pairJ | 5% | lr -10%, lrcpu +10% | ctx does not fall by about 1 a read |
| layers-real, write queue | random writes (rw), pairJ-nw against pairJ | 10% | lw -10% | – |
| layers | ratio pairJ/plain2 of full50 and rr, tsc against acpi_pm | the ratio moves by more than its A/A | – | QD32 reads stay near 10000 a second on tsc |
| layers-upkeep | ms of a rebuild, cap 2000000 against 200000 | -40% | 99th of a synced-free write during it, twice | – |

# Written before layers-decide and layers-hdd (2027-01-01T12:53:46Z), after one runner of layers-real

- The journal: 4 MiB, or 8 when 4 loses 10% of sw, lw or rw against 64 (median of the ratios inside each run), lone or pair, or of lw with the partner on a hard disk.
- The read queue: full50 of pair-J4-nr at least 5% under pair-J4, and lr of lone-J4-nr not 10% under lone-J4.
- The write queue is out: +5% of rw on the pair, under the 10% asked; -38% of lw on btrfs RAID1.

## Before reopen (2027-01-01T14:44:26Z), after the critic

- Two legs of one slow disk, 64 and 90 GiB, open again after a cut: a journal is out when the later of the two passes 90 s under the load of btrfs, in any run. Under writes scattered by hand over the whole leg it is said, and weighs only between sizes that pass.

## Before layers-mixed (2027-01-01T15:43:57Z)

- A large file with a hard disk as partner, 8 MiB on the NVMe and 64 or 32 on the hard disk: worth it when it is at least 0.90 of both legs at 64 MiB, by the median of the ratios inside each run. Then the array must be made smaller than its legs, so that each leg may have its own journal.

## Before a slower monthly read (2027-01-01T16:15:48Z), with monados-sre-load

- Row that decides: the operations a second of its service on /persist/fast beside one monthly read, over those alone. Today 0.29, the two reads in turn (run 53146985587).
- Worth it: at least 0.70 beside each read, at 100 MiB/s or at 50.
- Losses not accepted: a rebuild or a replaced disk slower, since both obey the same settings; a read of the fast data that takes more than a night.
- Refuted when: no value gives 0.70, or the wait of the service does not fall with the speed.

- Result for the check (53164696503, four runs): 0.72 to 0.74 at 100 MiB/s, half of that disk, 1.7 times the time: past 0.70. For the scrub: the speed was not held, asked again.

## Before the limit of the scrub (2027-01-01T18:50:29Z)

- md holds its check at 200 MB/s by itself; the scrub takes the whole disk. Candidate: `--limit 200M` for every scrub.
- Row that decides: the operations of a service beside a scrub held at half of its disk, over those alone (trial/load-scrub-2, 59ba503c). Worth it: 0.70 or more. Today 0.16 to 0.32.
- Losses not accepted: a replace held at that speed; a scrub that no longer ends in a night on an SSD of 4 TB (5.6 h at 200 MB/s).
- Not known: a hard disk, whose speed is about the limit.

- Result (53183327320, one pair): as it is 0.17; at half of the disk 1.3, read as "no cost seen". Past 0.70: it enters. 200 MB/s on a faster disk was not tried.

## Result of the whole role on #772 (53186447890, one pair)

- Expected: 160 MiB past plain NixOS, 228 with zram at its cap. Found: 156 and 155, 224 and 223.

## Before layers-programs (2027-01-01T22:31:27Z)

- Question: why are programs written to an NVMe and its hard disk slower with #876 (8 and 32 MiB) than today (20 and 20 in this benchmark), when a large file is not.
- Row that decides: pw, MiB/s, of mix-8-32, mix-20-32 and mix-32-32 over mix-20-20. A size is good when its median is at least 0.90 of it, for pw and lw both; then the limits 0.40 and 0.25 hold on every processor of the twelve pairs.
- If no size of the two legs gives 0.90 for pw, the cause is elsewhere in #876: compare with and without the read queue.
- Refuted when: mix-8-32 itself gives 0.90. Then the trial does not show what disks-server shows, and says nothing.

## Before layers-slow (2027-01-01T23:56:20Z)

- Questions: two hard disks at 8 MiB, as main formats them since #876, against 64; 48 and 56 MiB on a hard disk beside an NVMe of 8; 8 against 64 on a lone SATA SSD, and on one beside a hard disk.
- Row that decides: the programs and the large file written, over the same disks with 64. A size is good at 0.90 or more by the median, for both.
- What follows: two hard disks under 0.90 at 8 go back to 64 only if the memory can be paid, which is a decision of its own; 56 at 0.90 or more takes the role with a partner and two disks to 250 MiB, inside S18; an SSD at 0.90 or more may have 8. Until then every slow disk in use keeps 64, as the manager asked after this was written.
- Refuted when: nvme-hdd-8-32 is at 0.90 or more of nvme-hdd-8-64. Then this trial does not show what 53210090940 showed.

- Result (53219529146, two pairs): two hard disks at 8, 0.60 and 0.63: under, they keep 64. 56 beside an NVMe, 1.02 and 1.00: past 0.90, but 32 held 0.93 for the large file, so by the last line that row proves nothing: not taken. A lone SATA SSD at 8, 1.14 and 1.00: good, not in this work, since its hour had passed.
