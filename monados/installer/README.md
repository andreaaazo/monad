<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Installer

Installs any workstation of monados, new or not, without a network. It refuses, before it
touches a disk, a server, which it cannot install yet, and a host whose `host.nix`, or the
`person.nix` of its person, says `placeholder`: its data are invented. These steps are for the
ISO of the same version: read them on the branch
[`stable`](https://github.com/andreaaazo/monad/blob/stable/monados/installer/README.md), or on
the tag of a release. A [release](https://github.com/andreaaazo/monad/releases) without
this page holds its ISO, and its own steps in its notes.

## Install

1. Build the ISO, on a PC with Linux on x86_64 and [Nix](https://nixos.org/download). It
   takes long, and leaves the ISO in `result/iso/`. For a release, put its tag in place of
   `stable`; for a host or a person already in a fork, the `owner/name` of the fork in
   place of `andreaaazo/monad`:

   ```bash
   nix --extra-experimental-features 'nix-command flakes' build \
     'github:andreaaazo/monad/stable?dir=monados#iso'
   ```

2. Write it on a USB stick larger than the ISO, which is erased:
   `sudo dd if=result/iso/<file>.iso of=/dev/disk/by-id/usb-<name> bs=4M conv=fsync`.
   Keep the stick: the repairs below start from it. For them, turn Secure Boot off in the firmware,
   with its keys untouched, and on again once you are done: with it on, the firmware refuses the stick.
3. To have Secure Boot on, before you start from the stick:
   - if Windows is on the PC, keep its BitLocker recovery key at hand: Windows may
     ask for it once a key of the firmware changes;
   - in the settings of the firmware, delete the Platform Key (PK) alone, or choose
     "Setup Mode". Never clear all the keys: Windows and the cards need them.

   Otherwise turn Secure Boot off there: with it on, the firmware refuses the stick.
4. Start the machine from the stick, and run `installer install <name of the host>`.
   It adds the keys of the machine to those of the firmware. When the firmware takes
   none, it says so before it erases a disk, and asks whether to leave Secure Boot off.
   If it is cut short, start without the stick. If the new monadOS starts, it is whole: for
   Secure Boot, run `installer enroll <name of the host>` from the stick. If the system from
   before starts, its disks were not erased yet; if nothing starts, what they held is lost. In
   both cases start from the stick again and run the same command: it begins from the first
   question.
5. Restart, and run `sudo sbctl status`: it says whether Secure Boot is on. If it is not,
   turn it on in the settings of the firmware.
6. On a server, move the stick of the key to the end of a USB cable, fixed where it stays behind when
   someone takes the server: whoever has both reads every file. Then restart once near its screen: it
   asks nothing.

A person lives once in `people/<name>/`, for all their machines, and `<name>` is their login
name. For their next machine build a new ISO: an older one asks who they are again. To
change the name before the first install, run `git mv people/<old> people/<new>` in
`monados/`, and write the new one as `user` in each of their `hosts/<host>/host.nix`. An
installed machine refuses to switch to a new name, with which nobody could log in: put the
old one back in both places. A version that `nh os boot` made still gets into the boot menu:
if it starts, restart into an older one. Only a new install takes the new name.

The machines of a fork update from its branch `stable`, which it may lack and which nothing
there moves. Turn on its workflows once, in its tab "Actions"; then, when CI and monadOS are
green on the last commit of its `main`, run `git push origin main:stable`.

## A Machine with Secure Boot On Does Not Start

Turn Secure Boot off in the settings of the firmware, with no change to its keys. If
monadOS then starts, the firmware may lack the keys of the machine: see below. Otherwise
unplug any other disk with monadOS, start from the stick, which types as a US keyboard
(`loadkeys it`, for example, changes it), and open the disk:
`cryptsetup open /dev/disk/by-partlabel/disk-main-system system`, then
`mount --mkdir --options subvol=@persist /dev/mapper/system /mnt`. Then turn Secure Boot
on again.

## The PC Does Not Find Its Disk

monadOS opens each disk by the name in `host.nix`. A disk moved into a USB case, or out of
one, changes its name, and the screen says which one is missing. Connect it the same way as
before, and restart. If you cannot, give monadOS the new name, the one of
`ls /dev/disk/by-id` with the model and the serial number:

- of the data disk: on monadOS, write it as `device` in
  `/persist/monad/monados/hosts/<name of the host>/host.nix`, run
  `nh os boot /persist/monad/monados`, and restart. If the name is right, the disk is damaged:
  `journalctl --boot --priority err` says how;
- of the main disk: turn Secure Boot off in the settings of the firmware, with no change to
  its keys, plug in a network cable, start from the stick, which types as a US keyboard
  (`loadkeys it`, for example, changes it), and run what follows, which erases nothing.

```bash
disk=/dev/disk/by-id/<new name of the disk>
cryptsetup open $disk-part2 system
mount --mkdir --options subvol=@root /dev/mapper/system /mnt
mount --mkdir --options subvol=@nix /dev/mapper/system /mnt/nix
mount --mkdir --options subvol=@persist /dev/mapper/system /mnt/persist
mount --mkdir --options subvol=@monad /dev/mapper/system /mnt/persist/monad
mount --mkdir $disk-part1 /mnt/boot
nano /mnt/persist/monad/monados/hosts/<name of the host>/host.nix
nixos-install --no-root-password --no-channel-copy \
  --option substituters https://cache.nixos.org \
  --flake 'path:/mnt/persist/monad/monados#<name of the host>'
```

Once monadOS starts, turn Secure Boot on again, and bring the change to `stable` of your
repository: the next update takes the name from there.

## The Firmware Lacks the Keys of the Machine

The installer could not add them, or an update of the firmware put its own back. Do step 3
of "Install" again, start from the stick, run `installer enroll <name of the host>`, which
asks for the passphrase of the disk, on a server the recovery one, and erases nothing, and restart.

## Give a Server a New SSH Key, or Mend One That Does Not Start

For a lost PC, a lost password or a start that fails. No disk is erased, and the files stay.

1. On a PC, in a copy of your fork, on a new branch: in `monados/people/<you>/person.nix`, take the
   lost key out of `sshKeys` and write the new one, made by `ssh-keygen -t ed25519`. Push it.
2. Build the ISO as in "Install", with the name of your branch in place of `stable`, and write it on a
   stick. The stick of the key stays in its place.
3. Connect every disk of the server that still works, turn Secure Boot off as "Install" says for a
   repair, start from the stick of the ISO, and run
   `installer repair <name of the host>`, with the recovery passphrase at hand. Before it writes, it
   lists which keys enter and which no more.
4. Turn Secure Boot on again, and restart. Once you enter the server, bring the branch into
   `stable`: until then, its next update lets the lost key in again.

## The Key Stick of a Server Breaks or Is Lost

The server tries its stick each month. When the stick does not open it, or is not there, the first
lines you read as you enter say `stick: not whole`, before a restart needs it. One that was only
pulled out goes back in, and nothing else is needed.

Without a stick that opens it, the server asks for the recovery passphrase on its own screen at each
start: type it. If it stops before it asks, pull the stick out, and start it again.

1. Pull the old stick out, and plug another USB stick in its place, which is erased.
2. On the server, find its name with `ls /dev/disk/by-id/usb-*`, the one that does not end with
   `-part` and a number, and run `sudo monad-disks stick <name>`, with the recovery passphrase at
   hand.
3. Leave the new stick there, and restart once near the screen of the server: it asks nothing.
4. Destroy the old stick: it still opens the disks of the server. So does one that was lost.

## A Server Is Stolen, or Someone Got Into It

Whoever has a server with its stick of the key, or was `root` on it, may have read all it held: your
files, your password, its secrets, its identity, the keys that sign its start. Disks alone tell nothing,
unless a stick that opens them, an older one too, or the recovery passphrase is gone as well.

First, in both cases:

1. If you still have the server, pull its network cable out, hold its button until it is off, and type
   nothing on it.
2. If they may have come by your PC, do all these steps on another one. In your settings of GitHub, close
   the sessions, the keys and the tokens of that PC: with them they can change what the server installs.
   If it opened your key of the secrets, that one is lost too: see `task secrets:sync -- --help`.
3. Make what the server held worthless where it comes from: a token at its service, your password
   wherever else you use it.
4. On each PC that entered the server, forget its identity, which they can now show as theirs:
   `ssh-keygen -R <address>`.

If it was stolen:

1. In a copy of your fork, in `monados/`, run `git rm -r hosts/<name of the host>`, then
   `task secrets:sync -- <copy>`, with a copy of your key of the secrets: the server reads them no more.
2. Only then write the new value of each secret in its file, and bring all of it into `stable`. Git keeps
   the old values, which the server still opens.
3. Install another server, with a new password. If the old one comes back, do not start it: go on below.

If someone got into it, never run `installer repair`, which keeps what they may have left there. Until
step 4 ends, start the server from the stick of the ISO alone: its disks still start their system.

1. Do steps 1 and 2 of "Give a Server a New SSH Key, or Mend One That Does Not Start", from the newest
   `stable`.
2. In the settings of the firmware, restore the factory keys, also when Secure Boot is off: who was
   `root` can turn it off, and add keys. Then do step 3 of "Install" again.
3. Start from the stick, and run `installer open`, with the recovery passphrase at hand. Copy out the
   files you need: documents, never a program or a script. Then unplug the disk that you copied them to.
4. Run `installer install <name of the host>`, which erases the disks, with a new password. Do what its
   last screen says, but on the branch of step 1: your new SSH key has to reach `stable` too.
5. Only then write the new value of each secret in its file, on the same branch. Bring it into `stable`,
   and update the server.

## Read the Files of a Server That Does Not Start

Start its PC, or another one with its disks, from the stick, and run `installer open`: it asks for
the recovery passphrase, writes nothing on those disks, and says how to copy files to a USB disk.

## Take the Keys of monadOS Out of the Firmware

Have the BitLocker recovery key at hand. monadOS then starts with Secure Boot off only.

1. On monadOS, run
   `sudo sbctl reset --partial db --cert-files /persist/keys/sbctl/keys/db/db.pem`, then
   `sudo sbctl reset --partial KEK --cert-files /persist/keys/sbctl/keys/KEK/KEK.pem`.
   The keys of the maker and of Microsoft stay, and so does the KEK 2023 of Microsoft
   that the installer added where it was missing.
2. Run `cmp --ignore-initial=4 /sys/firmware/efi/efivars/db{,Default}-*`. If it prints
   nothing, restore the factory keys in the settings of the firmware: the PK of the maker
   comes back. Otherwise leave them: Windows may need a key that they lack.
