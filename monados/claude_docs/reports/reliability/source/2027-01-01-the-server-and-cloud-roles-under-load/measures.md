<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# What the two roles do under load, each run

monadOS Compare, 2027-01-01. Each row is one phase of 250 seconds of one run; two runs on one runner make a pair, in turned order. An
entry is a new SSH connection that reads the state and does one `sudo` that syncs a line, begun every 12.5 seconds, 7 in a leak; one
refused or past 20 seconds counts as 20. "Nobody let in" is the longest time between two logins that succeed.

The machines are the whole roles on their own disks, held by QEMU: the cloud at 3000 operations and 125 MiB a second, 2 GiB; one hard
disk at 120 and 200, 4 GiB; two fast ones at 5000 and 200, 4 GiB. A hard disk so held has no seeks.

To run one again: apply `load.patch` on `b101372a`, write the setting in `roles/benchmark/load/tried` and the phases in `parts`, and
start the workflow on the two commits. The monthly reads are in `monthly.patch`, on the form of the trial before, with the part
`monthly`.

## Measures worth keeping

| Measure | Guards | Limit, from | Noise, base = head | CI, memory | Held by |
| --- | --- | --- | --- | --- | --- |
| Seconds from the swap full to the kill | `monad.memory.endsThrashing` | 10: with it 1 to 7 once the swap is full, at some 130 s; without, 14 to 79 | not measured apart | 3 min, 2 GiB | `bench:memory`, one more program beside a held disk |
| Entries beside a build, a busy disk and short memory | ADR 0252 | 20 s, its text | worst 1.5 and 1.9 s in the cloud | 4 min, 2 GiB | a step of `update-cloud`: it passes or fails |
| The way back, loaded and on a full disk | ADR 0151 | its minutes and 30 s | 62 to 65 s for 60 | 2 min each, 2 GiB | a step of `update-cloud` |

Not worth it: each load alone, never near the limit; the work of a service beside a rebuild, with no service to have a limit; a service
asleep beside a large read, which no setting moved.

## The runs

