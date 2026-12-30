<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# The day of the first server, a draft for `installer/README.md`

For increment 7 of `claude_docs/reports/designs/2026-12-26-a-server-installed-from-the-iso.md`. The words of the
screens are those of the installer at `4557a01f`. Nothing here was tried on a real machine.

## Before

1. Read the losses of the review of 2026-12-30, "To read before the yes", and say yes or no to each.
2. Copy elsewhere every file of the disks you will give to the server, and open some of them from the copy.
3. Have at hand: the machine, with two disks or more and a network cable; a screen and a keyboard; paper and a pen;
   two USB sticks, one for the ISO and one that stays with the server for ever; your PC.
4. On the PC make two SSH keys for the servers alone, each with a passphrase (`ssh-keygen -t ed25519`). Keep the
   second one off the PC. Write the public half of both in `sshKeys` of `people/<you>/person.nix`.
5. Wait for a release that holds those keys and the role: look for them on the branch `stable`. Only then build the
   ISO, or it finds nobody who can enter, and stops.
6. Take out of the machine every disk that will not be part of the server, above all one that ever held monadOS: it
   can start in place of the server, or stop its menu. Never add one later that you did not erase first.
7. In the settings of the firmware: start by UEFI; turn on by itself when the power comes back; the right date and
   time; Secure Boot in "Setup Mode", never with all its keys cleared, or off.
8. On the router open no port to the server.

## The day

1. Start the machine from the stick of the ISO. Run `installer prepare <name>`: it touches no disk, and says what the
   machine lacks.
2. Run `installer install <name>`. Compare the number of your SSH key with the one that `ssh-keygen -l` gives on the PC.
3. Write the recovery passphrase on the paper. Keep it far from the machine: with no stick, nothing else opens the
   disks.
4. Read the last screen line by line. Each disk under `ERASED` must be one you copied. In doubt type anything else:
   nothing has changed. Only you type `erase`, and from there nothing comes back.
5. Leave the machine on until it says `Done`: from minutes to hours, as it told you.
6. Take a photo of that screen. Take the stick of the ISO out, leave the one of the key, run `reboot`.

## After, before any file of yours

1. Find the address on the screen or on the router, and reserve it there for that MAC.
2. From the PC run `ssh <you>@<address>`. Answer `yes` only when the identity is the one of the photo. Then enter once
   with the second key too.
3. Wait until the first lines say `disks: whole`: the copy between the disks can take hours.
4. `systemctl --failed` lists nothing. `chronyc tracking` says `Leap status : Normal`: if not, the network blocks the
   time, and nothing else will tell you. `sudo sbctl status` says whether Secure Boot is on.
5. Read the speed of the disks, with a fast disk as `system-0`:

   ```sh
   for disk in /dev/disk/by-partlabel/system-0 /dev/md/system; do
     sudo nix run nixpkgs#fio -- --readonly --filename=$disk --rw=randread --direct=1 \
       --ioengine=io_uring --size=1G --time_based --runtime=20 --name=4k --bs=4k \
       --iodepth=1 --name=128k --stonewall --bs=128k --iodepth=2 | grep READ
   done
   ```

   The second disk of the list under 45% of the first at 4k, or under 60% at 128k: stop, and ask. To change how the
   disks are written means to install again, which costs nothing only today.
6. Read how the processor rests: the readings of H20, for the increment to write.
7. Pull the power cord, and plug it in again: the server comes back alone, and you enter.
8. Once, and for one disk alone: turn the server off, take a disk out, turn it on. It must start, and say that the
   disk is missing. Turn it off, put the same disk back, turn it on, and wait for `disks: whole`. Do it now, before
   your files, as it uses something up: once one disk came back, the other one no longer comes back by itself, and you
   would replace it by hand. Do not try the second disk.
9. Bring the files of the server into your repository, as the photo says, with a pull request. Wait until they are in
   `stable`: until then no update works. Then make one update, by "Update a Server".

## From then on

1. Until a copy off the server exists, and gave you one file back, keep nothing on it that lives nowhere else.
2. Once a week, and after each power cut, enter and read the first lines. Nothing else tells you that a disk died.
3. Once a month type `systemctl --failed`, `chronyc tracking` and `df -h`: today no line of the greeting says
   that a service failed, that the clock is not set or that a disk is full.
4. Destroy a key stick you replaced, and look for one you lost: it still opens the disks.
5. If the server hangs, and no key or cable wakes it, turn it off and on, and note the day: at the first time the
   choice of no watchdog, a timer that restarts it, is opened again.
