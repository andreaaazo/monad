<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Measure the First Servers

In the virtual machines that gave us our numbers a disk is memory or a file, and nothing rests, spins or loses its power.
Do this once, on the first server at home and on the first rented one, **before any file of yours**: the answer may be to
install again. Write the numbers in the last column, with no serial number and no address.

## At Home

You need a meter between the plug and the server, an afternoon, and a day of rest. The steps of the guide are those of
[After, before Any File of Yours](README.md#after-before-any-file-of-yours).

1. Follow the guide, and stop after step 7 of "After, before Any File of Yours". Keep what its two readings print.
2. Read the health of the disks. Each line begins with the serial number of its disk:

   ```bash
   lsblk --nodeps --noheadings --paths --include 8,259 --output NAME,SERIAL | while read -r disk serial; do
     sudo nix run nixpkgs#smartmontools -- --all "$disk" </dev/null | grep --ignore-case --extended-regexp \
       '^(device model|model number)|reallocated|pending|uncorrect|crc_error|integrity err|unsafe|load_cycle|written' |
       sed "s/^/$serial: /"
   done | sudo tee /persist/health-1
   ```

3. Touch nothing for ten minutes, and read the meter. Then do again step 6 of "After, before Any File of Yours", and read
   the meter once it says `Under load:`.
4. Read the memory in use, in MiB:

   ```bash
   awk '/^MemTotal/ { all = $2 } /^MemAvailable/ { print int((all - $2) / 1024) }' /proc/meminfo
   ```

5. Write a file of 8 GiB and small synced writes on the system, then on the fast data: four lines. Then read, alone, small
   blocks of the system before its encryption and through it: two lines:

   ```bash
   for folder in /persist /persist/fast; do
     sudo nix run nixpkgs#fio -- --filename=$folder/trial --ioengine=io_uring --refill_buffers \
       --name=large --rw=write --bs=1M --size=8G --end_fsync=1 \
       --name=synced --stonewall --rw=randwrite --bs=4k --size=1G --fdatasync=1 --time_based --runtime=30 | grep WRITE
     sudo rm $folder/trial
   done
   for disk in /dev/md/system /dev/mapper/system; do
     sudo nix run nixpkgs#fio -- --readonly --filename=$disk --rw=randread --direct=1 --ioengine=io_uring --size=1G \
       --time_based --runtime=20 --name=4k --bs=4k | grep IOPS
   done
   ```

6. With large data on hard disks, stop one of them, as `/dev/sda`, and see whether it still sleeps after ten minutes. It
   starts again by itself when something uses it. Read the meter just before the end:

   ```bash
   sudo nix run nixpkgs#hdparm -- -y <disk>; sleep 600; sudo nix run nixpkgs#hdparm -- -C <disk>
   ```

7. Cut the power while the server writes, three times. It counts on the system, on the fast data and on each disk alone,
   and prints a number only once all say that they hold it:

   ```bash
   sudo bash -c '
     places=(/persist/cut /persist/fast/cut)
     for esp in /boot/esp-*; do
       mkdir --parents "$esp/cut"
       echo >"$esp/cut/number"
       places+=("$esp/cut/number")
     done
     sync
     dd if=/dev/urandom of=/persist/fast/fill bs=1M count=8000 status=none &
     while number=$((number + 1)); do
       for place in "${places[@]}"; do
         printf "%-20s\n" "$number" | dd of="$place" conv=notrunc,fsync status=none
       done
       echo "$number"
     done'
   ```

   After ten seconds pull the cord, and write down the last number on the screen of your PC. Put the cord back, and at
   once type on the PC:

   ```bash
   start=$SECONDS; until timeout 2 bash -c ': </dev/tcp/<address>/22'; do sleep 1; done; echo "$((SECONDS - start)) s"
   ```

   Enter, wait for `disks: whole`, and read what each kept:

   ```bash
   sudo bash -c 'grep . /persist/cut /persist/fast/cut /boot/esp-*/cut/number; rm --recursive --force \
     /persist/cut /persist/fast/cut /persist/fast/fill /boot/esp-*/cut'
   sudo btrfs scrub start -B / && sudo btrfs scrub start -B /persist/fast
   ```

8. Do step 2 again, with `health-2` in place of `health-1`. Leave the server alone for a day, and do it with `health-3`.
   `diff /persist/health-1 /persist/health-2` says what the cuts did, and the same with `2` and `3` what a day of rest does.
   Then `sudo rm /persist/health-*`.
9. Go on in the guide from step 9 of "After, before Any File of Yours".

| What | Virtual machine | Wrong, when | Yours |
| --- | --- | --- | --- |
| Meter at rest, under load | no number | nothing yet: yours is the first | |
| Deepest state of the processor at rest | no number | under 90%, and `monad-guard` is at the top of `sudo nix run nixpkgs#powertop`: how often it looks | |
| Memory in use | 387 MiB, with two fast disks and six more | over 320, with 9 for each disk, 57 more for each fast disk or partner that is no NVMe, 115 if `fastStack` is `md`, and 5 for each GiB of RAM up to 16: something that no test holds. The disks' part is their journal, and the RAM's is `zram` | |
| Large file, system beside fast data | 72%, 54 at worst | under 45%, with two fast disks alone: the journal of the system | |
| Synced writes, the same | 69%, 28 at worst | under 28%, the same | |
| Small reads, encrypted beside not | no number | under 90%: how the encryption queues the reads | |
| Hard disk of the large data after ten minutes | no number | `active/idle`: something of ours uses it at rest. `standby`, and the meter fell by watts: worth a setting | |
| Last number: screen, then each place | no number | `/boot/esp-<n>` is lower, or not there: disk `<n>` says that it wrote before it did. Put no file on the server until it is changed. When only the system or the fast data are lower, it is our order of writes | |
| Scrubs after a cut | no error | an error: the same | |
| From the cord to port 22 | no number | over 120 s: how the disks open, one at a time | |
| Written in a day of rest, each disk | 1.4 to 3.6 GiB, computed | far more: what we write at rest | |
| Blocks reallocated, pending, uncorrected | none | one more: that disk | |

## In the Cloud

It takes a day, and a clock that counts seconds. The steps of the guide are those of
[Try It, before Any File of Yours](README.md#try-it-before-any-file-of-yours).

1. Follow the guide, and stop after step 2 of "Try It, before Any File of Yours".
2. On the page of the provider restart the server by the button that cuts its power. Count the seconds to the menu on its
   console, and to the question for the passphrase. Type it, and at once run on the PC the count of seconds of "At Home".
3. Read the limits of the disk on a file of their own. After thirteen minutes it prints four lines: small reads in the
   first minute, in ten more, in the last one, then large reads:

   ```bash
   sudo nix run nixpkgs#fio -- --filename=/persist/fast/trial --size=4G --ioengine=io_uring --direct=1 --refill_buffers \
     --time_based --rw=randread --bs=4k --iodepth=32 --runtime=60 --name=first --name=worn --stonewall --runtime=600 \
     --name=last --stonewall --name=large --stonewall --rw=read --bs=1M --iodepth=8 | grep IOPS
   sudo rm /persist/fast/trial
   ```

4. Read the speed of a download, in bytes a second:

   ```bash
   curl --silent --location --output /dev/null --write-out '%{speed_download}\n' \
     https://channels.nixos.org/nixos-unstable/nixexprs.tar.xz
   ```

5. Each hour, for a day, work for a minute and read what the provider gives to others. Type it, and read it the day after:

   ```bash
   sudo systemd-run --unit=noise --setenv=PATH --expand-environment=no bash -c '
     for hour in {1..24}; do
       for ((i = $(nproc); i > 0; i--)); do timeout 60 sha256sum /dev/zero & done
       vmstat 55 2 | tail --lines=1
       wait
       sleep 3540
     done'
   ```

   ```bash
   sudo journalctl --unit=noise --output=cat | awk '/^ *[0-9]+ +[0-9]+ / { print $(NF - 1) "%" }'
   ```

6. Do step 3 of "Try It, before Any File of Yours", the update. While it works enter from a second terminal, and count.

| What | Virtual machine | Wrong, when | Yours |
| --- | --- | --- | --- |
| Restart to the menu | no number | its 30 s end before the console shows it: the menu | |
| Restart to the passphrase | 36 s, 30 of them the menu | | |
| Passphrase to port 22 | 10 s, its key lighter or heavier than yours | over a minute: how the disk opens | |
| Small reads a second, first minute and last | the limit that we set | the last is far lower: a burst that ended, and the last is what you pay | |
| Large reads | the limit that we set | | |
| Download | no number | | |
| Worst hour of the processor | 0% | over 10%: the offer, not monadOS | |
| Entering during the update | no number | over two seconds: a build weighs too much | |
| From `test` to the last `switch` | no number | over 10 minutes: the minutes of the way back | |