| Machine | Setting | Phase | Nobody let in, s | Failed | Median, s | Worst, s | Builds | Service, op/s | Killed by the kernel or oomd, at s |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | rest | 12.6 | 0 of 21 | 0.38 | 0.42 | – | – | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | disk at half | 12.6 | 0 of 21 | 0.41 | 0.46 | – | 1500 | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | disk at its most | 12.7 | 0 of 21 | 0.45 | 0.49 | – | 2616 | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | build | 12.7 | 0 of 21 | 0.61 | 0.74 | 8 | – | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | all at once | 13.1 | 0 of 21 | 1.3 | 1.53 | 4 | 2444 | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | a service that leaks | 34.1 | 2 of 36 | 0.66 | 20 | – | 2159 | 82, 166 |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | way back | 12.6 | 0 of 22 | 0.39 | 0.42 | – | – | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | full | 12.6 | 0 of 21 | 0.41 | 0.49 | 0 | – | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | way back, full | 12.6 | 0 of 22 | 0.39 | 0.46 | – | – | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | way back, loaded | 12.9 | 0 of 22 | 0.64 | 1.06 | – | 2679 | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | rest | 12.6 | 0 of 21 | 0.39 | 0.42 | – | – | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | disk at half | 12.6 | 0 of 21 | 0.41 | 0.43 | – | 1500 | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | disk at its most | 12.7 | 0 of 21 | 0.44 | 0.48 | – | 2629 | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | build | 12.8 | 0 of 21 | 0.6 | 0.74 | 8 | – | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | all at once | 13.0 | 0 of 22 | 1.22 | 1.91 | 4 | 2428 | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | a service that leaks | 43.0 | 6 of 36 | 0.59 | 20 | – | 2171 | 107, 190 |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | way back | 12.6 | 0 of 21 | 0.38 | 0.41 | – | – | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | full | 12.6 | 0 of 21 | 0.41 | 0.56 | 0 | – | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | way back, full | 12.6 | 0 of 22 | 0.39 | 0.46 | – | – | – |
| the cloud, 2 GiB | as it is, run 53157113356, pair 1 | way back, loaded | 12.8 | 0 of 22 | 0.67 | 1.0 | – | 2672 | – |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | rest | 12.7 | 0 of 21 | 0.52 | 0.63 | – | – | – |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | disk at half | 12.7 | 0 of 22 | 0.51 | 0.56 | – | 60 | – |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | disk at its most | 12.7 | 0 of 22 | 0.73 | 3.88 | – | 102 | – |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | build | 12.8 | 0 of 22 | 0.81 | 1.43 | 6 | – | – |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | all at once | 17.4 | 0 of 22 | 2.85 | 9.09 | 0 | 99 | – |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | a service that leaks | 84.8 | 12 of 36 | 4.47 | 20 | – | 74 | 182 |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | rest | 12.7 | 0 of 21 | 0.51 | 2.68 | – | – | – |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | disk at half | 12.7 | 0 of 22 | 0.5 | 2.16 | – | 60 | – |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | disk at its most | 12.7 | 0 of 22 | 0.69 | 3.12 | – | 100 | – |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | build | 12.7 | 0 of 22 | 0.84 | 1.85 | 6 | – | – |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | all at once | 19.4 | 0 of 22 | 2.66 | 8.39 | 0 | 100 | – |
| one hard disk, 4 GiB | as it is, run 53146982116, pair 1 | a service that leaks | 181.5 | 21 of 36 | 20.0 | 20 | – | 44 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | rest | 12.7 | 0 of 21 | 0.56 | 0.63 | – | – | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | disk at half | 12.8 | 0 of 22 | 0.67 | 0.72 | – | 2500 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | disk at its most | 12.8 | 0 of 22 | 0.77 | 0.86 | – | 4568 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | build | 12.9 | 0 of 21 | 0.87 | 1.0 | 7 | – | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | all at once | 13.1 | 0 of 21 | 1.23 | 1.73 | 3 | 4406 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | a service that leaks | 7.5 | 0 of 36 | 0.52 | 1.41 | – | 4338 | 140 |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | disks at their most | 12.8 | 0 of 21 | 0.78 | 0.87 | – | 4470 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | scrub and check | 12.9 | 0 of 21 | 0.85 | 1.03 | – | 1286 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | system mirror degraded | 12.9 | 0 of 21 | 0.75 | 0.86 | – | 4573 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | system mirror rebuilt | 12.8 | 0 of 22 | 0.92 | 1.15 | – | 1030 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | rest | 12.7 | 0 of 21 | 0.53 | 0.58 | – | – | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | disk at half | 12.8 | 0 of 22 | 0.63 | 0.7 | – | 2500 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | disk at its most | 12.9 | 0 of 22 | 0.72 | 0.87 | – | 4575 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | build | 12.9 | 0 of 22 | 0.84 | 0.94 | 7 | – | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | all at once | 13.1 | 0 of 21 | 1.21 | 1.7 | 3 | 4487 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | a service that leaks | 9.0 | 0 of 36 | 0.5 | 2.89 | – | 4287 | 142 |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | disks at their most | 12.8 | 0 of 22 | 0.75 | 0.82 | – | 4412 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | scrub and check | 12.9 | 0 of 21 | 0.83 | 1.02 | – | 1293 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | system mirror degraded | 12.9 | 0 of 22 | 0.73 | 0.77 | – | 4594 | – |
| two fast disks, 4 GiB | as it is, run 53146985587, pair 1 | system mirror rebuilt | 12.7 | 0 of 22 | 0.94 | 1.36 | – | 1121 | – |
| one hard disk, 4 GiB | as it is, run 53161049657, pair 1 | build | 12.7 | 0 of 21 | 0.66 | 0.73 | 7 | – | – |
| one hard disk, 4 GiB | as it is, run 53161049657, pair 1 | all at once | 18.4 | 0 of 22 | 2.23 | 8.49 | 0 | 100 | – |
| one hard disk, 4 GiB | as it is, run 53161049657, pair 1 | a service that leaks | 67.8 | 8 of 36 | 0.43 | 20 | – | 88 | 164 |
| one hard disk, 4 GiB | as it is, run 53161049657, pair 1 | a service that leaks, the disk free | 19.3 | 1 of 36 | 0.34 | 20 | – | – | 145 |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53161049657, pair 1 | build | 12.8 | 0 of 21 | 0.7 | 2.43 | 7 | – | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53161049657, pair 1 | all at once | 16.6 | 0 of 21 | 2.58 | 5.66 | 0 | 101 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53161049657, pair 1 | a service that leaks | 31.1 | 5 of 36 | 0.66 | 20 | – | 94 | 137 |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53161049657, pair 1 | a service that leaks, the disk free | 10.4 | 0 of 36 | 0.3 | 4.93 | – | – | 132 |
| one hard disk, 4 GiB | as it is, run 53161049657, pair 2 | build | 12.7 | 0 of 22 | 0.62 | 0.76 | 8 | – | – |
| one hard disk, 4 GiB | as it is, run 53161049657, pair 2 | all at once | 15.8 | 0 of 21 | 3.37 | 9.11 | 0 | 97 | – |
| one hard disk, 4 GiB | as it is, run 53161049657, pair 2 | a service that leaks | 102.9 | 18 of 36 | 19.73 | 20 | – | 65 | 209 |
| one hard disk, 4 GiB | as it is, run 53161049657, pair 2 | a service that leaks, the disk free | 25.0 | 1 of 36 | 0.29 | 20 | – | – | 149 |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53161049657, pair 2 | build | 12.8 | 0 of 21 | 0.63 | 4.96 | 9 | – | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53161049657, pair 2 | all at once | 18.5 | 0 of 21 | 2.77 | 9.32 | 0 | 97 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53161049657, pair 2 | a service that leaks | 40.1 | 7 of 36 | 0.53 | 20 | – | 87 | 136 |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53161049657, pair 2 | a service that leaks, the disk free | 12.4 | 0 of 36 | 0.32 | 6.68 | – | – | 131 |
| one hard disk, 4 GiB | as it is, run 53161056174, pair 1 | build | 12.8 | 0 of 22 | 0.71 | 1.82 | 7 | – | – |
| one hard disk, 4 GiB | as it is, run 53161056174, pair 1 | all at once | 16.7 | 0 of 22 | 2.25 | 5.29 | 0 | 101 | – |
| one hard disk, 4 GiB | as it is, run 53161056174, pair 1 | a service that leaks | 69.1 | 9 of 36 | 0.68 | 20 | – | 79 | 171 |
| one hard disk, 4 GiB | as it is, run 53161056174, pair 1 | a service that leaks, the disk free | 20.7 | 0 of 36 | 0.43 | 15.65 | – | – | 144 |
| one hard disk, 4 GiB | systemd-oomd on the swap, run 53161056174, pair 1 | build | 12.7 | 0 of 22 | 0.73 | 1.31 | 7 | – | – |
| one hard disk, 4 GiB | systemd-oomd on the swap, run 53161056174, pair 1 | all at once | 18.8 | 0 of 22 | 2.78 | 7.4 | 0 | 100 | – |
| one hard disk, 4 GiB | systemd-oomd on the swap, run 53161056174, pair 1 | a service that leaks | 45.8 | 6 of 36 | 0.81 | 20 | – | 91 | 123 |
| one hard disk, 4 GiB | systemd-oomd on the swap, run 53161056174, pair 1 | a service that leaks, the disk free | 13.1 | 0 of 36 | 0.33 | 9.05 | – | – | 124 |
| one hard disk, 4 GiB | as it is, run 53161056174, pair 2 | build | 12.7 | 0 of 22 | 0.69 | 2.44 | 6 | – | – |
| one hard disk, 4 GiB | as it is, run 53161056174, pair 2 | all at once | 17.3 | 0 of 21 | 2.39 | 7.07 | 0 | 102 | – |
| one hard disk, 4 GiB | as it is, run 53161056174, pair 2 | a service that leaks | 90.7 | 12 of 36 | 2.1 | 20 | – | 79 | 177 |
| one hard disk, 4 GiB | as it is, run 53161056174, pair 2 | a service that leaks, the disk free | 49.6 | 6 of 36 | 0.33 | 20 | – | – | 173 |
| one hard disk, 4 GiB | systemd-oomd on the swap, run 53161056174, pair 2 | build | 12.9 | 0 of 22 | 0.67 | 4.11 | 6 | – | – |
| one hard disk, 4 GiB | systemd-oomd on the swap, run 53161056174, pair 2 | all at once | 15.7 | 0 of 21 | 3.31 | 7.68 | 0 | 101 | – |
| one hard disk, 4 GiB | systemd-oomd on the swap, run 53161056174, pair 2 | a service that leaks | 27.4 | 1 of 36 | 0.54 | 20 | – | 97 | 125 |
| one hard disk, 4 GiB | systemd-oomd on the swap, run 53161056174, pair 2 | a service that leaks, the disk free | 11.2 | 0 of 36 | 0.32 | 7.32 | – | – | 126 |
| one hard disk, 4 GiB | as it is, run 53161061424, pair 1 | build | 12.8 | 0 of 22 | 0.61 | 1.52 | 7 | – | – |
| one hard disk, 4 GiB | as it is, run 53161061424, pair 1 | all at once | 18.4 | 0 of 21 | 2.87 | 8.37 | 0 | 99 | – |
| one hard disk, 4 GiB | as it is, run 53161061424, pair 1 | a service that leaks | 83.7 | 15 of 36 | 5.71 | 20 | – | 71 | 188 |
| one hard disk, 4 GiB | as it is, run 53161061424, pair 1 | a service that leaks, the disk free | 28.2 | 1 of 36 | 0.37 | 20 | – | – | 151 |
| one hard disk, 4 GiB | systemd-oomd on the pressure, run 53161061424, pair 1 | build | 12.7 | 0 of 22 | 0.7 | 1.37 | 7 | – | – |
| one hard disk, 4 GiB | systemd-oomd on the pressure, run 53161061424, pair 1 | all at once | 17.3 | 0 of 21 | 2.28 | 6.27 | 0 | 98 | – |
| one hard disk, 4 GiB | systemd-oomd on the pressure, run 53161061424, pair 1 | a service that leaks | 69.2 | 10 of 36 | 0.57 | 20 | – | 80 | 167 |
| one hard disk, 4 GiB | systemd-oomd on the pressure, run 53161061424, pair 1 | a service that leaks, the disk free | 36.6 | 4 of 36 | 0.33 | 20 | – | – | 160 |
| one hard disk, 4 GiB | as it is, run 53161061424, pair 2 | build | 12.7 | 0 of 22 | 0.83 | 1.81 | 6 | – | – |
| one hard disk, 4 GiB | as it is, run 53161061424, pair 2 | all at once | 17.6 | 0 of 22 | 2.39 | 9.66 | 0 | 98 | – |
| one hard disk, 4 GiB | as it is, run 53161061424, pair 2 | a service that leaks | 108.1 | 13 of 36 | 7.38 | 20 | – | 70 | 194 |
| one hard disk, 4 GiB | as it is, run 53161061424, pair 2 | a service that leaks, the disk free | 20.8 | 0 of 36 | 0.37 | 16.63 | – | – | 145 |
| one hard disk, 4 GiB | systemd-oomd on the pressure, run 53161061424, pair 2 | build | 12.8 | 0 of 22 | 0.79 | 1.48 | 6 | – | – |
| one hard disk, 4 GiB | systemd-oomd on the pressure, run 53161061424, pair 2 | all at once | 22.6 | 0 of 22 | 2.11 | 11.97 | 0 | 99 | – |
| one hard disk, 4 GiB | systemd-oomd on the pressure, run 53161061424, pair 2 | a service that leaks | 164.0 | 22 of 36 | 20.0 | 20 | – | 45 | – |
| one hard disk, 4 GiB | systemd-oomd on the pressure, run 53161061424, pair 2 | a service that leaks, the disk free | 40.5 | 3 of 36 | 0.34 | 20 | – | – | 156 |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 1 | build | 12.7 | 0 of 21 | 0.68 | 1.61 | 8 | – | – |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 1 | all at once | 19.0 | 0 of 21 | 2.11 | 8.35 | 0 | 97 | – |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 1 | a service that leaks | 88.6 | 14 of 36 | 3.57 | 20 | – | 78 | 175 |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 1 | a service that leaks, the disk free | 32.9 | 2 of 36 | 0.32 | 20 | – | – | 157 |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 1 | a service that leaks, data that do not shrink | 118.9 | 14 of 36 | 0.55 | 20 | – | 69 | 160 |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 1 | a large file read beside a service asleep | 19.9 | 0 of 21 | 3.01 | 8.57 | – | – | – |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 1 | build | 12.7 | 0 of 21 | 0.68 | 1.36 | 8 | – | – |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 1 | all at once | 18.6 | 0 of 21 | 2.41 | 7.11 | 0 | 98 | – |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 1 | a service that leaks | 60.0 | 9 of 36 | 0.57 | 20 | – | 83 | 167 |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 1 | a service that leaks, the disk free | 33.9 | 2 of 36 | 0.33 | 20 | – | – | 156 |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 1 | a service that leaks, data that do not shrink | 123.6 | 14 of 36 | 1.08 | 20 | – | 67 | 166 |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 1 | a large file read beside a service asleep | 21.3 | 0 of 21 | 2.8 | 9.49 | – | – | – |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 2 | build | 12.8 | 0 of 21 | 0.63 | 0.91 | 9 | – | – |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 2 | all at once | 18.6 | 0 of 22 | 2.71 | 9.51 | 0 | 97 | – |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 2 | a service that leaks | 87.5 | 13 of 36 | 6.14 | 20 | – | 70 | 192 |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 2 | a service that leaks, the disk free | 27.5 | 1 of 36 | 0.34 | 20 | – | – | 151 |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 2 | a service that leaks, data that do not shrink | 89.9 | 15 of 36 | 1.52 | 20 | – | 67 | 101 |
| one hard disk, 4 GiB | as it is, run 53171777298, pair 2 | a large file read beside a service asleep | 19.9 | 0 of 22 | 2.79 | 7.99 | – | – | – |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 2 | build | 12.8 | 0 of 21 | 0.68 | 1.34 | 8 | – | – |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 2 | all at once | 15.8 | 0 of 21 | 2.1 | 6.6 | 0 | 98 | – |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 2 | a service that leaks | 91.8 | 12 of 36 | 6.27 | 20 | – | 78 | 179 |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 2 | a service that leaks, the disk free | 25.8 | 1 of 36 | 0.3 | 20 | – | – | 148 |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 2 | a service that leaks, data that do not shrink | 57.6 | 10 of 36 | 0.51 | 20 | – | 84 | 96, 222 |
| one hard disk, 4 GiB | vm.swappiness 200, run 53171777298, pair 2 | a large file read beside a service asleep | 20.9 | 0 of 21 | 2.88 | 9.25 | – | – | – |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 1 | build | 12.7 | 0 of 21 | 0.78 | 2.13 | 7 | – | – |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 1 | all at once | 18.3 | 0 of 21 | 2.4 | 8.25 | 0 | 98 | – |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 1 | a service that leaks | 75.6 | 11 of 36 | 1.19 | 20 | – | 83 | 166 |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 1 | a service that leaks, the disk free | 30.3 | 2 of 36 | 0.34 | 20 | – | – | 155 |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 1 | a service that leaks, data that do not shrink | 60.8 | 13 of 36 | 0.5 | 20 | – | 79 | 112, 237 |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 1 | a large file read beside a service asleep | 21.4 | 0 of 21 | 2.92 | 9.54 | – | – | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 1 | build | 12.7 | 0 of 22 | 0.73 | 1.55 | 7 | – | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 1 | all at once | 21.3 | 0 of 22 | 2.54 | 10.24 | 0 | 94 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 1 | a service that leaks | 42.7 | 6 of 36 | 0.56 | 20 | – | 89 | 135 |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 1 | a service that leaks, the disk free | 9.1 | 0 of 36 | 0.34 | 6.98 | – | – | 132 |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 1 | a service that leaks, data that do not shrink | 40.7 | 6 of 36 | 0.5 | 20 | – | 90 | 87, 194 |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 1 | a large file read beside a service asleep | 19.9 | 0 of 21 | 2.9 | 8.46 | – | – | – |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 2 | build | 12.8 | 0 of 21 | 0.7 | 1.02 | 8 | – | – |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 2 | all at once | 17.3 | 0 of 22 | 2.59 | 9.21 | 0 | 96 | – |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 2 | a service that leaks | 75.5 | 10 of 36 | 0.93 | 20 | – | 82 | 163 |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 2 | a service that leaks, the disk free | 23.4 | 0 of 36 | 0.33 | 18.55 | – | – | 146 |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 2 | a service that leaks, data that do not shrink | 123.4 | 15 of 36 | 0.6 | 20 | – | 59 | 95 |
| one hard disk, 4 GiB | as it is, run 53171784183, pair 2 | a large file read beside a service asleep | 20.4 | 0 of 22 | 2.85 | 8.74 | – | – | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 2 | build | 12.7 | 0 of 22 | 0.71 | 1.8 | 8 | – | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 2 | all at once | 18.6 | 0 of 21 | 2.4 | 6.96 | 0 | 100 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 2 | a service that leaks | 39.4 | 6 of 36 | 0.48 | 20 | – | 91 | 135 |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 2 | a service that leaks, the disk free | 11.5 | 0 of 36 | 0.35 | 6.99 | – | – | 135 |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 2 | a service that leaks, data that do not shrink | 49.7 | 5 of 36 | 0.46 | 20 | – | 90 | 94, 196 |
| one hard disk, 4 GiB | min_ttl_ms 1000, vm.swappiness 200, run 53171784183, pair 2 | a large file read beside a service asleep | 20.5 | 0 of 21 | 2.89 | 8.94 | – | – | – |
| one hard disk, 4 GiB | as it is, run 53183169094, pair 1 | build | 12.9 | 0 of 22 | 0.86 | 5.9 | 6 | – | – |
| one hard disk, 4 GiB | as it is, run 53183169094, pair 1 | all at once | 17.2 | 0 of 22 | 2.21 | 6.4 | 0 | 99 | – |
| one hard disk, 4 GiB | as it is, run 53183169094, pair 1 | a service that leaks | 89.1 | 12 of 36 | 3.83 | 20 | – | 78 | 180 |
| one hard disk, 4 GiB | as it is, run 53183169094, pair 1 | a service that leaks, the disk free | 23.2 | 2 of 36 | 0.4 | 20 | – | – | 151 |
| one hard disk, 4 GiB | as it is, run 53183169094, pair 1 | a service that leaks, data that do not shrink | 129.9 | 15 of 36 | 3.16 | 20 | – | 64 | 173 |
| one hard disk, 4 GiB | memory.min, run 53183169094, pair 1 | build | 12.7 | 0 of 22 | 0.9 | 6.1 | 6 | – | – |
| one hard disk, 4 GiB | memory.min, run 53183169094, pair 1 | all at once | 19.0 | 0 of 22 | 1.18 | 7.47 | 0 | 100 | – |
| one hard disk, 4 GiB | memory.min, run 53183169094, pair 1 | a service that leaks | 17.8 | 1 of 36 | 0.55 | 20 | – | 93 | 141 |
| one hard disk, 4 GiB | memory.min, run 53183169094, pair 1 | a service that leaks, the disk free | 11.6 | 0 of 36 | 0.38 | 5.35 | – | – | 136 |
| one hard disk, 4 GiB | memory.min, run 53183169094, pair 1 | a service that leaks, data that do not shrink | 43.6 | 3 of 36 | 0.57 | 20 | – | 88 | 95, 206 |
| one hard disk, 4 GiB | as it is, run 53183169094, pair 2 | build | 12.9 | 0 of 21 | 0.76 | 4.36 | 7 | – | – |
| one hard disk, 4 GiB | as it is, run 53183169094, pair 2 | all at once | 21.7 | 0 of 22 | 3.05 | 14.28 | 0 | 95 | – |
| one hard disk, 4 GiB | as it is, run 53183169094, pair 2 | a service that leaks | 83.6 | 13 of 36 | 4.9 | 20 | – | 74 | 185 |
| one hard disk, 4 GiB | as it is, run 53183169094, pair 2 | a service that leaks, the disk free | 25.3 | 2 of 36 | 0.34 | 20 | – | – | 153 |
| one hard disk, 4 GiB | as it is, run 53183169094, pair 2 | a service that leaks, data that do not shrink | 153.1 | 19 of 36 | 20.0 | 20 | – | 59 | 188 |
| one hard disk, 4 GiB | memory.min, run 53183169094, pair 2 | build | 12.7 | 0 of 22 | 0.57 | 1.51 | 7 | – | – |
| one hard disk, 4 GiB | memory.min, run 53183169094, pair 2 | all at once | 20.5 | 0 of 21 | 1.19 | 10.17 | 0 | 100 | – |
| one hard disk, 4 GiB | memory.min, run 53183169094, pair 2 | a service that leaks | 26.3 | 1 of 36 | 0.52 | 20 | – | 90 | 146 |
| one hard disk, 4 GiB | memory.min, run 53183169094, pair 2 | a service that leaks, the disk free | 8.1 | 0 of 36 | 0.32 | 2.39 | – | – | 134 |
| one hard disk, 4 GiB | memory.min, run 53183169094, pair 2 | a service that leaks, data that do not shrink | 44.3 | 4 of 36 | 0.49 | 20 | – | 88 | 97, 211 |
| one hard disk, 4 GiB | as it is, run 53183175861, pair 1 | build | 12.8 | 0 of 21 | 0.71 | 6.55 | 6 | – | – |
| one hard disk, 4 GiB | as it is, run 53183175861, pair 1 | all at once | 17.7 | 0 of 22 | 2.82 | 6.61 | 0 | 103 | – |
| one hard disk, 4 GiB | as it is, run 53183175861, pair 1 | a service that leaks | 79.3 | 14 of 36 | 2.82 | 20 | – | 79 | 185 |
| one hard disk, 4 GiB | as it is, run 53183175861, pair 1 | a service that leaks, the disk free | 29.2 | 1 of 36 | 0.33 | 20 | – | – | 153 |
| one hard disk, 4 GiB | as it is, run 53183175861, pair 1 | a service that leaks, data that do not shrink | 153.9 | 19 of 36 | 20.0 | 20 | – | 55 | 199 |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53183175861, pair 1 | build | 12.7 | 0 of 22 | 0.71 | 3.03 | 6 | – | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53183175861, pair 1 | all at once | 17.0 | 0 of 21 | 1.0 | 5.88 | 0 | 104 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53183175861, pair 1 | a service that leaks | 18.5 | 1 of 36 | 0.51 | 20 | – | 102 | 130 |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53183175861, pair 1 | a service that leaks, the disk free | 8.9 | 0 of 36 | 0.29 | 2.75 | – | – | 129 |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53183175861, pair 1 | a service that leaks, data that do not shrink | 30.4 | 1 of 36 | 0.49 | 20 | – | 100 | 86, 190 |
| one hard disk, 4 GiB | as it is, run 53183175861, pair 2 | build | 12.7 | 0 of 21 | 0.68 | 2.03 | 7 | – | – |
| one hard disk, 4 GiB | as it is, run 53183175861, pair 2 | all at once | 21.1 | 0 of 22 | 3.98 | 17.2 | 0 | 100 | – |
| one hard disk, 4 GiB | as it is, run 53183175861, pair 2 | a service that leaks | 55.2 | 8 of 36 | 0.7 | 20 | – | 86 | 158 |
| one hard disk, 4 GiB | as it is, run 53183175861, pair 2 | a service that leaks, the disk free | 55.3 | 8 of 36 | 0.56 | 20 | – | – | 177 |
| one hard disk, 4 GiB | as it is, run 53183175861, pair 2 | a service that leaks, data that do not shrink | 74.1 | 15 of 36 | 0.55 | 20 | – | 73 | 115 |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53183175861, pair 2 | build | 12.7 | 0 of 22 | 0.68 | 1.97 | 7 | – | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53183175861, pair 2 | all at once | 16.3 | 0 of 21 | 1.16 | 5.33 | 0 | 103 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53183175861, pair 2 | a service that leaks | 21.8 | 0 of 36 | 0.5 | 15.93 | – | 102 | 128 |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53183175861, pair 2 | a service that leaks, the disk free | 8.1 | 0 of 36 | 0.32 | 2.0 | – | – | 129 |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53183175861, pair 2 | a service that leaks, data that do not shrink | 33.0 | 2 of 36 | 0.46 | 20 | – | 98 | 87, 190 |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | disks at their most | 12.7 | 0 of 21 | 0.49 | 0.56 | – | 4367 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | check | 12.7 | 0 of 22 | 0.53 | 0.57 | – | 1415 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | scrub | 12.7 | 0 of 22 | 0.48 | 0.63 | – | 1387 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | check, at 100 MiB | 12.7 | 0 of 21 | 0.55 | 0.6 | – | 3154 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | scrub, at 100 MiB | 12.7 | 0 of 22 | 0.5 | 0.61 | – | 1427 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | check, at 50 MiB | 12.7 | 0 of 22 | 0.5 | 0.63 | – | 3813 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | scrub, at 50 MiB | 12.7 | 0 of 22 | 0.53 | 0.81 | – | 1437 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | disks at their most | 12.7 | 0 of 22 | 0.52 | 0.58 | – | 4374 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | check | 12.7 | 0 of 22 | 0.55 | 0.59 | – | 1402 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | scrub | 12.7 | 0 of 22 | 0.49 | 0.99 | – | 1356 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | check, at 100 MiB | 12.7 | 0 of 21 | 0.56 | 0.64 | – | 3211 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | scrub, at 100 MiB | 12.7 | 0 of 22 | 0.5 | 0.73 | – | 1410 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | check, at 50 MiB | 12.7 | 0 of 21 | 0.55 | 0.61 | – | 3821 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 1 | scrub, at 50 MiB | 12.7 | 0 of 22 | 0.48 | 0.61 | – | 1410 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | disks at their most | 12.7 | 0 of 21 | 0.5 | 0.56 | – | 4320 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | check | 12.7 | 0 of 22 | 0.54 | 0.64 | – | 1424 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | scrub | 12.7 | 0 of 22 | 0.48 | 0.62 | – | 1268 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | check, at 100 MiB | 12.7 | 0 of 22 | 0.54 | 0.64 | – | 3212 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | scrub, at 100 MiB | 12.7 | 0 of 22 | 0.49 | 0.63 | – | 1289 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | check, at 50 MiB | 12.7 | 0 of 21 | 0.49 | 0.55 | – | 3904 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | scrub, at 50 MiB | 12.7 | 0 of 21 | 0.47 | 0.7 | – | 1297 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | disks at their most | 12.7 | 0 of 21 | 0.51 | 0.61 | – | 4336 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | check | 12.7 | 0 of 21 | 0.52 | 0.57 | – | 1432 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | scrub | 12.7 | 0 of 22 | 0.46 | 0.64 | – | 1273 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | check, at 100 MiB | 12.7 | 0 of 22 | 0.52 | 0.59 | – | 3152 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | scrub, at 100 MiB | 12.7 | 0 of 21 | 0.48 | 0.66 | – | 1291 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | check, at 50 MiB | 12.7 | 0 of 22 | 0.51 | 0.56 | – | 3874 | – |
| two fast disks, 4 GiB | as it is, run 53164696503, pair 2 | scrub, at 50 MiB | 12.7 | 0 of 22 | 0.47 | 0.6 | – | 1064 | – |
| two fast disks, 4 GiB | as it is, run 53176302893, pair 1 | disks at their most | 12.6 | 0 of 21 | 0.44 | 0.48 | – | 4653 | – |
| two fast disks, 4 GiB | as it is, run 53176302893, pair 1 | scrub | 12.6 | 0 of 22 | 0.41 | 0.81 | – | 771 | – |
| two fast disks, 4 GiB | as it is, run 53176302893, pair 1 | scrub, at 100 MiB | 12.6 | 0 of 22 | 0.42 | 0.79 | – | 846 | – |
| two fast disks, 4 GiB | as it is, run 53176302893, pair 1 | scrub, at 50 MiB | 12.6 | 0 of 22 | 0.43 | 1.18 | – | 895 | – |
| two fast disks, 4 GiB | as it is, run 53176302893, pair 1 | disks at their most | 12.6 | 0 of 21 | 0.42 | 0.46 | – | 4647 | – |
| two fast disks, 4 GiB | as it is, run 53176302893, pair 1 | scrub | 12.6 | 0 of 22 | 0.4 | 0.99 | – | 761 | – |
| two fast disks, 4 GiB | as it is, run 53176302893, pair 1 | scrub, at 100 MiB | 12.6 | 0 of 22 | 0.41 | 0.9 | – | 817 | – |
| two fast disks, 4 GiB | as it is, run 53176302893, pair 1 | scrub, at 50 MiB | 12.6 | 0 of 22 | 0.41 | 0.55 | – | 862 | – |
| two fast disks, 4 GiB | as it is, run 53183327320, pair 1 | disks at their most | 12.8 | 0 of 21 | 0.81 | 0.94 | – | 4553 | – |
| two fast disks, 4 GiB | as it is, run 53183327320, pair 1 | scrub | 12.8 | 0 of 21 | 0.68 | 0.75 | – | 778 | – |
| two fast disks, 4 GiB | as it is, run 53183327320, pair 1 | scrub, at 100 MiB | 13.0 | 0 of 22 | 0.9 | 0.97 | – | 5995 | – |
| two fast disks, 4 GiB | as it is, run 53183327320, pair 1 | scrub, at 50 MiB | 12.9 | 0 of 21 | 0.88 | 1.01 | – | 5893 | – |
| two fast disks, 4 GiB | as it is, run 53183327320, pair 1 | disks at their most | 12.7 | 0 of 21 | 0.81 | 0.92 | – | 4502 | – |
| two fast disks, 4 GiB | as it is, run 53183327320, pair 1 | scrub | 12.8 | 0 of 21 | 0.69 | 0.74 | – | 786 | – |
| two fast disks, 4 GiB | as it is, run 53183327320, pair 1 | scrub, at 100 MiB | 12.9 | 0 of 22 | 0.88 | 0.99 | – | 5991 | – |
| two fast disks, 4 GiB | as it is, run 53183327320, pair 1 | scrub, at 50 MiB | 12.9 | 0 of 21 | 0.87 | 1.13 | – | 5797 | – |
| one hard disk, 4 GiB | as it is, run 53194059373, pair 1 | full with no leak | 23.2 | 1 of 22 | 3.08 | 20 | – | 99 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194059373, pair 1 | full with no leak | 21.7 | 0 of 21 | 4.84 | 12.96 | – | 100 | – |
| one hard disk, 4 GiB | as it is, run 53194059373, pair 2 | full with no leak | 18.8 | 0 of 22 | 2.93 | 9.47 | – | 100 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194059373, pair 2 | full with no leak | 20.8 | 0 of 22 | 2.83 | 9.43 | – | 105 | – |
| one hard disk, 4 GiB | as it is, run 53194066267, pair 1 | full with no leak | 23.1 | 0 of 22 | 2.59 | 12.22 | – | 109 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53194066267, pair 1 | full with no leak | 15.6 | 0 of 22 | 0.51 | 3.42 | – | 114 | – |
| one hard disk, 4 GiB | as it is, run 53194066267, pair 2 | full with no leak | 19.0 | 0 of 21 | 2.9 | 16.84 | – | 111 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, memory.min, run 53194066267, pair 2 | full with no leak | 16.3 | 0 of 22 | 0.78 | 4.36 | – | 116 | – |
| the cloud, 2 GiB | as it is, run 53193571106, pair 1 | build | 12.8 | 0 of 21 | 0.64 | 0.78 | 9 | – | – |
| the cloud, 2 GiB | as it is, run 53193571106, pair 1 | all at once | 13.1 | 0 of 22 | 1.3 | 1.8 | 5 | 2273 | – |
| the cloud, 2 GiB | as it is, run 53193571106, pair 1 | a service that leaks | 32.5 | 2 of 36 | 0.59 | 20 | – | 1935 | 96, 194 |
| the cloud, 2 GiB | as it is, run 53193571106, pair 1 | a service that leaks, the disk free | 7.1 | 0 of 36 | 0.26 | 0.52 | – | – | 66, 146, 227 |
| the cloud, 2 GiB | as it is, run 53193571106, pair 1 | a service that leaks, data that do not shrink | 74.3 | 11 of 36 | 0.8 | 20 | – | 1306 | 107, 186 |
| the cloud, 2 GiB | min_ttl_ms 1000, memory.min, run 53193571106, pair 1 | build | 12.7 | 0 of 21 | 0.59 | 0.65 | 11 | – | – |
| the cloud, 2 GiB | min_ttl_ms 1000, memory.min, run 53193571106, pair 1 | all at once | 12.7 | 0 of 22 | 0.74 | 0.98 | 5 | 2234 | – |
| the cloud, 2 GiB | min_ttl_ms 1000, memory.min, run 53193571106, pair 1 | a service that leaks | 7.2 | 0 of 36 | 0.35 | 0.65 | – | 2414 | 62, 139, 217 |
| the cloud, 2 GiB | min_ttl_ms 1000, memory.min, run 53193571106, pair 1 | a service that leaks, the disk free | 7.1 | 0 of 36 | 0.26 | 0.38 | – | – | 63, 141, 220 |
| the cloud, 2 GiB | min_ttl_ms 1000, memory.min, run 53193571106, pair 1 | a service that leaks, data that do not shrink | 10.5 | 0 of 36 | 0.3 | 4.01 | – | 2288 | 39, 93, 149, 204 |
| the cloud, 2 GiB | as it is, run 53193571106, pair 2 | build | 12.9 | 0 of 21 | 0.59 | 0.7 | 10 | – | – |
| the cloud, 2 GiB | as it is, run 53193571106, pair 2 | all at once | 13.0 | 0 of 21 | 1.36 | 1.81 | 5 | 2279 | – |
| the cloud, 2 GiB | as it is, run 53193571106, pair 2 | a service that leaks | 14.3 | 0 of 36 | 0.55 | 8.0 | – | 2281 | 70, 154, 236 |
| the cloud, 2 GiB | as it is, run 53193571106, pair 2 | a service that leaks, the disk free | 15.7 | 0 of 36 | 0.26 | 15.99 | – | – | 79, 159, 239 |
| the cloud, 2 GiB | as it is, run 53193571106, pair 2 | a service that leaks, data that do not shrink | 67.1 | 13 of 36 | 1.64 | 20 | – | 1219 | 88, 162 |
| the cloud, 2 GiB | min_ttl_ms 1000, memory.min, run 53193571106, pair 2 | build | 12.8 | 0 of 21 | 0.59 | 0.67 | 10 | – | – |
| the cloud, 2 GiB | min_ttl_ms 1000, memory.min, run 53193571106, pair 2 | all at once | 12.8 | 0 of 21 | 0.77 | 1.05 | 5 | 2291 | – |
| the cloud, 2 GiB | min_ttl_ms 1000, memory.min, run 53193571106, pair 2 | a service that leaks | 7.1 | 0 of 36 | 0.33 | 0.6 | – | 2463 | 62, 139, 217 |
| the cloud, 2 GiB | min_ttl_ms 1000, memory.min, run 53193571106, pair 2 | a service that leaks, the disk free | 7.1 | 0 of 36 | 0.26 | 0.41 | – | – | 62, 112, 190 |
| the cloud, 2 GiB | min_ttl_ms 1000, memory.min, run 53193571106, pair 2 | a service that leaks, data that do not shrink | 10.1 | 0 of 36 | 0.29 | 3.57 | – | 2297 | 38, 91, 143, 197 |
| two fast disks, 4 GiB | as it is, run 53193576771, pair 1 | build | 12.8 | 0 of 22 | 0.77 | 0.89 | 9 | – | – |
| two fast disks, 4 GiB | as it is, run 53193576771, pair 1 | all at once | 12.8 | 0 of 21 | 0.97 | 1.44 | 5 | 4483 | – |
| two fast disks, 4 GiB | as it is, run 53193576771, pair 1 | a service that leaks | 7.8 | 0 of 36 | 0.45 | 1.14 | – | 4180 | 133 |
| two fast disks, 4 GiB | as it is, run 53193576771, pair 1 | a service that leaks, the disk free | 7.3 | 0 of 36 | 0.33 | 0.83 | – | – | 130 |
| two fast disks, 4 GiB | as it is, run 53193576771, pair 1 | a service that leaks, data that do not shrink | 13.7 | 0 of 36 | 0.37 | 7.35 | – | 3487 | 90, 194 |
| two fast disks, 4 GiB | min_ttl_ms 1000, memory.min, run 53193576771, pair 1 | build | 12.9 | 0 of 21 | 0.74 | 0.95 | 9 | – | – |
| two fast disks, 4 GiB | min_ttl_ms 1000, memory.min, run 53193576771, pair 1 | all at once | 12.8 | 0 of 22 | 0.9 | 1.3 | 5 | 4140 | – |
| two fast disks, 4 GiB | min_ttl_ms 1000, memory.min, run 53193576771, pair 1 | a service that leaks | 7.5 | 0 of 36 | 0.4 | 1.04 | – | 4225 | 128 |
| two fast disks, 4 GiB | min_ttl_ms 1000, memory.min, run 53193576771, pair 1 | a service that leaks, the disk free | 7.1 | 0 of 36 | 0.32 | 0.55 | – | – | 128 |
| two fast disks, 4 GiB | min_ttl_ms 1000, memory.min, run 53193576771, pair 1 | a service that leaks, data that do not shrink | 15.2 | 0 of 36 | 0.36 | 9.23 | – | 3868 | 84, 184 |
| the cloud, 2 GiB | as it is, run 53194282124, pair 1 | build | 12.8 | 0 of 22 | 0.74 | 0.84 | 7 | – | – |
| the cloud, 2 GiB | as it is, run 53194282124, pair 1 | all at once | 13.2 | 0 of 21 | 1.45 | 1.96 | 3 | 2324 | – |
| the cloud, 2 GiB | as it is, run 53194282124, pair 1 | a service that leaks | 8.0 | 0 of 36 | 0.69 | 2.14 | – | 2329 | 71, 155, 238 |
| the cloud, 2 GiB | as it is, run 53194282124, pair 1 | a service that leaks, data that do not shrink | 15.6 | 0 of 36 | 0.45 | 16.19 | – | 1946 | 48, 121, 190 |
| the cloud, 2 GiB | as it is, run 53194282124, pair 1 | full with no leak | 13.0 | 0 of 22 | 1.25 | 1.51 | – | 2415 | – |
| the cloud, 2 GiB | as it is, run 53194282124, pair 1 | way back, loaded | 12.7 | 0 of 22 | 0.76 | 1.31 | – | 2475 | – |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 1 | build | 12.8 | 0 of 22 | 0.74 | 0.78 | 7 | – | – |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 1 | all at once | 13.0 | 0 of 21 | 1.42 | 1.66 | 4 | 2316 | – |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 1 | a service that leaks | 7.7 | 0 of 36 | 0.57 | 1.49 | – | 2442 | 65, 147, 225 |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 1 | a service that leaks, data that do not shrink | 12.8 | 0 of 36 | 0.37 | 6.85 | – | 2247 | 41, 100, 157, 215 |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 1 | full with no leak | 12.9 | 0 of 21 | 1.12 | 1.41 | – | 2429 | – |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 1 | way back, loaded | 12.8 | 0 of 21 | 0.74 | 1.28 | – | 2470 | – |
| the cloud, 2 GiB | as it is, run 53194282124, pair 2 | build | 12.7 | 0 of 21 | 0.53 | 0.59 | 11 | – | – |
| the cloud, 2 GiB | as it is, run 53194282124, pair 2 | all at once | 13.0 | 0 of 22 | 1.11 | 1.48 | 5 | 2430 | – |
| the cloud, 2 GiB | as it is, run 53194282124, pair 2 | a service that leaks | 17.0 | 0 of 36 | 0.61 | 10.77 | – | 2449 | 73, 155, 237 |
| the cloud, 2 GiB | as it is, run 53194282124, pair 2 | a service that leaks, data that do not shrink | 41.4 | 3 of 36 | 0.25 | 20 | – | 1871 | 59, 146, 216 |
| the cloud, 2 GiB | as it is, run 53194282124, pair 2 | full with no leak | 13.1 | 0 of 22 | 1.04 | 1.32 | – | 2623 | – |
| the cloud, 2 GiB | as it is, run 53194282124, pair 2 | way back, loaded | 12.9 | 0 of 22 | 0.5 | 0.85 | – | 2660 | – |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 2 | build | 12.8 | 0 of 21 | 0.55 | 0.64 | 11 | – | – |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 2 | all at once | 13.1 | 0 of 22 | 1.19 | 1.59 | 6 | 2421 | – |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 2 | a service that leaks | 7.4 | 0 of 36 | 0.44 | 1.36 | – | 2634 | 63, 141, 218 |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 2 | a service that leaks, data that do not shrink | 8.3 | 0 of 36 | 0.26 | 3.3 | – | 2537 | 38, 90, 143, 197 |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 2 | full with no leak | 12.9 | 0 of 22 | 1.0 | 1.38 | – | 2637 | – |
| the cloud, 2 GiB | min_ttl_ms 1000, run 53194282124, pair 2 | way back, loaded | 12.9 | 0 of 21 | 0.49 | 0.81 | – | 2664 | – |
| one hard disk, 4 GiB | as it is, run 53194286719, pair 1 | build | 12.7 | 0 of 21 | 0.8 | 1.59 | 6 | – | – |
| one hard disk, 4 GiB | as it is, run 53194286719, pair 1 | all at once | 20.9 | 0 of 22 | 3.15 | 9.17 | 0 | 98 | – |
| one hard disk, 4 GiB | as it is, run 53194286719, pair 1 | a service that leaks | 74.3 | 10 of 36 | 1.92 | 20 | – | 80 | 172 |
| one hard disk, 4 GiB | as it is, run 53194286719, pair 1 | a service that leaks, data that do not shrink | 98.5 | 13 of 36 | 0.72 | 20 | – | 73 | 139 |
| one hard disk, 4 GiB | as it is, run 53194286719, pair 1 | full with no leak | 16.2 | 0 of 22 | 2.4 | 5.32 | – | 108 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194286719, pair 1 | build | 13.0 | 0 of 22 | 0.82 | 4.07 | 6 | – | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194286719, pair 1 | all at once | 18.2 | 0 of 21 | 2.74 | 7.72 | 0 | 99 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194286719, pair 1 | a service that leaks | 37.0 | 6 of 36 | 0.57 | 20 | – | 89 | 134 |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194286719, pair 1 | a service that leaks, data that do not shrink | 52.0 | 7 of 36 | 0.55 | 20 | – | 87 | 102, 216 |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194286719, pair 1 | full with no leak | 20.3 | 0 of 21 | 3.3 | 14.17 | – | 100 | – |
| one hard disk, 4 GiB | as it is, run 53194286719, pair 2 | build | 12.6 | 0 of 21 | 0.65 | 1.3 | 6 | – | – |
| one hard disk, 4 GiB | as it is, run 53194286719, pair 2 | all at once | 18.4 | 0 of 21 | 2.29 | 6.58 | 0 | 103 | – |
| one hard disk, 4 GiB | as it is, run 53194286719, pair 2 | a service that leaks | 70.9 | 14 of 36 | 2.29 | 20 | – | 80 | 183 |
| one hard disk, 4 GiB | as it is, run 53194286719, pair 2 | a service that leaks, data that do not shrink | 99.2 | 13 of 36 | 2.78 | 20 | – | 74 | 143 |
| one hard disk, 4 GiB | as it is, run 53194286719, pair 2 | full with no leak | 18.6 | 0 of 22 | 2.9 | 7.37 | – | 112 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194286719, pair 2 | build | 12.8 | 0 of 21 | 0.69 | 1.54 | 6 | – | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194286719, pair 2 | all at once | 16.7 | 0 of 22 | 3.02 | 4.94 | 0 | 102 | – |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194286719, pair 2 | a service that leaks | 40.3 | 8 of 36 | 0.51 | 20 | – | 92 | 136 |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194286719, pair 2 | a service that leaks, data that do not shrink | 42.0 | 6 of 36 | 0.39 | 20 | – | 94 | 91, 197 |
| one hard disk, 4 GiB | min_ttl_ms 1000, run 53194286719, pair 2 | full with no leak | 19.8 | 0 of 22 | 4.75 | 10.64 | – | 107 | – |
